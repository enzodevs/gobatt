# Configure application sessions

Set `SESSION_COOKIE_NAME` to a distinct HTTP cookie name for each app sharing a host. Use `SESSION_LIFETIME=8h` for an eight-hour session. The defaults are `session` and `24h`. Cookie and server-side grant expiration use the same lifetime. The server retains the root path, HttpOnly and SameSite=Lax. Production requires HTTPS and secure cookies.

A cookie name change requires users to sign in again. Verify the emitted cookie name and exercise logout in each application independently.
