plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.compose)
}

android {
    namespace = "com.bytetale.glovebox"
    compileSdk = 37

    defaultConfig {
        applicationId = "com.bytetale.glovebox"
        minSdk = 26
        targetSdk = 36
        versionCode = 1
        versionName = "0.1.0"
        // The web domain printed on QR stickers. Set it with -PgloveboxHost=your.domain
        // The default can never resolve, so no real site is claimed by accident.
        manifestPlaceholders["gloveboxHost"] =
            providers.gradleProperty("gloveboxHost").getOrElse("glovebox.invalid")
        // The catalog-api address, set with -PgloveboxApi=https://api.your.domain
        // Empty builds an app with the sample shops. Release builds need https.
        val api = providers.gradleProperty("gloveboxApi").getOrElse("")
        require(api.isEmpty() || Regex("https?://[A-Za-z0-9.:/_-]+").matches(api)) { "bad gloveboxApi" }
        buildConfigField("String", "CATALOG_URL", "\"$api\"")
    }

    buildFeatures {
        compose = true
        buildConfig = true
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

dependencies {
    implementation(platform(libs.androidx.compose.bom))
    implementation(libs.androidx.compose.material3)
    implementation(libs.androidx.activity.compose)
    implementation(libs.androidx.core.ktx)
    implementation(libs.code.scanner)
    testImplementation(libs.junit)
    // Android's org.json is only a stub in local tests; this is the same API.
    testImplementation(libs.json)
}
