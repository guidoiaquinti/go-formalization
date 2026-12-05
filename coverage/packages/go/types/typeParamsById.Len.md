# Independent review of `go/types.typeParamsById.Len`

**Verdict: FAITHFUL**

The pinned value receiver calls the built-in slice length operation. The model fixes the number of live slots for every projected slice and establishes that adding one slot increases the result by one regardless of the added slot's value. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/unify.go#L182) · [Lean model](../../../../lean/GoLean/Go/Types/TypeParamsByIdLen.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the exact selector passed all 6,436 deterministic profiles. The suite exhausts valid length and capacity pairs through 64 for nil, repeated, and mixed slot values. Five independent controls exercise a nil slice, an empty interior view with spare capacity, two views of the same slots with different capacities, and an isolated nil slot. Lean rejects reading capacity or counting only nonnil slots. The claim covers slice length; allocation and sorting are outside scope. [Comparison](../../../../difftest/go/types/type-params-by-id-len/check.go) · [Reviewer control](../../../../difftest/go/types/type-params-by-id-len/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=typeParamsById.Len
```

Evidence SHA-256: `69d229689cd39bcde42487e10aaf7109c9ac7b3c99f0b2efb53c736a9bd750bf`
