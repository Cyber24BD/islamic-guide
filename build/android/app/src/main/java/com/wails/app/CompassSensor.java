package com.wails.app;

import android.content.Context;
import android.hardware.Sensor;
import android.hardware.SensorEvent;
import android.hardware.SensorEventListener;
import android.hardware.SensorManager;
import android.util.Log;

import org.json.JSONObject;

/**
 * Streams the device compass heading to JavaScript and Go listeners as the
 * "islamic-guide:compass" event: {"heading": degrees clockwise from magnetic
 * north, "accuracy": int}. The sensor is registered only while the activity is
 * resumed. When the device has no rotation-vector sensor (or it is unavailable)
 * the Qibla screen falls back to its manual bearing graphic.
 */
final class CompassSensor implements SensorEventListener {
    static final String EVENT = "islamic-guide:compass";
    private static final String TAG = "WailsCompass";

    private final Context context;
    private final WailsBridge bridge;
    private final float[] matrix = new float[9];
    private final float[] orientation = new float[3];
    private SensorManager manager;
    private Sensor rotation;
    private boolean warned = false;

    CompassSensor(Context context, WailsBridge bridge) {
        this.context = context;
        this.bridge = bridge;
    }

    /** Start streaming headings; safe to call repeatedly. */
    void start() {
        if (manager != null) {
            return;
        }
        try {
            SensorManager sm = (SensorManager) context.getSystemService(Context.SENSOR_SERVICE);
            if (sm == null) {
                return;
            }
            Sensor sensor = sm.getDefaultSensor(Sensor.TYPE_ROTATION_VECTOR);
            if (sensor == null) {
                sensor = sm.getDefaultSensor(Sensor.TYPE_GEOMAGNETIC_ROTATION_VECTOR);
            }
            if (sensor == null) {
                Log.i(TAG, "No rotation-vector sensor; compass uses the manual fallback");
                return;
            }
            if (sm.registerListener(this, sensor, SensorManager.SENSOR_DELAY_UI)) {
                manager = sm;
                rotation = sensor;
            }
        } catch (Exception e) {
            Log.e(TAG, "compass sensor start failed", e);
            manager = null;
            rotation = null;
        }
    }

    /** Stop streaming headings and release the sensor. */
    void stop() {
        if (manager == null) {
            return;
        }
        try {
            manager.unregisterListener(this);
        } catch (Exception ignored) {
        }
        manager = null;
        rotation = null;
    }

    @Override
    public void onSensorChanged(SensorEvent event) {
        if (event == null || event.values == null || event.values.length < 3) {
            return;
        }
        try {
            SensorManager.getRotationMatrixFromVector(matrix, event.values);
            SensorManager.getOrientation(matrix, orientation);
            double heading = Math.toDegrees(orientation[0]);
            heading = (heading % 360.0 + 360.0) % 360.0;
            WailsBridge b = bridge;
            if (b == null) {
                return;
            }
            JSONObject payload = new JSONObject();
            payload.put("heading", heading);
            payload.put("accuracy", event.accuracy);
            b.emitEvent(EVENT, payload.toString());
        } catch (Exception e) {
            if (!warned) {
                warned = true;
                Log.e(TAG, "compass heading computation failed", e);
            }
        }
    }

    @Override
    public void onAccuracyChanged(Sensor sensor, int accuracy) {
        // Heading accuracy travels with each reading.
    }
}
