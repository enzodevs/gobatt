# Record a monetary amount

Store settled values as integer minor units with an explicit currency. Parse rates from decimal strings. Specify rounding and the currency scale at the settlement boundary. Carry any allocation remainder deterministically.

## Lockset dependencies

```sh
go get github.com/shopspring/decimal@v1.6.0
```

## Verification

Cover zero and three decimal currencies, halfway values and an allocation whose rounded shares must sum to the total. Run `gobatt check`.
