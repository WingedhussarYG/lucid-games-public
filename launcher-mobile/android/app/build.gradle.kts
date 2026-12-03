plugins {
    id("com.android.application")
    id("kotlin-android")
    // The Flutter Gradle Plugin must be applied after the Android and Kotlin Gradle plugins.
    id("dev.flutter.flutter-gradle-plugin")
}

android {
    namespace = "games.lucidpublic.launcher"
    compileSdk = flutter.compileSdkVersion
    ndkVersion = "27.0.12077973" // highest NDK the plugins ask for (file_picker, sqlite3_flutter_libs, webview_flutter_android)

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_11
        targetCompatibility = JavaVersion.VERSION_11
    }

    kotlinOptions {
        jvmTarget = JavaVersion.VERSION_11.toString()
    }

    defaultConfig {
        applicationId = "games.lucidpublic.launcher"
        // You can update the following values to match your application needs.
        // For more information, see: https://flutter.dev/to/review-gradle-config.
        minSdk = flutter.minSdkVersion
        targetSdk = flutter.targetSdkVersion
        versionCode = flutter.versionCode
        versionName = flutter.versionName
    }

    val releaseStore = providers.environmentVariable("LUCID_ANDROID_KEYSTORE").orNull
    if (releaseStore != null) {
        signingConfigs.create("distribution") {
            storeFile = file(releaseStore)
            storePassword = providers.environmentVariable("LUCID_ANDROID_STORE_PASSWORD").get()
            keyAlias = providers.environmentVariable("LUCID_ANDROID_KEY_ALIAS").get()
            keyPassword = providers.environmentVariable("LUCID_ANDROID_KEY_PASSWORD").get()
        }
    }

    buildTypes {
        release {
            // Without release credentials the APK is signed with the debug key: installable for testing, not for distribution.
            signingConfig = if (releaseStore != null) signingConfigs.getByName("distribution") else signingConfigs.getByName("debug")
        }
    }
}

flutter {
    source = "../.."
}
