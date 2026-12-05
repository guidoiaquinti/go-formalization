# Independent review of `io.MultiWriter`

**Verdict: FAITHFUL**

The equation fixes ordered concatenation of the projected writer groups. The Go constructor turns an ordinary writer into one entry and splices the stored list of each nested writer. The exact native comparison observes the flattened order and clears the input slice to check independence. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/io/multi.go#L127-L137) · [Lean model](../../../lean/GoLean/IO/MultiWriter.lean)

All four constructor profiles passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The shared driver also passed its 585 scripts for each write method. Two reviewer constructions interleave direct writers, an empty group, and a nested writer containing duplicates and a nil interface. Reversing the groups or retaining a nested wrapper as one entry disagrees on both controls. Reversing the groups in Lean broke the concatenation theorem. [Comparison](../../../difftest/io/multi-writer/check.go) · [Reviewer control](../../../difftest/io/multi-writer/review/main.go)

Lean takes the nested contents as input. Wrapper recognition and backing independence are tested natively. Later writes are outside this review.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=MultiWriter
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/io/multi-writer/review
```

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed four constructor profiles in the shared run. The registered independent control also passed. The verdict applies to the bounded claim in the record.

[Model](../../../lean/GoLean/IO/MultiWriter.lean) · [Comparison](../../../difftest/io/multi-writer/check.go)

Evidence SHA-256: `c7f6262e33b0921d22258d23644463a26589fa72fc6e60b4da49467985f246a6`
