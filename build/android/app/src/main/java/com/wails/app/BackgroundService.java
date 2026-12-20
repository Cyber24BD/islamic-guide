package com.wails.app;

import android.app.Notification;
import android.app.Service;
import android.content.Intent;
import android.content.pm.ServiceInfo;
import android.os.Build;
import android.os.IBinder;

import androidx.annotation.Nullable;

/**
 * Minimal started foreground service. It does no work of its own: its purpose
 * is to keep the process alive (with the required ongoing notification) for
 * long-running background work such as reminder scheduling while the app is
 * backgrounded. Started from {@link WailsBridge#startForegroundService(String)}
 * and stopped with {@link WailsBridge#stopForegroundService()}.
 */
public class BackgroundService extends Service {
    public static final String ACTION_START = "com.islamicguide.app.FGS_START";
    private static final int NOTIFICATION_ID = 0x4947; // "IG"
    private static final int MAX_TITLE_CHARS = 120;
    private static final int MAX_TEXT_CHARS = 500;

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        String title = "Islamic Guide";
        String text = "Running in the background";
        if (intent != null) {
            title = NotificationHelper.clamp(intent.getStringExtra("title"), MAX_TITLE_CHARS, title);
            text = NotificationHelper.clamp(intent.getStringExtra("text"), MAX_TEXT_CHARS, text);
        }
        Notification n = NotificationHelper.foregroundNotification(this, title, text);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            startForeground(NOTIFICATION_ID, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC);
        } else {
            startForeground(NOTIFICATION_ID, n);
        }
        // Restart if the OS kills us while still wanted.
        return START_STICKY;
    }

    /**
     * Android 15 limits dataSync foreground services to six hours per day.
     * Stop cleanly when the system asks us to; the app can start the service
     * again on resume if it still needs background time.
     */
    @Override
    public void onTimeout(int startId, int fgsType) {
        stopSelf(startId);
    }

    @Nullable
    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }
}
