package com.wails.app;

import android.app.Activity;
import android.util.Log;

import androidx.appcompat.app.AlertDialog;

import org.json.JSONArray;
import org.json.JSONObject;

/**
 * Builds native AlertDialog message dialogs requested by the Go side.
 * optionsJson: {"title": "...", "message": "...",
 *  "buttons": [{"label": "...", "isCancel": bool, "isDefault": bool}]}
 * Reports the index of the pressed button in the original buttons array, or -1
 * when dismissed without a matching button.
 */
final class DialogHelper {
    private static final String TAG = "WailsDialog";

    private DialogHelper() {
    }

    static void show(final Activity activity, final WailsBridge bridge,
                     final int callbackID, final String optionsJson) {
        try {
            JSONObject options = new JSONObject(optionsJson == null ? "{}" : optionsJson);
            String title = options.optString("title", "");
            String message = options.optString("message", "");
            JSONArray buttons = options.optJSONArray("buttons");

            AlertDialog.Builder builder = new AlertDialog.Builder(activity);
            builder.setTitle(title);
            builder.setMessage(message);

            int count = buttons != null ? buttons.length() : 0;
            int cancelIndex = -1;
            for (int i = 0; i < count; i++) {
                if (buttons.getJSONObject(i).optBoolean("isCancel", false)) {
                    cancelIndex = i;
                    break;
                }
            }
            final int dismissIndex = cancelIndex;
            final WailsBridge target = bridge;
            builder.setOnCancelListener(d -> {
                if (target != null) target.dialogCallback(callbackID, dismissIndex);
            });

            if (count == 0) {
                builder.setPositiveButton(android.R.string.ok,
                        (d, w) -> {
                            if (target != null) target.dialogCallback(callbackID, -1);
                        });
            } else if (count <= 3) {
                // Map buttons to AlertDialog slots: the default (or last)
                // button is positive, the cancel button negative, any
                // remaining button neutral.
                int positive = -1;
                for (int i = 0; i < count; i++) {
                    if (buttons.getJSONObject(i).optBoolean("isDefault", false)) {
                        positive = i;
                        break;
                    }
                }
                if (positive == -1) {
                    positive = count - 1;
                    if (positive == cancelIndex && count > 1) {
                        positive = count - 2;
                    }
                }
                int negative = cancelIndex;
                if (negative == -1) {
                    for (int i = count - 1; i >= 0; i--) {
                        if (i != positive) {
                            negative = i;
                            break;
                        }
                    }
                }
                int neutral = -1;
                for (int i = 0; i < count; i++) {
                    if (i != positive && i != negative) {
                        neutral = i;
                        break;
                    }
                }

                final int positiveIdx = positive, negativeIdx = negative, neutralIdx = neutral;
                builder.setPositiveButton(buttons.getJSONObject(positive).optString("label", "OK"),
                        (d, w) -> {
                            if (target != null) target.dialogCallback(callbackID, positiveIdx);
                        });
                if (negative != -1) {
                    builder.setNegativeButton(buttons.getJSONObject(negative).optString("label", "Cancel"),
                            (d, w) -> {
                                if (target != null) target.dialogCallback(callbackID, negativeIdx);
                            });
                }
                if (neutral != -1) {
                    builder.setNeutralButton(buttons.getJSONObject(neutral).optString("label", ""),
                            (d, w) -> {
                                if (target != null) target.dialogCallback(callbackID, neutralIdx);
                            });
                }
            } else {
                // More than three buttons: show as a list.
                String[] labels = new String[count];
                for (int i = 0; i < count; i++) {
                    labels[i] = buttons.getJSONObject(i).optString("label", "");
                }
                builder.setItems(labels, (d, which) -> {
                    if (target != null) target.dialogCallback(callbackID, which);
                });
            }

            builder.show();
        } catch (Exception e) {
            Log.e(TAG, "show dialog failed", e);
            if (bridge != null) bridge.dialogCallback(callbackID, -1);
        }
    }
}
