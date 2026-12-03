# Run an app command

For a one-off operation, put a small dispatcher in `cmd/app` and the actual work in the same `internal/<product>` service the HTTP route calls. Use `go run ./cmd/app reconcile -workspace …` locally; build the binary for scripts that need its exit status. Don't install a second production entrypoint or add Cobra for a few verbs.

Switch on the verb. Give each verb a `flag.FlagSet` with `flag.ContinueOnError`; validate required flags and reject extra arguments before opening a pool. Have `run(ctx, args, stdout, stderr)` return 0 for help/success, 2 for bad usage and 1 for a service failure. Write results to stdout, diagnostics to stderr; don't print credentials. Main supplies a signal-cancelled context. Close resources before returning from run.

Require an explicit workspace and an authorized, least-privileged operator identity for scoped work: a flag selects the target, not the authority. Don't boot the server, migrate or schedule work on invocation; if durability is required, enqueue through the product service.

## Verification

Test help and invalid input without database configuration; assert exit codes and output streams. Use a recording service to verify the workspace, zero calls on invalid input, service failure propagation and cancellation. Exercise one successful scoped operation against testdb.
