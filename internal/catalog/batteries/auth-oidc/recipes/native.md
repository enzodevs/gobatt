# Sign in from an Android or iOS app

The system shows the person's Google or Apple accounts; one tap gives the app an ID token, which the server exchanges for a session. No browser opens.

1. `POST /api/auth/providers/google/nonce` answers `{nonce}`. It works once, for ten minutes, in the same session.
2. Ask the system for an ID token, with that nonce unchanged.
3. `POST /api/auth/providers/google/token` `{"purpose": "sign_in", "id_token": "..."}` signs in. `connect` and `prove` work as in a browser.

**The session is a cookie.** Give the HTTP client a cookie jar kept in private storage (with OkHttp, a `CookieJar`) and use it for every call, the nonce included. Set `SESSION_LIFETIME` to how long people should stay signed in. Send no `Origin` header.

**Android, Credential Manager:**

```kotlin
val option = GetGoogleIdOption.Builder()
    .setServerClientId(WEB_CLIENT_ID) // OIDC_CLIENT_ID, not the Android one
    .setFilterByAuthorizedAccounts(true) // then false, if nobody signed in before
    .setAutoSelectEnabled(true)
    .setNonce(nonce)
    .build()
val result = CredentialManager.create(context)
    .getCredential(context, GetCredentialRequest(listOf(option)))
val idToken = GoogleIdTokenCredential.createFrom(result.credential.data).idToken
```

The same request can offer passkeys: add `GetPublicKeyCredentialOption` with the `publicKey` of `POST /api/auth/passkey-login/options`. Android also needs `/.well-known/assetlinks.json` on the passkeys' domain, and the app's origin (`android:apk-key-hash:...`) in `options.Passkeys.Origins`.

**iOS, Sign in with Apple:** set `request.nonce` and send `identityToken`. Put the bundle ID in `APPLE_NATIVE_CLIENT_IDS`; an app alone needs no other Apple setting. Google's iOS SDK also works: put its client ID in `OIDC_NATIVE_CLIENT_IDS`. Apple gives the name only the first time and only to the app: send it to your own profile operation. Apple requires that deleting the account also revokes its token.

GitHub has no ID tokens: open `/api/auth/github` in a browser tab.

Try it once on a real device: these steps were tested here with made-up tokens only.
