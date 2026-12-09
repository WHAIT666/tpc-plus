plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
}

android {
    namespace = "io.github.whait666.tpcplus"
    // Compose 1.13 needs the 37.1+ SDK; 37.2 is the latest stable.
    compileSdk {
        version = release(37) {
            minorApiLevel = 2
        }
    }

    defaultConfig {
        applicationId = "io.github.whait666.tpcplus"
        // Her tablet runs a recent Android; 26 keeps adaptive icons and
        // modern APIs without special cases.
        minSdk = 26
        targetSdk = 37
        // The release workflow passes the version from the git tag
        // (vX.Y.Z -> code X*10000 + Y*100 + Z); local builds use these.
        versionCode = (findProperty("tpcplus.versionCode") as String?)?.toInt() ?: 4
        versionName = (findProperty("tpcplus.versionName") as String?) ?: "0.4.0"

        // The API server (ADR-021). HTTPS only: Android refuses cleartext.
        buildConfigField("String", "API_BASE_URL", "\"https://tpcplus-andre.duckdns.org/\"")
    }

    signingConfigs {
        // A fixed debug key, committed on purpose: every CI debug build then
        // installs over the last one and keeps the pairing. Debug keys are not
        // secret (Android's default one is the same on every machine); release
        // builds get their own secret key (ADR-023).
        getByName("debug") {
            storeFile = file("debug.keystore")
            storePassword = "android"
            keyAlias = "androiddebugkey"
            keyPassword = "android"
        }
        // The release key lives only in CI secrets and the author's offline
        // copy (ADR-023); without it, release builds are unsigned.
        val releaseKeystore = System.getenv("TPCPLUS_RELEASE_KEYSTORE")
        if (releaseKeystore != null) {
            create("release") {
                storeFile = file(releaseKeystore)
                storePassword = System.getenv("TPCPLUS_RELEASE_PASSWORD")
                keyAlias = "tpcplus-release"
                keyPassword = System.getenv("TPCPLUS_RELEASE_PASSWORD")
            }
        }
    }

    buildTypes {
        debug {
            buildConfigField("boolean", "UPDATES_ENABLED", "false")
        }
        release {
            // Not shrunk yet: one less thing to break on her tablet in M2.
            isMinifyEnabled = false
            signingConfig = signingConfigs.findByName("release")
            buildConfigField("boolean", "UPDATES_ENABLED", "true")
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    buildFeatures {
        compose = true
        buildConfig = true
    }

    testOptions {
        // Robolectric runs Compose UI tests on the JVM and needs the resources.
        unitTests.isIncludeAndroidResources = true
        // ScreenshotTest: real rendering on the JVM (Robolectric native graphics).
        unitTests.all { it.systemProperty("robolectric.pixelCopyRenderMode", "hardware") }
    }

    lint {
        abortOnError = true
        checkReleaseBuilds = true
    }
}

dependencies {
    implementation(libs.androidx.core.ktx)
    implementation(libs.androidx.lifecycle.runtime.ktx)
    implementation(libs.androidx.activity.compose)
    implementation(platform(libs.androidx.compose.bom))
    implementation(libs.androidx.compose.ui)
    implementation(libs.androidx.compose.ui.tooling.preview)
    implementation(libs.androidx.compose.material3)
    implementation(libs.androidx.lifecycle.viewmodel.compose)
    implementation(libs.retrofit)
    implementation(libs.retrofit.kotlinx.serialization)
    implementation(libs.okhttp)
    implementation(libs.kotlinx.serialization.json)
    debugImplementation(libs.androidx.compose.ui.tooling)
    debugImplementation(libs.androidx.compose.ui.test.manifest)

    testImplementation(libs.junit)
    testImplementation(libs.kotlinx.coroutines.test)
    testImplementation(libs.okhttp.mockwebserver)
    testImplementation(libs.snakeyaml)
    testImplementation(libs.robolectric)
    testImplementation(platform(libs.androidx.compose.bom))
    testImplementation(libs.androidx.compose.ui.test.junit4)
}
