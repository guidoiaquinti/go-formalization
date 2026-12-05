# Independent review of `archive/tar.invertSparseEntries`

**Verdict: FAITHFUL**

The pinned source skips zero-length occupied fragments, writes a gap only when its length is positive, and always appends the remaining logical extent, even when it is empty. The Lean proof derives this result from paired endpoints of the nonempty occupied intervals. The model covers valid inputs and the resulting list. The native fixtures additionally check in-place writes, allocation when capacity runs out, and preservation of the untouched tail.

The exact check agreed on 50,409 valid maps on Go 1.27.0 darwin/arm64. This included nine boundary cases and 16,800 each from PCG seeds `(17,512)`, `(103,512)`, and `(2027,512)`. The independent control checks an empty input interval before two adjacent occupied ranges. The complement includes the uninterrupted leading gap and the final zero-length interval. A second case checks that a trailing positive gap forces allocation after the leading gap has already been written. Omitting the final zero-length interval fails the Lean proof and would lose the final row in the first control.

```sh
make diff TARGET=archive/tar PACKAGE=archive/tar SYMBOL=invertSparseEntries
```

[Model](../../../lean/GoLean/Archive/Tar/SparseInvert.lean) · [Comparison](../../../difftest/archive/tar/sparse-invert/check.go) · [Independent control](../../../difftest/archive/tar/sparse-invert/review/main.go)

Evidence SHA-256: `27603b7e1ffccf7587c17a554e1c0c41ef3cd3374a226a2d211822b6011de6ec`
