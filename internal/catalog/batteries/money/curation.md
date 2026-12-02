# Curation review, 2026-12-01

## 18. Money — ADOPT · stdlib recipe

`int64` minor units plus a currency code store values; `math/big.Rat` parses decimal strings exactly and is rounded once, with a named rule, at the settlement boundary.
- **Why no package:** [shopspring/decimal](https://github.com/shopspring/decimal) wraps `big.Int`; `big.Rat` from the stdlib gives exact decimal parsing and arithmetic for the few boundary operations a backend needs (v0.2 stdlib-first rule).
- Upgrade path: shopspring/decimal (MIT) is the curated escalation, pinned in the lockset. Adopt it at that pin if decimal arithmetic spreads across many call sites; `doctor` does not report it as drift.
- Risk: floats sneaking in through JSON decoding; decode amounts as strings or integers.
