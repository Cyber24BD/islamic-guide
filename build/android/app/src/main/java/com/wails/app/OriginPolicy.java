package com.wails.app;

import android.net.Uri;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;

import androidx.annotation.Nullable;

import java.io.ByteArrayInputStream;
import java.util.HashMap;
import java.util.Locale;
import java.util.Map;

/**
 * Single source of truth for the in-process app origin (https://wails.localhost)
 * and the request/navigation allowlist used by the WebView client. Main-frame
 * navigations stay inside the WebView only for the bundled app; other http(s)
 * URLs are handed to the system browser; everything else is rejected.
 */
final class OriginPolicy {
    static final String SCHEME = "https";
    static final String HOST = "wails.localhost";
    static final String ORIGIN = "https://wails.localhost";

    private OriginPolicy() {
    }

    static boolean isWailsOriginUri(@Nullable Uri uri) {
        if (uri == null) {
            return false;
        }
        String scheme = uri.getScheme();
        if (scheme == null || !SCHEME.equalsIgnoreCase(scheme)) {
            return false;
        }
        String host = uri.getHost();
        if (host == null || !HOST.equalsIgnoreCase(host)) {
            return false;
        }
        int port = uri.getPort();
        if (port != -1 && port != 443) {
            return false;
        }
        if (uri.getUserInfo() != null) {
            return false;
        }
        String path = uri.getPath();
        return path == null || path.isEmpty() || "/".equals(path);
    }

    static boolean isWailsRequestUri(@Nullable Uri uri) {
        if (uri == null) {
            return false;
        }
        String scheme = uri.getScheme();
        if (scheme == null || !SCHEME.equalsIgnoreCase(scheme)) {
            return false;
        }
        String host = uri.getHost();
        if (host == null || !HOST.equalsIgnoreCase(host)) {
            return false;
        }
        int port = uri.getPort();
        if (port != -1 && port != 443) {
            return false;
        }
        return uri.getUserInfo() == null;
    }

    static boolean isWailsAppPageUri(@Nullable Uri uri) {
        if (!isWailsRequestUri(uri)) {
            return false;
        }
        String path = uri.getPath();
        return path == null || path.isEmpty() || "/".equals(path) || "/index.html".equals(path);
    }

    private static boolean isWailsReferer(String referer) {
        try {
            return isWailsRequestUri(Uri.parse(referer));
        } catch (Exception e) {
            return false;
        }
    }

    /** True when the request targets the app origin from a same-origin context. */
    static boolean isSameOriginRequest(WebResourceRequest request) {
        if (!isWailsRequestUri(request.getUrl())) {
            return false;
        }
        Map<String, String> headers = request.getRequestHeaders();
        if (headers == null) {
            return true;
        }
        String origin = headerIgnoreCase(headers, "Origin");
        if (origin != null && !origin.isEmpty()) {
            if (!isWailsOriginUri(Uri.parse(origin))) {
                return false;
            }
        }
        String site = headerIgnoreCase(headers, "Sec-Fetch-Site");
        if (site != null && !site.isEmpty()) {
            String s = site.toLowerCase(Locale.ROOT);
            if (!"same-origin".equals(s) && !"none".equals(s)) {
                return false;
            }
        }
        String referer = headerIgnoreCase(headers, "Referer");
        if (referer != null && !referer.isEmpty() && !isWailsReferer(referer)) {
            return false;
        }
        return true;
    }

    @Nullable
    static String headerIgnoreCase(Map<String, String> headers, String name) {
        for (Map.Entry<String, String> entry : headers.entrySet()) {
            if (entry.getKey() != null && entry.getKey().equalsIgnoreCase(name)) {
                return entry.getValue();
            }
        }
        return null;
    }

    static Map<String, String> noStoreHeaders() {
        Map<String, String> headers = new HashMap<>();
        headers.put("Cache-Control", "no-store");
        headers.put("X-Content-Type-Options", "nosniff");
        return headers;
    }

    static WebResourceResponse forbiddenResponse() {
        return new WebResourceResponse(
                "text/plain",
                "UTF-8",
                403,
                "Forbidden",
                noStoreHeaders(),
                new ByteArrayInputStream(new byte[0]));
    }
}
