# Independent review of `go/types.btoi`

**Verdict: FAITHFUL**

The pinned helper returns zero for false and one for true. The two Lean equations characterize every Boolean input and the results fit in a Go int on every supported architecture. The exhaustive differential compares both outputs directly. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/go/types/hash.go#L303-L309) · [Lean model](../../../../lean/GoLean/Go/Types/Btoi.lean) · [Go comparison](../../../../difftest/go/types/btoi/check.go)

The independent reviewer control calls the pinned helper on a mixed trace and checks its packed result. It checks each Lean output in the same trace. The always-zero mutant failed the true equation and returned zero on the first row. The always-one mutant failed the false equation and returned one on the second row. The restored Go and Lean control passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. [Reviewer control](../../../../difftest/go/types/btoi/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=btoi
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/btoi/review
```

Evidence SHA-256: `d4526f837eba34525748f49462a0969b365953c8baf634ccb0d36f6b77451692`
