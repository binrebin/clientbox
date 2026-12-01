# GloveBox for iPhone (stub)

SwiftUI app, bundle ID `com.bytetale.glovebox`, iOS 17 or later.

> **Never built or run.** It was written on a Linux machine without Swift or Xcode.
> Expect to fix compile errors on the first Mac build. The unit tests have not run either.

## Build on a Mac

```bash
brew install xcodegen
```

```bash
cd Apple && xcodegen generate && open GloveBox.xcodeproj
```

`xcodegen` creates the Xcode project, `Info.plist` and the entitlements file from `project.yml`.
Edit `project.yml`, not the generated files.

Test the logic without a simulator:

```bash
cd Apple/GloveBoxCore && swift test
```

The QR scanner needs a real device. In the simulator, open a shop with a link:

```bash
xcrun simctl openurl booted glovebox://q/demo2kc
```

## What works and what is a stub

| Feature | State |
|---|---|
| Scan a sticker (VisionKit) | Written. The code is looked up in sample data |
| `glovebox://q/CODE` links from the web page | Written |
| Call the shop | Written. Off for the sample shops, which have no number |
| Voice message | Records up to 60 s. **Sending is a stub**: nothing leaves the phone |
| Shops near you | Sorts the two **sample shops** by distance, on the phone |

To read the shops listed in the CRM, set `GLOVEBOX_API` in `project.yml` to the `https` address of
`catalog-api`; empty keeps the sample shops. **This code, like the rest of the Apple app, has never
been built.** Voice messages still have no server, and the app does not reserve pool numbers.

## Universal links

A camera scan opens the app directly once all of these are done:

1. Set `GLOVEBOX_HOST` in `project.yml` to the web domain.
2. Sign with a paid Apple developer team. A free team cannot sign the associated-domains
   entitlement; remove the `entitlements` block from `project.yml` to build with one.
3. Set `APPLE_TEAM_ID` for the web app, so it serves `/.well-known/apple-app-site-association`.
