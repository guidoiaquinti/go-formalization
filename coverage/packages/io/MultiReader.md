# Independent review of `io.MultiReader`

**Verdict: FAITHFUL**

The theorem fixes the input sequence by value. The Go constructor copies its variadic slice; the exact comparison clears the caller's slice and verifies that the stored sequence is unchanged. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/io/multi.go#L73-L77) · [Lean model](../../../lean/GoLean/IO/MultiReader.lean)

All four constructor profiles passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The shared driver also passed its four EOF sentinel profiles and 259 read scripts. Two reviewer constructions keep a nested reader as a single input, preserve a duplicate and a nil interface, and retain the sequence after the caller overwrites its slice. Aliasing, reversing or flattening the input disagrees on these controls. Reversing the Lean sequence broke the order theorem. [Comparison](../../../difftest/io/multi-reader/check.go) · [Reviewer control](../../../difftest/io/multi-reader/review/main.go)

The review covers the constructor. The model projects values; slice independence is tested natively and allocation size is outside scope.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=MultiReader
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/io/multi-reader/review
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed four constructor profiles in the shared run. The registered independent control also passed. The verdict applies to the bounded claim in the record.

[Model](../../../lean/GoLean/IO/MultiReader.lean) · [Comparison](../../../difftest/io/multi-reader/check.go)

Evidence SHA-256: `16936512bcabe7552143bfa96c0bc11e2134126cf0bff65515f3bd486d312ae0`
