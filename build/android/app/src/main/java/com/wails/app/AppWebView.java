package com.wails.app;

import android.annotation.SuppressLint;
import android.net.Uri;
import android.os.Build;
import android.util.Log;
import android.webkit.ConsoleMessage;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

import androidx.annotation.Nullable;
import androidx.webkit.WebViewAssetLoader;

import java.io.ByteArrayInputStream;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.util.HashMap;
import java.util.Map;

/**
 * Configures the WebView for the Android host: hardened settings, in-process
 * asset serving from the Go asset server through WebViewAssetLoader, the origin
 * navigation allowlist, and the WebChromeClient needed for console filtering
 * and HTML file inputs. The JS bridge is installed separately by SecureBridge;
 * this class never calls addJavascriptInterface.
 */
final class AppWebView {
    /** Activity callbacks needed by the WebView (HTML file chooser). */
    interface Host {
        boolean openFileChooser(ValueCallback<Uri[]> callback, WebChromeClient.FileChooserParams params);
    }

    private static final String TAG = "WailsWebView";
    private static final boolean DEBUG = BuildConfig.DEBUG;

    private final android.content.Context context;
    private final Host host;
    private final WailsBridge bridge;
    private final SystemEvents systemEvents;
    private WebViewAssetLoader assetLoader;

    AppWebView(android.content.Context context, Host host, WailsBridge bridge, SystemEvents systemEvents) {
        this.context = context;
        this.host = host;
        this.bridge = bridge;
        this.systemEvents = systemEvents;
    }

    @SuppressLint("SetJavaScriptEnabled")
    void configure(WebView webView) {
        bridge.setWebView(webView);

        WebSettings settings = webView.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        settings.setDatabaseEnabled(false);
        settings.setAllowFileAccess(false);
        settings.setAllowContentAccess(false);
        settings.setAllowFileAccessFromFileURLs(false);
        settings.setAllowUniversalAccessFromFileURLs(false);
        settings.setJavaScriptCanOpenWindowsAutomatically(false);
        settings.setSupportMultipleWindows(false);
        settings.setGeolocationEnabled(false);
        settings.setMediaPlaybackRequiresUserGesture(false);
        settings.setMixedContentMode(WebSettings.MIXED_CONTENT_NEVER_ALLOW);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            settings.setSafeBrowsingEnabled(true);
        }

        // Enable WebView inspection in debug builds only.
        if (DEBUG) {
            WebView.setWebContentsDebuggingEnabled(true);
        }

        // In-process asset loader: the Go asset server backs the app origin.
        assetLoader = new WebViewAssetLoader.Builder()
                .setDomain(OriginPolicy.HOST)
                .addPathHandler("/", new WailsPathHandler(bridge))
                .build();

        webView.setWebViewClient(new WebViewClient() {
            @Nullable
            @Override
            public WebResourceResponse shouldInterceptRequest(WebView view, WebResourceRequest request) {
                if (request == null || request.getUrl() == null) {
                    return super.shouldInterceptRequest(view, request);
                }
                Uri url = request.getUrl();
                if (!OriginPolicy.isWailsRequestUri(url)) {
                    return super.shouldInterceptRequest(view, request);
                }
                if (!OriginPolicy.isSameOriginRequest(request)) {
                    return OriginPolicy.forbiddenResponse();
                }

                // Runtime API calls keep their query string because
                // WebViewAssetLoader.PathHandler strips query params.
                String path = url.getPath();
                if (path != null && path.startsWith("/wails/")) {
                    String fullPath = path;
                    String query = url.getQuery();
                    if (query != null && !query.isEmpty()) {
                        fullPath = path + "?" + query;
                    }
                    return serveRuntimeCall(fullPath, request.getMethod());
                }

                return assetLoader.shouldInterceptRequest(url);
            }

            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                if (request == null || request.getUrl() == null) {
                    return true;
                }
                return handleNavigation(request.getUrl(), request.isForMainFrame());
            }

            @SuppressWarnings("deprecation")
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, String url) {
                if (url == null) {
                    return true;
                }
                return handleNavigation(Uri.parse(url), true);
            }

