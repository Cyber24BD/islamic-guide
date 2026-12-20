package com.wails.app;

import android.net.Uri;
import android.os.Handler;
import android.util.Log;
import android.webkit.WebView;

import androidx.annotation.NonNull;
import androidx.annotation.Nullable;
import androidx.webkit.JavaScriptReplyProxy;
import androidx.webkit.ScriptHandler;
import androidx.webkit.WebMessageCompat;
import androidx.webkit.WebViewCompat;
import androidx.webkit.WebViewFeature;

import org.json.JSONObject;

import java.util.Collections;
import java.util.Set;
import java.util.concurrent.ArrayBlockingQueue;
import java.util.concurrent.RejectedExecutionException;
import java.util.concurrent.ThreadPoolExecutor;
import java.util.concurrent.TimeUnit;

/**
 * Origin-scoped JavaScript bridge transport for the Android host. A
 * document-start shim defines window.wails before app scripts run and forwards
 * messages through the origin-scoped window.wailsNative object installed by
 * WebViewCompat.addWebMessageListener. There is deliberately no
 * addJavascriptInterface fallback: when the WebView lacks the required
 * features the bridge stays unavailable.
 */
final class SecureBridge {
    private static final String TAG = "WailsSecureBridge";
    private static final boolean DEBUG = BuildConfig.DEBUG;
    private static final String BRIDGE_OBJECT_NAME = "wailsNative";

    private static final int CORE_THREADS = 2;
    private static final int MAX_THREADS = 4;
    private static final int QUEUE_CAPACITY = 256;
    private static final int MAX_BRIDGE_ID_CHARS = 128;
    private static final int MAX_LEGACY_PAYLOAD_CHARS = 1024 * 1024;
    private static final int MAX_RUNTIME_PAYLOAD_CHARS = 64 * 1024 * 1024;
    private static final int MAX_ENVELOPE_CHARS =
            MAX_RUNTIME_PAYLOAD_CHARS + MAX_LEGACY_PAYLOAD_CHARS;

    private final WebView webView;
    private final WailsBridge bridge;
    private final Handler mainHandler;
    private ThreadPoolExecutor executor;
    private ScriptHandler scriptHandler;

    SecureBridge(WebView webView, WailsBridge bridge, Handler mainHandler) {
        this.webView = webView;
        this.bridge = bridge;
        this.mainHandler = mainHandler;
    }

    /**
     * Install the shim and message listener. Must be called after the WebView
     * is configured and before the app page loads.
     */
    void install() {
        if (!WebViewFeature.isFeatureSupported(WebViewFeature.WEB_MESSAGE_LISTENER)
                || !WebViewFeature.isFeatureSupported(WebViewFeature.DOCUMENT_START_SCRIPT)) {
            Log.e(TAG, "Secure WebView bridge unsupported by this WebView; native bridge disabled");
            return;
        }
        executor = new ThreadPoolExecutor(
                CORE_THREADS,
                MAX_THREADS,
                30L,
                TimeUnit.SECONDS,
                new ArrayBlockingQueue<>(QUEUE_CAPACITY),
                r -> {
                    Thread t = new Thread(r, "wails-bridge");
                    t.setDaemon(true);
                    return t;
                },
                new ThreadPoolExecutor.AbortPolicy());

        final Set<String> allowedOrigins = Collections.singleton(OriginPolicy.ORIGIN);
        try {
            scriptHandler = WebViewCompat.addDocumentStartJavaScript(
                    webView, buildShimScript(), allowedOrigins);
            WebViewCompat.addWebMessageListener(
                    webView,
                    BRIDGE_OBJECT_NAME,
                    allowedOrigins,
                    new WebViewCompat.WebMessageListener() {
                        @Override
                        public void onPostMessage(WebView view,
                                                  WebMessageCompat message,
                                                  Uri sourceOrigin,
                                                  boolean isMainFrame,
                                                  JavaScriptReplyProxy replyProxy) {
                            handleBridgeMessage(view, message, sourceOrigin, isMainFrame, replyProxy);
                        }
                    });
        } catch (Exception e) {
            scriptHandler = null;
            Log.e(TAG, "Failed to install secure WebView bridge: " + e.getClass().getSimpleName());
        }
    }

