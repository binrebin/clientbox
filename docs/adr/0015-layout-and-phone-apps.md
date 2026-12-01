# 0015: Folders per platform, and phone apps

**Status:** accepted

## Decisions
- Server code lives in `Backend/`, web apps in `WebFrontend/`, phone apps in `Android/` and `Apple/`. Code was
  moved, not copied, so there is one copy of each file. `deploy/`, `docs/`, `Makefile` and Compose stay at the root.
- Phone apps are native: Kotlin with Jetpack Compose, and SwiftUI. Both use the app ID `com.bytetale.glovebox`.
- The sticker still holds one web address, `/q/CODE`. A camera scan opens the web call page, which offers the
  phone's own dialer and a button for the matching app. App Links and universal links will open the app directly
  once a domain, signing fingerprint and Apple team ID are configured.

## Open before a voice message can count
- **Who sent it?** A call carries a caller number, which gives one number one vote. A recording uploaded by an app
  carries none. Counting it needs the app to verify the user's phone number (for example by SMS code). Until then
  a voice message must not change any rating.
- Consent wording, how long audio is kept, and erasure need legal review (DPDP Act).
- Upload limits and abuse checks do not exist, because there is no upload API.

## Update, 2026-12-01
The call page shows the dialer button, app buttons and call notice only when there is a number to call. A shop
without one shows that calling is not available.
