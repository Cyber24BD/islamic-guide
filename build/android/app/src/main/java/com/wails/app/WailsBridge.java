package com.wails.app;

import android.app.Activity;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.content.res.Configuration;
import android.graphics.Rect;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.util.DisplayMetrics;
import android.util.Log;
import android.view.WindowInsets;
import android.webkit.WebView;
import android.widget.Toast;

import androidx.core.content.ContextCompat;

import org.json.JSONObject;

/**
 * WailsBridge connects the Android host with the Go native library (libwails.so).
 * It loads and drives the Go runtime lifecycle, serves assets from Go, carries
 * JS/Go messages, and exposes the native facilities Go calls through JNI:
 * dialogs, clipboard, screen/device info, toast, haptics, notifications, secure
 * storage, the foreground service and main-thread dispatch.
 */
public class WailsBridge {
    private static final String TAG = "WailsBridge";
    private static final boolean DEBUG = BuildConfig.DEBUG;

    static {
        // Load the native Go library.
        System.loadLibrary("wails");
    }

    // Native methods - implemented by the Wails v3 runtime (JNI exports).
    private static native void nativeInit(WailsBridge bridge);
    private static native void nativeShutdown();
    private static native void nativeOnStart();
    private static native void nativeOnResume();
    private static native void nativeOnPause();
    private static native void nativeOnStop();
    private static native void nativeOnLowMemory();
    private static native void nativeOnPageFinished(String url);
    private static native byte[] nativeServeAsset(String path, String method, String headers);
    private static native String nativeHandleMessage(String message);
    private static native String nativeHandleRuntimeCall(String payload);
    private static native String nativeGetAssetMimeType(String path);
    private static native void nativeDialogCallback(int callbackID, int buttonIndex);
    private static native void nativeFilePickerResult(int callbackID, String path);
    private static native void nativeFilePickerDone(int callbackID);
    private static native void nativeMainThreadCallback(int callbackID);
    private static native void nativeEmitSystemEvent(String name, String json);
    private static native void nativeEmitEvent(String name, String json);

    // Asset warm-up: the native asset server only answers once the Go runtime
    // signals ready. nativeServeAsset waits up to 10 s and then returns empty,
    // so an empty reply that took nearly the full wait means "not ready yet".
    private static final long ASSET_WARMUP_WINDOW_MS = 90_000L;
    private static final long ASSET_WARMUP_RETRY_MS = 250L;
    private static final long NATIVE_READY_TIMEOUT_MS = 9_000L;

    private final Activity activity;
    private final Handler mainHandler = new Handler(Looper.getMainLooper());
    private final SecureStoreHelper secureStore;
    private final long createdAtNanos = System.nanoTime();
    private WebView webView;
    private volatile boolean initialized = false;

    public WailsBridge(Activity activity) {
        this.activity = activity;
        this.secureStore = new SecureStoreHelper(activity);
    }

    /** Initialize the native Go library (idempotent). */
    public void initialize() {
        if (initialized) {
            return;
        }
        try {
            nativeInit(this);
            initialized = true;
            Log.i(TAG, "Wails bridge initialized");
        } catch (Exception e) {
            Log.e(TAG, "Failed to initialize Wails bridge", e);
        }
    }

    /** Shutdown the native Go library. */
    public void shutdown() {
        if (!initialized) {
            return;
        }
        try {
            nativeShutdown();
            initialized = false;
        } catch (Exception e) {
            Log.e(TAG, "Error during shutdown", e);
        }
    }

    /** The WebView used for JavaScript execution. Must be set before the page loads. */
    public void setWebView(WebView webView) {
        this.webView = webView;
    }

    // Lifecycle forwarding

    public void onStart() {
        if (initialized) nativeOnStart();
    }

    public void onResume() {
        if (initialized) nativeOnResume();
    }

    public void onPause() {
        if (initialized) nativeOnPause();
    }

    public void onStop() {
        if (initialized) nativeOnStop();
    }

    public void onLowMemory() {
        if (initialized) nativeOnLowMemory();
    }

