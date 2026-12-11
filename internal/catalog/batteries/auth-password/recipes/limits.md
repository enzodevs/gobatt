# Account limits and stored data

Set these in `configure` in `cmd/server/app.go`. A zero field keeps the default, shown here:

```go
o.LoginLimits = password.LoginLimits{
	PerNetwork: 10,  // attempts by one network on one address
	PerAddress: 200, // by all networks on one address, except known ones
	AnyAddress: 300, // wrong passwords by one network, on all addresses
	Window:     15 * time.Minute,
	Remember:   30 * 24 * time.Hour, // a network stays known after a login
}
o.AccountLimits = password.AccountLimits{
	RegisterPerNetwork: 300, // an hour, by one network
	RegisterRepeats:    5,   // of those, for one address
	ResetPerNetwork:    300, // reset links an hour, by one network
	ResetRepeats:       5,   // of those, for one address
	ResetPerAddress:    20,  // an hour for one address, by all networks
	ConfirmationMails:  5,   // new links a day, per account
	RegisteredMails:    1,   // "you already have an account" a day; -1 sends none
	VerifyLink:         24 * time.Hour,
	ResetLink:          20 * time.Minute,
}
```

Keep `VerifyLink` at a day or more: the last link then works until more mail can be sent, so a stranger who spends `ConfirmationMails` cannot keep the owner from confirming.

## Many people behind one address

A network is an IPv4 address or an IPv6 /64. Correct passwords never count, so an office or a school signs in as often as it likes. But 300 wrong passwords from it in 15 minutes stop every sign-in from that network until the window ends: raise `AnyAddress`, `PerNetwork` and `RegisterPerNetwork` for large shared networks.

**Behind a proxy without `TRUSTED_PROXIES` everyone is one network**: anyone's 300 wrong passwords stop all sign-ins. Set it.

## What remains

A login or a completed reset clears an address's count, so someone who knows only the address cannot keep its owner out. Still:

- Someone on the owner's own network can use up its tries. Another network or a reset works.
- An attacker with many networks can hold `PerAddress` and spend `ResetPerAddress`; an owner on a new network waits.

## Stored personal data

`login_clients` keeps, per account, each network it signed in from and when, so that a flood from elsewhere does not stop its owner. The network is stored as an HMAC under `ACCOUNT_EMAIL_KEY`: a database dump alone does not give the address away, but it is still personal data. Name it in your privacy notice and in answers to access requests. Rows go with the account, and an hourly job deletes those older than `Remember`; it needs a running worker. A new `ACCOUNT_EMAIL_KEY` forgets every network.

`rate_limits` holds plain SHA-256 digests of addresses and emails; they are useless after a day and pruned.

## Verification

Test the limits you changed through `accounts.Handler`, then run `gobatt check`.
