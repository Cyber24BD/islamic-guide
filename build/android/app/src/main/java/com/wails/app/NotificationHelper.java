package com.wails.app;

import android.Manifest;
import android.app.Activity;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.os.Build;
import android.util.Log;

import androidx.core.app.NotificationCompat;

import org.json.JSONObject;

/**
 * Creates notification channels and posts reminder / foreground-service
 * notifications for the Android host. Notification text is clamped and control
 * characters are stripped before it reaches the system UI.
 */
final class NotificationHelper {
    private static final String TAG = "WailsNotify";
    static final String DEFAULT_CHANNEL = "wails_default";
    static final String FOREGROUND_CHANNEL = "islamic_guide_foreground";
    static final int MAX_TITLE_CHARS = 120;
    static final int MAX_BODY_CHARS = 500;
    private static final int NOTIF_ID_MASK = 0x0fffffff;

    private NotificationHelper() {
    }

    static void ensureChannel(Context ctx, String id, String name, int importance) {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) {
            return;
        }
        try {
            NotificationManager nm = (NotificationManager) ctx.getSystemService(Context.NOTIFICATION_SERVICE);
            if (nm != null) {
                nm.createNotificationChannel(new NotificationChannel(id, name, importance));
            }
        } catch (Exception e) {
            Log.e(TAG, "ensureChannel failed", e);
        }
    }

    /** Post a local notification from the {"title","body"} JSON payload. */
    static void post(Activity activity, WailsBridge bridge, String json) {
        if (activity == null) {
            return;
        }
        try {
            JSONObject opts = new JSONObject(json == null || json.isEmpty() ? "{}" : json);
            String title = clamp(opts.optString("title", "Islamic Guide"), MAX_TITLE_CHARS, "Islamic Guide");
            String body = clamp(opts.optString("body", ""), MAX_BODY_CHARS, "");
            NotificationManager nm = (NotificationManager) activity.getSystemService(Context.NOTIFICATION_SERVICE);
            if (nm == null) {
                if (bridge != null) bridge.emitEvent("common:notification", "{\"ok\":false}");
                return;
            }
            ensureChannel(activity, DEFAULT_CHANNEL, "General", NotificationManager.IMPORTANCE_DEFAULT);
            if (Build.VERSION.SDK_INT >= 33 && activity.checkSelfPermission(
                    Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
                activity.requestPermissions(new String[]{Manifest.permission.POST_NOTIFICATIONS}, 1001);
            }
            Notification n = new NotificationCompat.Builder(activity, DEFAULT_CHANNEL)
                    .setSmallIcon(R.drawable.ic_stat_notify)
                    .setContentTitle(title)
                    .setContentText(body)
                    .setAutoCancel(true)
                    .build();
            nm.notify((int) (System.currentTimeMillis() & NOTIF_ID_MASK), n);
            if (bridge != null) bridge.emitEvent("common:notification", "{\"ok\":true}");
        } catch (Exception e) {
            Log.e(TAG, "post notification failed", e);
            if (bridge != null) bridge.emitEvent("common:notification", "{\"ok\":false}");
        }
    }

    /** Build the ongoing low-importance notification used by BackgroundService. */
    static Notification foregroundNotification(Context ctx, String title, String text) {
        ensureChannel(ctx, FOREGROUND_CHANNEL, "Background work", NotificationManager.IMPORTANCE_LOW);
        PendingIntent contentIntent = null;
        Intent launch = ctx.getPackageManager().getLaunchIntentForPackage(ctx.getPackageName());
        if (launch != null) {
            int flags = Build.VERSION.SDK_INT >= Build.VERSION_CODES.M
                    ? PendingIntent.FLAG_IMMUTABLE : 0;
            contentIntent = PendingIntent.getActivity(ctx, 0, launch, flags);
        }
        return new NotificationCompat.Builder(ctx, FOREGROUND_CHANNEL)
                .setSmallIcon(R.drawable.ic_stat_notify)
                .setContentTitle(title)
                .setContentText(text)
                .setOngoing(true)
                .setContentIntent(contentIntent)
                .build();
    }

    /** Strip control characters, collapse newlines to spaces, trim and bound text. */
    static String clamp(String raw, int maxChars, String fallback) {
        if (raw == null) {
            return fallback;
        }
        StringBuilder sb = new StringBuilder(Math.min(raw.length(), maxChars));
        for (int i = 0; i < raw.length() && sb.length() < maxChars; i++) {
            char c = raw.charAt(i);
            if (c == '\n' || c == '\r' || c == '\t') {
                sb.append(' ');
            } else if (c < 0x20 || c == 0x7f) {
                continue;
            } else {
                sb.append(c);
            }
        }
        String out = sb.toString().trim();
        return out.isEmpty() ? fallback : out;
    }
}
