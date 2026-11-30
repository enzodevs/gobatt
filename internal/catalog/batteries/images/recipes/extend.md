# Resize an uploaded image

Use image.DecodeConfig before decoding pixels. Cap input bytes, dimensions and output size. Encode into a fresh buffer and publish a new blob only after successful completion. Trial govips when native codecs or measured throughput justify CGO.

## Lockset dependencies

```sh
go get github.com/davidbyttow/govips/v2@v2.20.0
```

## Verification

Test a truncated input, excessive dimensions and two workspaces with the same filename. Run `gobatt check`.
