# Share an application download

In configure, register the issuer and fixed public GET through options.Routes. Load signedlink.Load from SIGNED_LINK_KEYS_FILE once before serving; fail startup on error. Mount a private file, one line per key: primary or verify, a two-digit hex ID, then 64 hex digits from 32 random bytes. Use a separate ring per deployment. Stage verify keys everywhere before switching primary; retire after the last old issuance plus 15 minutes and 30 seconds skew. Drop compromised keys immediately.

Resolve the issuing member through tenancy.Scope and check the product permission to **share**, not merely view. Issue for the trusted workspace and resource ID, a constant deployment/verb/handler purpose and a short TTL. Build a URL from configured HTTPS origin, never Host. The link is forwardable and replayable until expiry.

At redemption accept exactly one raw query of the form `token=<base64url>`: no other parameters, duplicate keys, percent escapes or redirect target. Verify with the handler's constant purpose and current time **before lookup**. Use only the returned (workspace, resource) pair; recheck existence and shareability. Return a generic unavailable response for rejection. Set Cache-Control: no-store and Referrer-Policy: no-referrer on success and failure. Suppress token-bearing URLs in proxy, application, tracing and error logs before enabling the route. Test unauthorized issuance, wrong workspace, duplicate parameters and no token in captured logs.

For one-time actions store a hash of an opaque random token and consume atomically on confirmed POST, not GET.
