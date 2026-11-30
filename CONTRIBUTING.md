# Contributing

For a false positive or a battery regression, include the output of `gobatt version`, the battery selection, a minimal example, and the expected and observed verdicts. Use the private reporting channel for security-sensitive findings. [Security reporting](SECURITY.md)

## Before a pull request

Use the Go version in `go.mod` and the host tools from CI. Run these checks from the toolkit checkout. [CI setup](.github/workflows/ci.yml)

```sh
scripts/check.sh
python3 tests/acceptance.py
```

For a gate change, include a small case that fails with the old behavior and passes with the fix. Battery changes belong with their curation record, extension recipe and regression probe. Keep product examples in adopter-owned files. The acceptance suite builds disposable projects and runs the real CLI against them. [Acceptance suite](tests/acceptance.py) · [Catalog](internal/catalog/batteries)
