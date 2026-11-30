# Independent review of `go/types.asInterface`

**Verdict: FAITHFUL**

The controls check the exact underlying interface pointer and the type-parameter exclusion for an alias and a typed-nil parameter. Underlying evaluation would fail for the typed-nil parameter, making the early type-parameter dispatch observable.

Pinned Go 1.27.0 and compiled Lean agreed on 28 exhaustive fixture rows on darwin/arm64 across three declarations. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/interface-projection/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/interface-projection/review`.

Evidence SHA-256: `fcdc7e9c6ffc258c1eb66703b8acb62b67588e397857604666e049778163c604`
