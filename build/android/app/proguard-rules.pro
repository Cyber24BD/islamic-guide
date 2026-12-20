# Project specific ProGuard rules. Release builds keep minification off, but
# these rules keep the bridge classes and JNI entry points intact if enabled.

# Keep native methods.
-keepclasseswithmembernames class * {
    native <methods>;
}

# Keep the Wails JNI host classes.
-keep class com.wails.app.WailsBridge { *; }
-keep class com.wails.app.MainActivity { *; }
