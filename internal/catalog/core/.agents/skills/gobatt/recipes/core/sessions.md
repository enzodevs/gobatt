# Configure application sessions

Set `SESSION_COOKIE_NAME` to a distinct HTTP cookie name for each app sharing a host. Use `SESSION_LIFETIME=8h` for an eight-hour session. The defaults are `session` and `24h`. Cookie and server-side grant expiration use the same lifetime. The server retains the root path, HttpOnly and SameSite=Lax. Production requires HTTPS and secure cookies.

In production prefer `SESSION_COOKIE_NAME=__Host-session`: browsers then refuse a session cookie planted by another subdomain. It is not the default because the name must not change under existing sessions, and browsers refuse it without `COOKIE_SECURE=true`, which plain-HTTP local development does not have. Keep `session` in the local `.env`.

A cookie name change requires users to sign in again. Verify the emitted cookie name and exercise logout in each application independently.
