# Independent review of `go/types.compositeKind`

**Verdict: FAITHFUL**

The pinned helper switches on the result of `Underlying`. Its eleven genuine classes include basic types, which return empty, and signatures, tuples and unions, which have distinct labels. Lean projects the underlying class and proves the exact table entry for every class. It does not model type resolution or the defensive panic for an unrecognized underlying implementation. An internal untyped-nil basic descriptor is a tested basic input. A nil or custom malformed descriptor is outside scope. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/go/types/operand.go#L251-L277) · [Lean model](../../../../lean/GoLean/Go/Types/CompositeKind.lean)

The differential check passed all 67 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The independent control passed all 13 cases on the restored model. It covers each genuine underlying class plus an aliased slice and a constrained type parameter whose interface contains a union. The kernel proof and the control rejected mutants that labeled a tuple as a struct or returned a nonempty label for a basic type. [Go comparison](../../../../difftest/go/types/composite-kind/check.go) · [Reviewer control](../../../../difftest/go/types/composite-kind/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=compositeKind
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/composite-kind/review
```

Evidence SHA-256: `b24510cc1aab893dc798fb2f65199af1bc5d2eae748b43194371e62961771844`
