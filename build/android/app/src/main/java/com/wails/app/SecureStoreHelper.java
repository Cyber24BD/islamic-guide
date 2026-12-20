package com.wails.app;

import android.app.Activity;
import android.content.SharedPreferences;
import android.os.Build;
import android.util.Log;

import androidx.security.crypto.EncryptedSharedPreferences;
import androidx.security.crypto.MasterKey;

import org.json.JSONObject;

/**
 * Backing store for secure storage. Uses EncryptedSharedPreferences (AES via
 * the Android Keystore). Every operation returns a JSON envelope
 * {"ok":true,...} or {"ok":false,"error":"..."}; callers MUST check ok.
 * The SharedPreferences handle is cached after the first call.
 */
final class SecureStoreHelper {
    private static final String TAG = "WailsSecure";
    private static final int MAX_KEY_CHARS = 256;
    private static final int MAX_VALUE_CHARS = 256 * 1024;

    private final Activity activity;
    private SharedPreferences cached;
    private boolean resolved = false;

    SecureStoreHelper(Activity activity) {
        this.activity = activity;
    }

    private synchronized SharedPreferences prefs() {
        if (resolved) {
            return cached;
        }
        resolved = true;
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.M) {
            return null;
        }
        try {
            MasterKey key = new MasterKey.Builder(activity)
                    .setKeyScheme(MasterKey.KeyScheme.AES256_GCM)
                    .build();
            cached = EncryptedSharedPreferences.create(activity, "islamic_guide_secure", key,
                    EncryptedSharedPreferences.PrefKeyEncryptionScheme.AES256_SIV,
                    EncryptedSharedPreferences.PrefValueEncryptionScheme.AES256_GCM);
        } catch (Exception e) {
            Log.e(TAG, "secure storage initialization failed", e);
            cached = null;
        }
        return cached;
    }

    /** Store a value. json: {"key":"...","value":"..."}. Returns JSON envelope. */
    String set(final String json) {
        try {
            SharedPreferences prefs = prefs();
            if (prefs == null) {
                return error("secure storage unavailable");
            }
            JSONObject o = new JSONObject(json == null ? "{}" : json);
            String k = o.optString("key", "");
            if (!validKey(k)) {
                return error("invalid key");
            }
            String value = o.optString("value", "");
            if (value.length() > MAX_VALUE_CHARS) {
                return error("value too large");
            }
            boolean ok = prefs.edit().putString(k, value).commit();
            if (!ok) {
                return error("commit failed");
            }
            return "{\"ok\":true}";
        } catch (Exception e) {
            return error("secure storage error");
        }
    }

    /** Read a value. Returns JSON envelope with found/value. */
    String get(final String key) {
        try {
            SharedPreferences prefs = prefs();
            if (prefs == null) {
                return error("secure storage unavailable");
            }
            if (!validKey(key)) {
                return error("invalid key");
            }
            if (!prefs.contains(key)) {
                return "{\"ok\":true,\"found\":false}";
            }
            String value = prefs.getString(key, "");
            JSONObject result = new JSONObject();
            result.put("ok", true);
            result.put("found", true);
            result.put("value", value);
            return result.toString();
        } catch (Exception e) {
            return error("secure storage error");
        }
    }

    /** Remove a value. Returns JSON envelope. */
    String delete(final String key) {
        try {
            SharedPreferences prefs = prefs();
            if (prefs == null) {
                return error("secure storage unavailable");
            }
            if (!validKey(key)) {
                return error("invalid key");
            }
            boolean ok = prefs.edit().remove(key).commit();
            if (!ok) {
                return error("commit failed");
            }
            return "{\"ok\":true}";
        } catch (Exception e) {
            return error("secure storage error");
        }
    }

    private static boolean validKey(String key) {
        return key != null && !key.isEmpty() && key.length() <= MAX_KEY_CHARS;
    }

    private static String error(String msg) {
        try {
            JSONObject o = new JSONObject();
            o.put("ok", false);
            o.put("error", msg != null ? msg : "unknown error");
            return o.toString();
        } catch (Exception ignored) {
            return "{\"ok\":false,\"error\":\"unknown error\"}";
        }
    }
}
