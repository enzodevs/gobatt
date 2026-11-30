# Sealed interfaces

Use a sealed interface when a value has a closed set of variants with different data. Put the marker method and variants in the same package. Annotate the interface so gochecksumtype checks its consumers.

```go
//sumtype:decl
type result interface { result() }

type accepted struct{ ID string }
type rejected struct{ Reason string }

func (accepted) result() {}
func (rejected) result() {}

func message(r result) string {
    switch v := r.(type) {
    case accepted:
        return v.ID
    case rejected:
        return v.Reason
    }
    return ""
}
```

Adding a variant requires updating every type switch. Run scripts/check.sh to locate incomplete switches. Chat settlements use this pattern to carry an approval proposal only for a pending turn.
