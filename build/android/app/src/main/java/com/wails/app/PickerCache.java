package com.wails.app;

import android.content.Context;
import android.database.Cursor;
import android.net.Uri;
import android.os.StatFs;
import android.provider.OpenableColumns;
import android.util.Log;

import androidx.annotation.Nullable;

import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;

/**
 * Copies documents chosen through the Storage Access Framework into the app
 * cache so Go receives real filesystem paths. Copies are bounded in count and
 * size, filenames are sanitized, and stale cache entries are pruned.
 */
final class PickerCache {
    private static final String TAG = "WailsPicker";
    static final long MAX_BYTES = 2L * 1024 * 1024 * 1024;
    private static final long MIN_FREE_BYTES = 16L * 1024 * 1024;
    private static final long MAX_AGE_MS = 24L * 60 * 60 * 1000;
    private static final int MAX_NAME_CHARS = 120;

    private PickerCache() {
    }

    /**
     * Copy a content URI into the app cache and return its filesystem path, or
     * null when the URI is unsafe, too large, or the copy fails.
     */
    @Nullable
    static String copyToCache(Context context, Uri uri) {
        if (context == null || !isSafeUri(uri)) {
            return null;
        }
        cleanupStale(context);

        String name = "document";
        long declaredSize = -1;
        try (Cursor cursor = context.getContentResolver().query(
                uri,
                new String[]{OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE},
                null, null, null)) {
            if (cursor != null && cursor.moveToFirst()) {
                int nameIdx = cursor.getColumnIndex(OpenableColumns.DISPLAY_NAME);
                if (nameIdx >= 0 && !cursor.isNull(nameIdx)) {
                    name = sanitizeFileName(cursor.getString(nameIdx));
                }
                int sizeIdx = cursor.getColumnIndex(OpenableColumns.SIZE);
                if (sizeIdx >= 0 && !cursor.isNull(sizeIdx)) {
                    declaredSize = cursor.getLong(sizeIdx);
                }
            }
        } catch (Exception ignored) {
        }

        if (declaredSize > MAX_BYTES) {
            return null;
        }
        File cacheDir = context.getCacheDir();
        long maxBytes = MAX_BYTES;
        try {
            StatFs stat = new StatFs(cacheDir.getAbsolutePath());
            long usable = stat.getAvailableBytes();
            if (usable <= MIN_FREE_BYTES) {
                return null;
            }
            maxBytes = Math.min(maxBytes, usable - MIN_FREE_BYTES);
        } catch (Exception ignored) {
        }
        if (declaredSize >= 0 && declaredSize > maxBytes) {
            return null;
        }

        File dir = new File(cacheDir, "wails-picker/" + System.nanoTime());
        if (!dir.mkdirs()) {
            return null;
        }
        File out = new File(dir, name);
        try {
            String cachePath = cacheDir.getCanonicalPath();
            String outPath = out.getCanonicalPath();
            if (!outPath.startsWith(cachePath + File.separator)) {
                deleteRecursively(dir);
                return null;
            }
        } catch (Exception e) {
            deleteRecursively(dir);
            return null;
        }

        try (InputStream in = context.getContentResolver().openInputStream(uri);
             OutputStream os = new FileOutputStream(out)) {
            if (in == null) {
                deleteRecursively(dir);
                return null;
            }
            byte[] buf = new byte[64 * 1024];
            long total = 0;
            int n;
            while ((n = in.read(buf)) > 0) {
                total += n;
                if (total > maxBytes) {
                    deleteRecursively(dir);
                    return null;
                }
                os.write(buf, 0, n);
            }
            return out.getAbsolutePath();
        } catch (Exception e) {
            deleteRecursively(dir);
            return null;
        }
    }

    /** Remove picker cache copies older than 24 hours. */
    static void cleanupStale(Context context) {
        try {
            File root = new File(context.getCacheDir(), "wails-picker");
            File[] entries = root.listFiles();
            if (entries == null) {
                return;
            }
            long cutoff = System.currentTimeMillis() - MAX_AGE_MS;
            for (File entry : entries) {
                if (entry.lastModified() < cutoff) {
                    deleteRecursively(entry);
                }
            }
        } catch (Exception ignored) {
        }
    }

    static void deleteRecursively(@Nullable File file) {
        if (file == null || !file.exists()) {
            return;
        }
        File[] children = file.listFiles();
        if (children != null) {
            for (File child : children) {
                deleteRecursively(child);
            }
        }
        //noinspection ResultOfMethodCallIgnored
        file.delete();
    }

    /** Only content:// URIs with an authority are safe to read or hand to the WebView. */
    static boolean isSafeUri(@Nullable Uri uri) {
        if (uri == null) {
            return false;
        }
        if (!"content".equals(uri.getScheme())) {
            Log.w(TAG, "Rejected unsafe file-chooser URI scheme");
            return false;
        }
        String authority = uri.getAuthority();
        return authority != null && !authority.isEmpty();
    }

    static String sanitizeFileName(@Nullable String raw) {
        if (raw == null) {
            return "document";
        }
        String base = new File(raw).getName();
        StringBuilder sb = new StringBuilder(Math.min(base.length(), MAX_NAME_CHARS));
        for (int i = 0; i < base.length() && sb.length() < MAX_NAME_CHARS; i++) {
            char c = base.charAt(i);
            boolean safe = (c >= 'a' && c <= 'z')
                    || (c >= 'A' && c <= 'Z')
                    || (c >= '0' && c <= '9')
                    || c == '.' || c == '-' || c == '_' || c == ' ' || c == '(' || c == ')';
            sb.append(safe ? c : '_');
        }
        String cleaned = sb.toString().trim();
        while (cleaned.startsWith(".")) {
            cleaned = cleaned.substring(1);
        }
        while (cleaned.endsWith(".")) {
            cleaned = cleaned.substring(0, cleaned.length() - 1);
        }
        if (cleaned.isEmpty() || "..".equals(cleaned)) {
            return "document";
        }
        return cleaned;
    }
}
