# Curation review, 2026-11-30

## 16. Money / decimal — ADOPT · accounting battery

Use integer minor units + explicit currency for settled payment amounts; **shopspring/decimal** for rates, tax and prorations needing decimal arithmetic. Construct from strings/integers, define scale and rounding at business boundaries, persist NUMERIC or integer amounts, not floats.
- **Evidence:** [`github.com/shopspring/decimal` v1.6.0](https://proxy.golang.org/github.com/shopspring/decimal/@v/v1.6.0.info) (2026-10-18; Go ≥1.10). [MIT; 7,531 stars; last commit 2026-11-01](https://github.com/shopspring/decimal); [issues 36 open / 0 closed](https://github.com/shopspring/decimal/issues). OSV 0; [Scorecard 5](https://api.securityscorecards.dev/projects/github.com/shopspring/decimal).
- [govalues/decimal](https://github.com/govalues/decimal): excellent checked overflow and bounded 19-digit half-even arithmetic, but pre-1.0, last tagged v0.1.36 and last default-branch commit both 2025-01-18. Prefer it only if that precision contract is desirable. `math/big.Rat` avoids rounding internally but does not define currency quantization.
- Risk: arbitrary precision is not a money type; bound input size and test ties, zero-/three-decimal currencies and allocation remainders.
