package com.wails.app;

import android.content.ClipData;
import android.content.Intent;
import android.content.res.Configuration;
import android.graphics.Color;
import android.net.Uri;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;
import android.view.View;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebView;

import androidx.activity.OnBackPressedCallback;
import androidx.annotation.Nullable;
import androidx.appcompat.app.AppCompatActivity;
import androidx.core.content.ContextCompat;
import androidx.core.graphics.Insets;
import androidx.core.view.ViewCompat;
import androidx.core.view.WindowCompat;
import androidx.core.view.WindowInsetsCompat;

import java.util.ArrayList;
import java.util.List;

/**
 * MainActivity hosts the WebView and manages the Wails application lifecycle.
 * Assets come from the Go asset server through WebViewAssetLoader (no network
 * server). The JS/native bridge is the origin-scoped SecureBridge transport.
 * Hardware/gesture back is routed through the shared UI first so open modals,
 * drawers, reader panes and the AI screen close before the app exits.
 */
public class MainActivity extends AppCompatActivity implements AppWebView.Host {
    private static final String TAG = "WailsActivity";
    private static final boolean DEBUG = BuildConfig.DEBUG;
    private static final int FILE_PICKER_REQUEST = 7001;
    private static final int WEBVIEW_FILE_CHOOSER_REQUEST = 7004;
    private static final int MAX_PICKER_URIS = 32;

    private final Handler mainHandler = new Handler(Looper.getMainLooper());
    private WebView webView;
    private WailsBridge bridge;
    private SecureBridge secureBridge;
    private SystemEvents systemEvents;
    private CompassSensor compass;
    private int pendingFilePickerCallbackID = -1;
    private ValueCallback<Uri[]> webViewFileChooserCallback;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        setContentView(R.layout.activity_main);

        // Android 15+ enforces edge-to-edge for apps targeting API 35. Draw
        // behind transparent system bars and pad the root container for the
        // status bar, navigation bar, display cutout and IME so the WebView
        // content (including the mobile bottom nav) is never obscured.
        WindowCompat.setDecorFitsSystemWindows(getWindow(), false);
        getWindow().setStatusBarColor(Color.TRANSPARENT);
        getWindow().setNavigationBarColor(Color.TRANSPARENT);
        final View root = findViewById(R.id.main_container);
        root.setBackgroundColor(ContextCompat.getColor(this, R.color.wails_background));
        ViewCompat.setOnApplyWindowInsetsListener(root, (v, windowInsets) -> {
            Insets bars = windowInsets.getInsets(
                    WindowInsetsCompat.Type.systemBars() | WindowInsetsCompat.Type.displayCutout());
            Insets ime = windowInsets.getInsets(WindowInsetsCompat.Type.ime());
            v.setPadding(bars.left, bars.top, bars.right, Math.max(bars.bottom, ime.bottom));
            return WindowInsetsCompat.CONSUMED;
        });
        ViewCompat.requestApplyInsets(root);

        // Initialize the native Go library before any asset or JS traffic.
        bridge = new WailsBridge(this);
        bridge.initialize();

        // Remove stale picker copies from previous runs.
        PickerCache.cleanupStale(this);

        webView = findViewById(R.id.webview);
        systemEvents = new SystemEvents(this, bridge);
        new AppWebView(this, this, bridge, systemEvents).configure(webView);
        secureBridge = new SecureBridge(webView, bridge, mainHandler);
        secureBridge.install();
        compass = new CompassSensor(this, bridge);

        if (DEBUG) Log.d(TAG, "Loading application");
        webView.loadUrl(OriginPolicy.ORIGIN + "/");

