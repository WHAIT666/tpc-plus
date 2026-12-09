plugins {
    alias(libs.plugins.android.application) apply false
    // AGP 9 has Kotlin built in. Declaring the Kotlin plugin here puts our
    // Kotlin version on the build classpath instead of AGP's minimum.
    alias(libs.plugins.kotlin.android) apply false
    alias(libs.plugins.kotlin.compose) apply false
    alias(libs.plugins.kotlin.serialization) apply false
}
