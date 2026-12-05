# Independent review of `go/types.assignOp`

**Verdict: FAITHFUL**

The pinned helper applies a signed interval guard before converting the eleven compound-assignment tokens to their corresponding binary operators. Its fallback is `token.ILLEGAL`. The Lean specification enumerates all eleven mappings independently and proves the fallback for every signed integer outside the interval. The guarded addition stays within the native signed range. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/go/types/stmt.go#L165-L171) · [Lean model](../../../../lean/GoLean/Go/Types/AssignOp.lean)

The differential check passed all 82 named-token profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The ten independent controls also exercised unnamed and synthetic signed values, including the native minimum and maximum. A mutant that widened the interval downward returned 11 instead of 0 for token 22. A mutant that changed the negative fallback returned -1 instead of 0 for the native minimum. The specification proof and control rejected both mutants. All ten controls passed against the restored model. [Go comparison](../../../../difftest/go/types/assign-op/check.go) · [Reviewer control](../../../../difftest/go/types/assign-op/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=assignOp
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/assign-op/review
```

Evidence SHA-256: `25864c8279fc7988f09d4507702cf689904ac6a46e1bb70bb20b3177a65fd8e9`
