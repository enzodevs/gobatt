# Export opt-in traces

Configure the provider only when an exporter endpoint is enabled. Name spans by operation and use an allowlist of attributes. Propagate cancellation and flush the provider with a bounded shutdown deadline.

## Lockset dependencies

```sh
go get go.opentelemetry.io/otel/sdk@v1.47.0
go get go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp@v1.47.0
```

## Verification

Use an in-memory exporter. Assert the span structure and absence of prompts, document text, bearer tokens and mail addresses. Run `gobatt check`.