    /** Remove the listener/shim and drain the bridge worker pool. */
    void shutdown() {
        if (webView != null) {
            try {
                WebViewCompat.removeWebMessageListener(webView, BRIDGE_OBJECT_NAME);
            } catch (Exception ignored) {
            }
        }
        if (scriptHandler != null) {
            try {
                scriptHandler.remove();
            } catch (Exception ignored) {
            }
            scriptHandler = null;
        }
        if (executor != null) {
            executor.shutdownNow();
            executor = null;
        }
    }

    private void handleBridgeMessage(WebView view,
                                     WebMessageCompat message,
                                     Uri sourceOrigin,
                                     boolean isMainFrame,
                                     JavaScriptReplyProxy replyProxy) {
        if (view != webView || !isMainFrame || !OriginPolicy.isWailsOriginUri(sourceOrigin)) {
            return;
        }
        if (message == null || message.getType() != WebMessageCompat.TYPE_STRING) {
            return;
        }
        final String raw = message.getData();
        if (raw == null || raw.isEmpty() || raw.length() > MAX_ENVELOPE_CHARS) {
            return;
        }

        String parsedType;
        String parsedId = "";
        String parsedPayload;
        try {
            JSONObject envelope = new JSONObject(raw);
            parsedType = envelope.optString("type", "");
            if ("runtime".equals(parsedType)) {
                parsedId = envelope.optString("id", "");
                parsedPayload = envelope.optString("payload", "");
                if (parsedId.isEmpty() || parsedId.length() > MAX_BRIDGE_ID_CHARS) {
                    return;
                }
                if (parsedPayload.length() > MAX_RUNTIME_PAYLOAD_CHARS) {
                    postReply(replyProxy, parsedId, null, "request too large");
                    return;
                }
            } else if ("message".equals(parsedType)) {
                parsedPayload = envelope.optString("payload", "");
                if (parsedPayload.isEmpty() || parsedPayload.length() > MAX_LEGACY_PAYLOAD_CHARS) {
                    return;
                }
            } else {
                return;
            }
        } catch (Exception e) {
            if (DEBUG) Log.w(TAG, "Rejected malformed bridge message");
            return;
        }

        final String type = parsedType;
        final String id = parsedId;
        final String payload = parsedPayload;
        final JavaScriptReplyProxy reply = replyProxy;
        if (executor == null || executor.isShutdown()) {
            if ("runtime".equals(type)) {
                postReply(reply, id, null, "native bridge unavailable");
            }
            return;
        }
        try {
            executor.execute(() -> {
                if ("runtime".equals(type)) {
                    try {
                        String response = bridge.handleRuntimeCall(payload);
                        postReply(reply, id, response, null);
                    } catch (Exception e) {
                        postReply(reply, id, null, "native error");
                    }
                } else {
                    try {
                        bridge.handleMessage(payload);
                    } catch (Exception ignored) {
                    }
                }
            });
        } catch (RejectedExecutionException e) {
            if ("runtime".equals(type)) {
                postReply(reply, id, null, "native bridge busy");
            }
        }
    }

    private void postReply(@Nullable JavaScriptReplyProxy reply,
                           @NonNull String id,
                           @Nullable String response,
                           @Nullable String error) {
        if (reply == null) {
            return;
        }
        try {
            JSONObject msg = new JSONObject();
            msg.put("type", "callback");
            msg.put("id", id);
            if (error != null) {
                msg.put("response", JSONObject.NULL);
                msg.put("error", error);
            } else {
                msg.put("response", response != null ? response : "{}");
                msg.put("error", JSONObject.NULL);
            }
            final String serialized = msg.toString();
            mainHandler.post(() -> {
                try {
                    reply.postMessage(serialized);
                } catch (Exception ignored) {
                }
            });
        } catch (Exception ignored) {
        }
    }

