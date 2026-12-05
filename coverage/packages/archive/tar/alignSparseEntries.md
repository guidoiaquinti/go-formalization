# Independent review of `archive/tar.alignSparseEntries`

**Verdict: FAITHFUL**

The pinned source rounds starts up to the next 512-byte boundary, rounds stops down unless the stop is the logical file size, and compacts positive-length ranges in place. The Lean list model proves the same interval transformation and retains source order. The exact native fixture separately checks that compaction retains nilness, capacity, backing storage, and the untouched tail. Signed overflow is outside the registered arithmetic domain.

On Go 1.27.0 darwin/arm64 the comparison agreed on 50,409 valid maps, including nine boundary fixtures and 16,800 maps each from PCG seeds `(17,512)`, `(103,512)`, and `(2027,512)`. The independent native and Lean control checks that the range starting at 1540 with endpoint 2051 becomes the three-byte range starting at 2048 when 2051 is the logical size. With logical size 2052, the same input range disappears. Rounding down both endpoints would discard the three-byte range and fails the interval theorem.

```sh
make diff TARGET=archive/tar PACKAGE=archive/tar SYMBOL=alignSparseEntries
```

[Model](../../../lean/GoLean/Archive/Tar/SparseAlignment.lean) · [Comparison](../../../difftest/archive/tar/sparse-alignment/check.go) · [Independent control](../../../difftest/archive/tar/sparse-alignment/review/main.go)

Evidence SHA-256: `ad47b9b09d6c760b31dc6c9d1900d1347e0da227939e00ef4c399da9783f9294`
