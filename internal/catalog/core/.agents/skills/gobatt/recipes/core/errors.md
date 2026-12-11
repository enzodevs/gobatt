# Give an error a stable code

Every API error body has a `code` (`internal/platform/problem`). `huma.Error404NotFound("...")` already answers with the code of its status, `not_found`; failed validation answers `validation_failed`. That is enough unless a client must tell two errors with one status apart. Then define it once, as a package variable, and return it:

```go
var errSoldOut = problem.Define(http.StatusConflict, "order.sold_out", "no seats left")

return nil, errSoldOut                         // in a handler
return nil, errSoldOut.With("row 7 is gone")   // same code, other detail
problem.Write(w, errSoldOut)                   // in a raw handler, instead of http.Error
```

Lint refuses `http.Error` outside `_test.go` files: it answers plain text, with no code. A handler that serves pages or files to people, or a test double in an ordinary file, may keep it with `//nolint:forbidigo // <reason>`.

Name codes `<resource>.<reason>`. A code is API: never rename one, and never call `Define` while serving. `detail` is for people and may change.

Clients match `code`, never `detail`. Run `scripts/gen.sh`: the contract lists every code as an enum, so in the `web` app `isCode(error, "order.sold_out")` fails `tsc` on a misspelled code. Translate by code in the client, with the status as fallback.

## Verification

Assert the status and the `code` in the handler's test.
