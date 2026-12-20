package com.wails.app;

import android.content.Context;
import android.os.Build;
import android.os.VibrationEffect;
import android.os.Vibrator;
import android.util.Log;

import java.util.Locale;

/**
 * Haptic feedback patterns for the Android host. Types mirror the Wails v3
 * haptic vocabulary (selection, success, warning, error, impact-*); unknown
 * types fall back to a short 100 ms vibration for compatibility.
 */
final class Haptics {
    private static final String TAG = "WailsHaptics";

    private Haptics() {
    }

    static void perform(Context context, String type) {
        if (context == null) {
            return;
        }
        String t = type == null ? "" : type.trim().toLowerCase(Locale.ROOT);
        switch (t) {
            case "selection":
            case "tick":
            case "impact-light":
                oneShot(context, 10, 80);
                break;
            case "success":
            case "impact-medium":
                wave(context, new long[]{0, 12, 40, 18});
                break;
            case "warning":
            case "impact-heavy":
                wave(context, new long[]{0, 20, 60, 20});
                break;
            case "error":
                wave(context, new long[]{0, 30, 50, 30, 50, 30});
                break;
            default:
                oneShot(context, 100, VibrationEffect.DEFAULT_AMPLITUDE);
                break;
        }
    }

    private static Vibrator vibrator(Context context) {
        try {
            Vibrator v = (Vibrator) context.getSystemService(Context.VIBRATOR_SERVICE);
            if (v == null || !v.hasVibrator()) {
                return null;
            }
            return v;
        } catch (Exception e) {
            return null;
        }
    }

    private static void oneShot(Context context, int durationMs, int amplitude) {
        Vibrator v = vibrator(context);
        if (v == null) {
            return;
        }
        try {
            int ms = Math.max(1, Math.min(durationMs, 2000));
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                v.vibrate(VibrationEffect.createOneShot(ms, amplitude));
            } else {
                v.vibrate(ms);
            }
        } catch (Exception e) {
            Log.e(TAG, "one-shot haptic failed", e);
        }
    }

    private static void wave(Context context, long[] pattern) {
        Vibrator v = vibrator(context);
        if (v == null) {
            return;
        }
        try {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                v.vibrate(VibrationEffect.createWaveform(pattern, -1));
            } else {
                v.vibrate(pattern, -1);
            }
        } catch (Exception e) {
            Log.e(TAG, "waveform haptic failed", e);
        }
    }
}
