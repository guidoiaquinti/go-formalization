# Independent review of `go/types.typeParamsById.Less`

**Verdict: FAITHFUL**

The pinned method reads the two selected type parameters and compares their unsigned IDs. The model fixes strict ordering for any two resolved IDs and panic occurrence when either slot cannot be resolved. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/unify.go#L183) · [Lean model](../../../../lean/GoLean/Go/Types/TypeParamsByIdLess.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the exact selector passed all 265 deterministic profiles. The corpus crosses ordered index pairs with genuine IDs, synthetic endpoint IDs, nil entries, and a nil slice. Five independent controls exercise opposite orderings around the signed boundary, distinct objects with equal IDs, a nil pointer, and an invalid index. Kernel checking rejects non-strict comparison and returning false when a slot is unresolved. The claim excludes exact panic text, ID generation, and sorting behavior. [Comparison](../../../../difftest/go/types/type-params-by-id-less/check.go) · [Reviewer control](../../../../difftest/go/types/type-params-by-id-less/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=typeParamsById.Less
```

Evidence SHA-256: `4bd14e4cfd684687f8be6d528cfd98be3165d21238ddcfaaf1752a9118442aa9`