    /** Notify Go that the page finished loading. */
    public void onPageFinished(String url) {
        if (initialized) nativeOnPageFinished(url);
    }

    /** Emit an "android:*" system event (battery, network, lock, theme) to Go/JS. */
    public void emitSystemEvent(String name, String json) {
        if (initialized) nativeEmitSystemEvent(name, json);
    }

    /** Emit an arbitrary custom event with a JSON payload to JS and Go listeners. */
    public void emitEvent(String name, String json) {
        if (initialized) nativeEmitEvent(name, json);
    }

    /** Serve an asset from the Go asset server. */
    public byte[] serveAsset(String path, String method, String headers) {
        if (!initialized) {
            Log.w(TAG, "Bridge not initialized, cannot serve asset");
            return null;
        }
        final long deadlineNanos = createdAtNanos + ASSET_WARMUP_WINDOW_MS * 1_000_000L;
        while (true) {
            long startedNanos = System.nanoTime();
            try {
                byte[] data = nativeServeAsset(path, method, headers);
                if (data != null && data.length > 0) {
                    return data;
                }
            } catch (Exception e) {
                Log.e(TAG, "Error serving asset", e);
                return null;
            }
            long elapsedMs = (System.nanoTime() - startedNanos) / 1_000_000L;
            boolean stillWarmingUp = elapsedMs >= NATIVE_READY_TIMEOUT_MS;
            if (!stillWarmingUp || System.nanoTime() >= deadlineNanos) {
                return null;
            }
            try {
                Thread.sleep(ASSET_WARMUP_RETRY_MS);
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
                return null;
            }
        }
    }

    /** Get the MIME type for an asset. */
    public String getAssetMimeType(String path) {
        if (!initialized) {
            return "application/octet-stream";
        }
        try {
            String mimeType = nativeGetAssetMimeType(path);
            return mimeType != null ? mimeType : "application/octet-stream";
        } catch (Exception e) {
            return "application/octet-stream";
        }
    }

    /** Handle a legacy message from JavaScript. */
    public String handleMessage(String message) {
        if (!initialized) {
            Log.w(TAG, "Bridge not initialized, cannot handle message");
            return "{\"error\":\"Bridge not initialized\"}";
        }
        try {
            return nativeHandleMessage(message);
        } catch (Exception e) {
            Log.e(TAG, "Error handling message", e);
            return "{\"error\":\"native error\"}";
        }
    }

    /** Handle a runtime (async) call from JavaScript. */
    public String handleRuntimeCall(String payload) {
        if (!initialized) {
            return "{\"ok\":false,\"error\":\"Bridge not initialized\"}";
        }
        try {
            return nativeHandleRuntimeCall(payload);
        } catch (Exception e) {
            Log.e(TAG, "Error in runtime call", e);
            return "{\"ok\":false,\"error\":\"native error\"}";
        }
    }

    /** Execute JavaScript in the WebView (called from Go via JNI, any thread). */
    public void executeJavaScript(final String js) {
        final WebView view = webView;
        if (view == null) {
            Log.w(TAG, "executeJavaScript: no WebView attached");
            return;
        }
        mainHandler.post(() -> view.evaluateJavascript(js, null));
    }

    // Facilities called from Go via JNI

