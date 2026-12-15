# Sign in with a mailed code

`auth-code` mails a code and a link to `PUBLIC_URL/account/code#<token>`. The starter serves that page and has the form; edit words and look freely, keep the path.

1. Show the form to signed-out visitors, in `src/pages/signed-out.tsx`: `export { CodeSignIn as SignedOut } from "./code-sign-in";`
2. Set `PUBLIC_URL` to the origin that serves the app (Vite's in development). Development mails are files in `DEV_MAIL_DIR`.

**Keep when you edit**
- The link signs in after a press. Mail scanners open links, and it works once.
- The token stays in the fragment; the request ID and the code stay in memory. Never log or store them.
- The code field keeps `autocomplete="one-time-code"` and `inputMode="numeric"`, and accepts "123 456" when pasted.
- The page says the same for every address: it must not tell who has an account.
- 429 `auth.code_use_link` means the link in the mail still works.

The address and "Mail me a code" on `/account/security` come from `src/security/code.tsx`.

Check by hand once: sign in with the code, then with the link in another browser, then open that link again.
