# Curation review, 2026-12-15

## Mailed code and link — ADOPT owned code on crypto/hmac · auth-code battery

There is no dominant Go package for this, and the work is small: derive a code, limit guesses, spend it once. Session, mail, jobs and shared limits are already in the project, so a package would add an adapter around each.

- The code and the link are HMACs of the request ID under `ACCOUNT_EMAIL_KEY`. Nothing to steal from the database or from job arguments, and a retried mail repeats the same code.
- A six-digit code has a million values. Five tries per request and 30 a day per address bound guessing; the link has 256 bits and no such limit, so using up the tries locks nobody out.
- Alternatives: [Ory Kratos](https://github.com/ory/kratos) and [Zitadel](https://github.com/zitadel/zitadel) are complete identity services with their own database and deployment. Choose one when several products must share accounts, or for SAML and directory sync.
- Risk: whoever reads the mailbox signs in, and mail delivery is part of sign-in availability. Offer `auth-passkey` or OIDC beside it. [OWASP authentication guidance](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html).
