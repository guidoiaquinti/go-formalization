# Independent review of `go/types.typeParamsById.Swap`

**Verdict: FAITHFUL**

The pinned method uses a parallel assignment to exchange two slots. The model fixes the full slot state for every valid index pair. It also proves that an out-of-bounds index causes a panic before any slot changes. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/unify.go#L184) · [Lean model](../../../../lean/GoLean/Go/Types/TypeParamsByIdSwap.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the exact selector passed all 5,232 deterministic profiles. The suite exhausts ordered index pairs from −1 through length plus one over slices of length zero through four with two node identities and nil slots. Five independent controls exercise an interior subslice, nil slots, self-swap, and invalid first or second indices, checking prefix and spare-capacity sentinels. Lean rejects copying one slot into both positions or writing before a bounds panic. Exact panic text and the sorting algorithm are outside scope. [Comparison](../../../../difftest/go/types/type-params-by-id-swap/check.go) · [Reviewer control](../../../../difftest/go/types/type-params-by-id-swap/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=typeParamsById.Swap
```

Evidence SHA-256: `4928fbe6301dff6398f302eb5c501121c40d9b4d10dcae83a997eae756b7d4f7`
