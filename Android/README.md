# GloveBox for Android (stub)

Kotlin and Jetpack Compose app, application ID `com.bytetale.glovebox`, Android 8.0 (API 26) or later.

## Build and test

Needs JDK 21 and an Android SDK with platform 37. Point `ANDROID_HOME` at the SDK,
or put `sdk.dir=/path/to/Sdk` in `local.properties` (not committed).

```bash
cd Android && ANDROID_HOME=$HOME/Android/Sdk ./gradlew :app:testDebugUnitTest :app:assembleDebug :app:lintDebug
```

The APK is written to `app/build/outputs/apk/debug/app-debug.apk`. Open a shop on a
connected device or emulator without scanning:

```bash
adb shell am start -a android.intent.action.VIEW -d glovebox://q/demo2kc -p com.bytetale.glovebox
```

## What works and what is a stub

| Feature | State |
|---|---|
| Scan a sticker (Google code scanner) | Needs Google Play services. No camera permission. The code is looked up in the loaded shop list |
| `glovebox://q/CODE` links from the web page | Works |
| Call the shop | Opens the dialer. Off for the sample shops, which have no number |
| Voice message | Records up to 60 s. **Sending is a stub**: nothing leaves the phone |
| Shops near you | Sorts the loaded shops by distance, on the phone |

Checked on an Android 16 (API 36) emulator: the app link, an unknown code, recording and
deleting a voice message, sorting by location, and opening the scanner. Reading a real
QR code with a camera, and placing a call, have not been tested.

## Shops from your server
By default the app has two built-in sample shops. To read the shops listed in the CRM, build with the
`catalog-api` address. From the emulator, your computer is `10.0.2.2`:

```bash
cd Android && ANDROID_HOME=$HOME/Android/Sdk ./gradlew :app:assembleDebug -PgloveboxApi=http://10.0.2.2:8085
```

Only debug builds allow `http`. A real phone cannot reach the local stack, which listens on localhost only.
This path has unit tests and builds; it has not been run on an emulator or phone. Voice messages still have
no server: no service accepts them. The app does not reserve pool numbers.

Text is in English only.

## App Links

A camera scan opens the app directly once both of these are done:

1. Build with `-PgloveboxHost=your.domain`.
2. Set `ANDROID_CERT_SHA256` for the web app, so it serves `/.well-known/assetlinks.json`.
   `./gradlew signingReport` prints the fingerprint of a signing key.
