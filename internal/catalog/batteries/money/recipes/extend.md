# Record a monetary amount

Store settled values as `int64` minor units plus an ISO 4217 currency code; keep the currency's scale (0, 2 or 3) in one table in code. Never use `float64` for money.

Parse rates and user-entered decimals with `new(big.Rat).SetString("12.345")`, which is exact. Multiply in `big.Rat` and round once, at the settlement boundary, with an explicitly named rule (half-even or half-up) written as a small tested function. Reject values that overflow `int64`.

Allocate a total across N parts (splits, refunds, taxes) with the largest-remainder method: floor every share, then hand the leftover minor units to the largest remainders in a deterministic order (ties by index). The shares always sum to the total.

If arithmetic across many call sites becomes unreadable, adopt the curated escalation `github.com/shopspring/decimal` at the lockset pin (`gobatt show money`); it is not drift.

## Verification

Cover zero- and three-decimal currencies, halfway values under the chosen rule, overflow, and an allocation whose rounded shares sum to the total. Run `gobatt check`.