    /**
     * Document-start shim defining window.wails before application scripts run.
     * It forwards messages through the origin-scoped window.wailsNative object
     * injected by WebViewCompat.addWebMessageListener.
     */
    private static String buildShimScript() {
        final String debug = BuildConfig.DEBUG ? "true" : "false";
        return String.join("\n",
                "(function () {",
                "  'use strict';",
                "  if (window.__islamicGuideWailsShimInstalled) { return; }",
                "  window.__islamicGuideWailsShimInstalled = true;",
                "  var DEBUG = " + debug + ";",
                "  var attachedTo = null;",
                "  var queued = [];",
                "  function attachListener() {",
                "    var nativeObj = window.wailsNative;",
                "    if (!nativeObj) { return null; }",
                "    if (attachedTo !== nativeObj) {",
                "      try {",
                "        nativeObj.onmessage = function (event) {",
                "          var data = event && event.data;",
                "          var msg;",
                "          try { msg = typeof data === 'string' ? JSON.parse(data) : data; } catch (e) { return; }",
                "          if (!msg || typeof msg !== 'object' || msg.type !== 'callback') { return; }",
                "          var cb = window._wailsAndroidCallback;",
                "          if (typeof cb !== 'function') { return; }",
                "          var id = typeof msg.id === 'string' ? msg.id : '';",
                "          var response = typeof msg.response === 'string' ? msg.response : null;",
                "          var error = typeof msg.error === 'string' ? msg.error : null;",
                "          try { cb(id, response, error); } catch (e) { if (DEBUG) { console.error('wails callback failed'); } }",
                "        };",
                "        attachedTo = nativeObj;",
                "      } catch (e) { return null; }",
                "    }",
                "    if (queued.length > 0) {",
                "      var pending = queued;",
                "      queued = [];",
                "      for (var i = 0; i < pending.length; i++) {",
                "        try { nativeObj.postMessage(pending[i]); } catch (e) { }",
                "      }",
                "    }",
                "    return nativeObj;",
                "  }",
                "  attachListener();",
                "  if (document.readyState === 'loading') {",
                "    document.addEventListener('DOMContentLoaded', attachListener, { once: true });",
                "  }",
                "  window.addEventListener('load', attachListener, { once: true });",
                "  function post(payload) {",
                "    var nativeObj = attachListener() || window.wailsNative;",
                "    var text;",
                "    try { text = JSON.stringify(payload); } catch (e) { return false; }",
                "    if (!nativeObj || typeof nativeObj.postMessage !== 'function') {",
                "      if (queued.length < 256) { queued.push(text); return true; }",
                "      return false;",
                "    }",
                "    try { nativeObj.postMessage(text); return true; } catch (e) { return false; }",
                "  }",
                "  window.wails = {",
                "    invoke: function (message) {",
                "      var text = typeof message === 'string' ? message : JSON.stringify(message);",
                "      post({ type: 'message', payload: String(text) });",
                "      return '{}';",
                "    },",
                "    invokeAsync: function (callbackId, payload) {",
                "      var id = String(callbackId);",
                "      var text = typeof payload === 'string' ? payload : JSON.stringify(payload);",
                "      var sent = post({ type: 'runtime', id: id, payload: String(text) });",
                "      if (!sent) {",
                "        setTimeout(function () {",
                "          if (typeof window._wailsAndroidCallback === 'function') {",
                "            window._wailsAndroidCallback(id, null, 'native bridge unavailable');",
                "          }",
                "        }, 0);",
                "      }",
                "    },",
                "    log: function (level, message) {",
                "      if (DEBUG && window.console && typeof window.console.log === 'function') {",
                "        window.console.log('[wails]', message);",
                "      }",
                "    },",
                "    platform: function () { return 'android'; },",
                "    isDebug: function () { return DEBUG; }",
                "  };",
                "})();");
    }
}