    /** Screen metrics as JSON: hardware pixels, density and system bar insets. */
    public String getScreenInfoJson() {
        try {
            JSONObject result = new JSONObject();

            int insetTop = 0, insetBottom = 0, insetLeft = 0, insetRight = 0;
            int widthPx, heightPx;
            float density;

            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
                android.view.WindowMetrics wm = activity.getWindowManager().getCurrentWindowMetrics();
                Rect bounds = wm.getBounds();
                widthPx = bounds.width();
                heightPx = bounds.height();
                density = activity.getResources().getDisplayMetrics().density;
                android.graphics.Insets insets = wm.getWindowInsets()
                        .getInsetsIgnoringVisibility(WindowInsets.Type.systemBars());
                insetTop = insets.top;
                insetBottom = insets.bottom;
                insetLeft = insets.left;
                insetRight = insets.right;
            } else {
                DisplayMetrics metrics = new DisplayMetrics();
                activity.getWindowManager().getDefaultDisplay().getRealMetrics(metrics);
                widthPx = metrics.widthPixels;
                heightPx = metrics.heightPixels;
                density = metrics.density;
            }

            result.put("widthPx", widthPx);
            result.put("heightPx", heightPx);
            result.put("density", density);
            result.put("insetTop", insetTop);
            result.put("insetBottom", insetBottom);
            result.put("insetLeft", insetLeft);
            result.put("insetRight", insetRight);
            return result.toString();
        } catch (Exception e) {
            Log.e(TAG, "getScreenInfoJson failed", e);
            return "";
        }
    }

    /** Device information as JSON. */
    public String getDeviceInfoJson() {
        try {
            JSONObject result = new JSONObject();
            result.put("manufacturer", Build.MANUFACTURER);
            result.put("brand", Build.BRAND);
            result.put("model", Build.MODEL);
            result.put("device", Build.DEVICE);
            result.put("version", Build.VERSION.RELEASE);
            result.put("sdkInt", Build.VERSION.SDK_INT);
            return result.toString();
        } catch (Exception e) {
            return "";
        }
    }

    public boolean isDarkMode() {
        int mode = activity.getResources().getConfiguration().uiMode
                & Configuration.UI_MODE_NIGHT_MASK;
        return mode == Configuration.UI_MODE_NIGHT_YES;
    }

    public boolean isMainThread() {
        return Looper.myLooper() == Looper.getMainLooper();
    }

    /** Post a Go callback onto the Android main thread. */
    public void runOnMainThread(final int callbackID) {
        mainHandler.post(() -> {
            if (initialized) nativeMainThreadCallback(callbackID);
        });
    }

    // Clipboard (reads on Android 10+ require input focus)

    public void setClipboardText(String text) {
        try {
            ClipboardManager cm = (ClipboardManager) activity.getSystemService(Context.CLIPBOARD_SERVICE);
            if (cm != null) {
                cm.setPrimaryClip(ClipData.newPlainText("wails", text));
            }
        } catch (Exception e) {
            Log.e(TAG, "setClipboardText failed", e);
        }
    }

    public String getClipboardText() {
        try {
            ClipboardManager cm = (ClipboardManager) activity.getSystemService(Context.CLIPBOARD_SERVICE);
            if (cm == null) {
                return "";
            }
            ClipData clip = cm.getPrimaryClip();
            if (clip != null && clip.getItemCount() > 0) {
                CharSequence text = clip.getItemAt(0).coerceToText(activity);
                return text != null ? text.toString() : "";
            }
        } catch (Exception e) {
            Log.e(TAG, "getClipboardText failed", e);
        }
        return "";
    }

    public void showToast(final String message) {
        final String safe = NotificationHelper.clamp(message, NotificationHelper.MAX_BODY_CHARS, "");
        if (safe.isEmpty()) return;
        mainHandler.post(() -> Toast.makeText(activity, safe, Toast.LENGTH_SHORT).show());
    }

    public void vibrate(int durationMs) {
        final int ms = Math.max(1, Math.min(durationMs, 2000));
        Haptics.perform(activity, ms <= 12 ? "selection" : "default");
    }

    /** Haptic feedback entry point for application.Android.Haptic(type). */
    public void haptic(final String type) {
        Haptics.perform(activity, type);
    }

    /** Open an http/https URL in the system browser; all other schemes are rejected. */
    public void openURL(final String url) {
        mainHandler.post(() -> {
            if (!ExternalLinks.openHttpUrl(activity, url)) {
                if (DEBUG) Log.w(TAG, "Blocked or unopenable URL");
            }
        });
    }

    /** Post a local notification. json: {"title","body"}. */
    public void postNotification(final String json) {
        mainHandler.post(() -> NotificationHelper.post(activity, this, json));
    }

    /** Store a secret in Keystore-backed storage. json: {"key","value"}. */
    public String secureSet(final String json) {
        return secureStore.set(json);
    }

    /** Read a secret from Keystore-backed storage. */
    public String secureGet(final String key) {
        return secureStore.get(key);
    }

    /** Delete a secret from Keystore-backed storage. */
    public String secureDelete(final String key) {
        return secureStore.delete(key);
    }

    /** Absolute path to the app's private files directory (getFilesDir()). */
    public String getStoragePath() {
        java.io.File dir = activity.getFilesDir();
        return dir != null ? dir.getAbsolutePath() : "";
    }

    /**
     * Start BackgroundService so long-running background work keeps the process
     * alive (with an ongoing notification). json: {"title","text"}.
     */
    public void startForegroundService(final String json) {
        mainHandler.post(() -> {
            try {
                String title = "Islamic Guide", text = "Running in the background";
                try {
                    JSONObject o = new JSONObject(json == null ? "{}" : json);
                    title = NotificationHelper.clamp(o.optString("title", title),
                            NotificationHelper.MAX_TITLE_CHARS, title);
                    text = NotificationHelper.clamp(o.optString("text", text),
                            NotificationHelper.MAX_BODY_CHARS, text);
                } catch (Exception ignored) {
                }
                if (Build.VERSION.SDK_INT >= 33 && activity.checkSelfPermission(
                        "android.permission.POST_NOTIFICATIONS") != PackageManager.PERMISSION_GRANTED) {
                    activity.requestPermissions(new String[]{"android.permission.POST_NOTIFICATIONS"}, 1003);
                }
                Intent i = new Intent(activity, BackgroundService.class);
                i.setAction(BackgroundService.ACTION_START);
                i.putExtra("title", title);
                i.putExtra("text", text);
                ContextCompat.startForegroundService(activity, i);
                emitEvent("android:foregroundService", "{\"running\":true}");
            } catch (Exception e) {
                Log.e(TAG, "startForegroundService failed", e);
                emitEvent("android:foregroundService", "{\"running\":false,\"error\":\"failed to start\"}");
            }
        });
    }

    /** Stop BackgroundService. */
    public void stopForegroundService() {
        mainHandler.post(() -> {
            try {
                activity.stopService(new Intent(activity, BackgroundService.class));
                emitEvent("android:foregroundService", "{\"running\":false}");
            } catch (Exception e) {
                Log.e(TAG, "stopForegroundService failed", e);
            }
        });
    }

    /** Show a native message dialog. optionsJson: {"title","message","buttons"}. */
    public void showMessageDialog(final int callbackID, final String optionsJson) {
        mainHandler.post(() -> DialogHelper.show(activity, this, callbackID, optionsJson));
    }

    /** Show the system document picker. optionsJson: {"multiple": bool}. */
    public void showFilePicker(final int callbackID, final String optionsJson) {
        boolean multiple = false;
        try {
            multiple = new JSONObject(optionsJson == null ? "{}" : optionsJson).optBoolean("multiple", false);
        } catch (Exception ignored) {
        }
        final boolean allowMultiple = multiple;
        mainHandler.post(() -> {
            if (activity instanceof MainActivity) {
                ((MainActivity) activity).launchFilePicker(callbackID, allowMultiple);
            } else {
                Log.e(TAG, "showFilePicker: activity is not a MainActivity");
                filePickerDone(callbackID);
            }
        });
    }

    /** Forward a picked file path to Go (package-private, used by MainActivity). */
    void filePickerResult(int callbackID, String path) {
        if (initialized) nativeFilePickerResult(callbackID, path);
    }

    /** Signal the end of a file picking session (package-private). */
    void filePickerDone(int callbackID) {
        if (initialized) nativeFilePickerDone(callbackID);
    }

    /** Dialog button callback that no-ops once the Go side is gone. */
    void dialogCallback(int callbackID, int buttonIndex) {
        if (initialized) nativeDialogCallback(callbackID, buttonIndex);
    }
}