            @Override
            public void onPageFinished(WebView view, String url) {
                super.onPageFinished(view, url);
                if (url == null || !OriginPolicy.isWailsAppPageUri(Uri.parse(url))) {
                    return;
                }
                if (DEBUG) Log.d(TAG, "Page loaded");
                bridge.onPageFinished(url);
                // JS listeners are mounted now; push battery/network/theme.
                if (systemEvents != null) systemEvents.emitSnapshot();
            }
        });

        // Required for HTML <input type="file"> elements; without
        // onShowFileChooser the WebView silently ignores clicks on file inputs.
        webView.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onConsoleMessage(ConsoleMessage msg) {
                if (DEBUG) {
                    // Never log message content: it may include user data or tokens.
                    Log.d(TAG, "[WebView] " + msg.messageLevel()
                            + " (" + msg.sourceId() + ":" + msg.lineNumber() + ")");
                }
                return true;
            }

            @Override
            public boolean onShowFileChooser(WebView view,
                                             ValueCallback<Uri[]> filePathCallback,
                                             FileChooserParams fileChooserParams) {
                return host.openFileChooser(filePathCallback, fileChooserParams);
            }
        });
    }

    /** Serve a /wails/ runtime API call from the Go asset server. */
    private WebResourceResponse serveRuntimeCall(String fullPath, String method) {
        byte[] data = bridge.serveAsset(fullPath, method, "{}");
        if (data != null && data.length > 0) {
            InputStream inputStream = new ByteArrayInputStream(data);
            Map<String, String> headers = new HashMap<>();
            headers.put("Cache-Control", "no-store");
            headers.put("X-Content-Type-Options", "nosniff");

            int status = 200;
            String reason = "OK";
            if (data.length > 12) {
                String prefix = new String(data, 0, Math.min(data.length, 32), StandardCharsets.UTF_8);
                if (prefix.contains("\"ok\":false")) {
                    status = 500;
                    reason = "Internal Error";
                }
            }
            return new WebResourceResponse(
                    "application/json",
                    "UTF-8",
                    status,
                    reason,
                    headers,
                    inputStream
            );
        }
        return new WebResourceResponse(
                "application/json",
                "UTF-8",
                500,
                "Internal Error",
                OriginPolicy.noStoreHeaders(),
                new ByteArrayInputStream("{}".getBytes(StandardCharsets.UTF_8))
        );
    }

    /**
     * Main-frame navigations stay in the WebView only for the bundled app; other
     * http(s) URLs go to the system browser and all other schemes are blocked.
     * Subframes may load app-origin HTTPS, sandboxed PDF data URLs and about:blank.
     */
    private boolean handleNavigation(@Nullable Uri uri, boolean isMainFrame) {
        if (uri == null) {
            return true;
        }
        String scheme = uri.getScheme();
        scheme = scheme == null ? "" : scheme.toLowerCase(java.util.Locale.ROOT);
        if (!isMainFrame) {
            if ("https".equals(scheme)) {
                String host = uri.getHost();
                if (host == null || host.isEmpty()) {
                    return true;
                }
                return OriginPolicy.HOST.equalsIgnoreCase(host);
            }
            if ("about".equals(scheme)) {
                return !"blank".equalsIgnoreCase(uri.getSchemeSpecificPart());
            }
            if ("data".equals(scheme)) {
                String lower = uri.toString().toLowerCase(java.util.Locale.ROOT);
                return !lower.startsWith("data:application/pdf");
            }
            return true;
        }

        if (OriginPolicy.isWailsAppPageUri(uri)) {
            return false;
        }
        if (OriginPolicy.isWailsRequestUri(uri)) {
            return true;
        }
        if ("http".equals(scheme) || "https".equals(scheme)) {
            if (!ExternalLinks.openHttpUrl(context, uri.toString()) && DEBUG) {
                Log.w(TAG, "Blocked or unopenable external URL");
            }
            return true;
        }
        return true;
    }
}