        // Route system/hardware back through the shared UI first.
        getOnBackPressedDispatcher().addCallback(this, new OnBackPressedCallback(true) {
            @Override
            public void handleOnBackPressed() {
                dispatchBackToUi();
            }
        });
    }

    private void dispatchBackToUi() {
        final WebView view = webView;
        if (view == null) {
            finish();
            return;
        }
        // The UI calls preventDefault() when it consumed the back action.
        String script = "(function(){var e=new Event('islamic-guide:back',{cancelable:true});"
                + "return window.dispatchEvent(e)?'0':'1';})()";
        view.evaluateJavascript(script, value -> {
            boolean handled = value != null && value.contains("1");
            if (handled) {
                return;
            }
            if (webView != null && webView.canGoBack()) {
                webView.goBack();
            } else {
                finish();
            }
        });
    }

    /** WebChromeClient callback for HTML file inputs (Activity owns the result). */
    @Override
    public boolean openFileChooser(ValueCallback<Uri[]> filePathCallback,
                                   WebChromeClient.FileChooserParams params) {
        if (webViewFileChooserCallback != null) {
            webViewFileChooserCallback.onReceiveValue(null);
        }
        webViewFileChooserCallback = filePathCallback;
        if (params == null) {
            webViewFileChooserCallback = null;
            filePathCallback.onReceiveValue(null);
            return false;
        }
        try {
            startActivityForResult(params.createIntent(), WEBVIEW_FILE_CHOOSER_REQUEST);
        } catch (Exception e) {
            webViewFileChooserCallback = null;
            filePathCallback.onReceiveValue(null);
            return false;
        }
        return true;
    }

    /** Launch the system document picker for the Go file dialog (SAF). */
    public void launchFilePicker(int callbackID, boolean multiple) {
        synchronized (this) {
            if (pendingFilePickerCallbackID != -1) {
                // Only one picker can be in flight.
                bridge.filePickerDone(callbackID);
                return;
            }
            pendingFilePickerCallbackID = callbackID;
        }
        Intent intent = new Intent(Intent.ACTION_OPEN_DOCUMENT);
        intent.addCategory(Intent.CATEGORY_OPENABLE);
        intent.setType("*/*");
        intent.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, multiple);
        try {
            startActivityForResult(intent, FILE_PICKER_REQUEST);
        } catch (Exception e) {
            pendingFilePickerCallbackID = -1;
            bridge.filePickerDone(callbackID);
        }
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, @Nullable Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        if (requestCode == WEBVIEW_FILE_CHOOSER_REQUEST) {
            handleChooserResult(resultCode, data);
            return;
        }
        if (requestCode != FILE_PICKER_REQUEST) {
            return;
        }
        final int callbackID = pendingFilePickerCallbackID;
        pendingFilePickerCallbackID = -1;
        if (callbackID == -1) {
            return;
        }
        final List<Uri> uris = collectSafeUris(resultCode, data, MAX_PICKER_URIS);
        // Copy documents off the main thread, then notify Go.
        new Thread(() -> {
            try {
                for (Uri uri : uris) {
                    String path = PickerCache.copyToCache(MainActivity.this, uri);
                    if (path != null) {
                        bridge.filePickerResult(callbackID, path);
                    }
                }
            } finally {
                bridge.filePickerDone(callbackID);
            }
        }, "wails-picker").start();
    }

    private void handleChooserResult(int resultCode, @Nullable Intent data) {
        if (webViewFileChooserCallback == null) {
            return;
        }
        List<Uri> validated = collectSafeUris(resultCode, data, MAX_PICKER_URIS);
        Uri[] results = validated.isEmpty() ? null : validated.toArray(new Uri[0]);
        webViewFileChooserCallback.onReceiveValue(results);
        webViewFileChooserCallback = null;
    }

    private static List<Uri> collectSafeUris(int resultCode, @Nullable Intent data, int limit) {
        List<Uri> out = new ArrayList<>();
        if (resultCode != RESULT_OK || data == null) {
            return out;
        }
        ClipData clip = data.getClipData();
        if (clip != null) {
            int count = Math.min(clip.getItemCount(), limit);
            for (int i = 0; i < count; i++) {
                Uri uri = clip.getItemAt(i).getUri();
                if (PickerCache.isSafeUri(uri)) {
                    out.add(uri);
                }
            }
        } else if (PickerCache.isSafeUri(data.getData())) {
            out.add(data.getData());
        }
        return out;
    }

    @Override
    public void onConfigurationChanged(Configuration newConfig) {
        super.onConfigurationChanged(newConfig);
        // Fires for light/dark switches because the manifest lists uiMode in
        // android:configChanges (otherwise the activity would be recreated).
        if (systemEvents != null) {
            systemEvents.emitTheme();
        }
    }

    @Override
    protected void onStart() {
        super.onStart();
        if (systemEvents != null) {
            systemEvents.register();
        }
        if (bridge != null) {
            bridge.onStart();
        }
    }

    @Override
    protected void onResume() {
        super.onResume();
        if (bridge != null) {
            bridge.onResume();
        }
        if (compass != null) {
            compass.start();
        }
    }

    @Override
    protected void onPause() {
        super.onPause();
        if (compass != null) {
            compass.stop();
        }
        if (bridge != null) {
            bridge.onPause();
        }
    }

    @Override
    protected void onStop() {
        super.onStop();
        if (systemEvents != null) {
            systemEvents.unregister();
        }
        if (bridge != null) {
            bridge.onStop();
        }
    }

    @Override
    public void onLowMemory() {
        super.onLowMemory();
        if (bridge != null) {
            bridge.onLowMemory();
        }
    }

    @Override
    protected void onDestroy() {
        super.onDestroy();
        if (webViewFileChooserCallback != null) {
            try {
                webViewFileChooserCallback.onReceiveValue(null);
            } catch (Exception ignored) {
            }
            webViewFileChooserCallback = null;
        }
        if (pendingFilePickerCallbackID != -1) {
            int id = pendingFilePickerCallbackID;
            pendingFilePickerCallbackID = -1;
            if (bridge != null) {
                bridge.filePickerDone(id);
            }
        }
        if (secureBridge != null) {
            secureBridge.shutdown();
            secureBridge = null;
        }
        if (systemEvents != null) {
            systemEvents.unregister();
            systemEvents = null;
        }
        if (compass != null) {
            compass.stop();
            compass = null;
        }
        // The Go runtime is process-wide: keep it alive across activity
        // re-creation (and while the process is cached after the user leaves)
        // so reminders and the next launch reuse the same instance. A new
        // activity's WailsBridge.initialize() re-binds the native bridge ref.
        bridge = null;
        if (webView != null) {
            if (webView.getParent() instanceof android.view.ViewGroup) {
                ((android.view.ViewGroup) webView.getParent()).removeView(webView);
            }
            webView.destroy();
            webView = null;
        }
        mainHandler.removeCallbacksAndMessages(null);
    }
}
