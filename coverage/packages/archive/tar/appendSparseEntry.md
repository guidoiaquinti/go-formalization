# Independent review of `archive/tar.appendSparseEntry`

**Verdict: FAITHFUL**

The pinned source appends the entry below the 1,048,576-entry limit and returns nil with the exact limit error at or above the limit. The Lean equations establish ordered append and rejection for the two length ranges. The native fixtures also check the existing prefix, backing-storage reuse and growth, and that rejected appends do not write into spare capacity.

The Go 1.27.0 darwin/arm64 comparison passed 50,408 cases. It includes five fixed small cases, three cutoff cases, and 16,800 each from PCG seeds `(17,512)`, `(103,512)`, and `(2027,512)`. The independent native control fills the last permitted slot and then attempts another append using the returned slice while spare capacity remains. Three Lean rows check order, the last permitted append, and rejection at the cutoff. Changing the comparison from greater-than-or-equal to greater-than fails the rejection proof; prepending fails the append equation.

```sh
make diff TARGET=archive/tar PACKAGE=archive/tar SYMBOL=appendSparseEntry
```

[Model](../../../lean/GoLean/Archive/Tar/AppendSparseEntry.lean) · [Comparison](../../../difftest/archive/tar/append-sparse-entry/check.go) · [Independent control](../../../difftest/archive/tar/append-sparse-entry/review/main.go)

Evidence SHA-256: `adbc4629c23d9715c6e5ff0d7eafe9e396266ac193ebbeccf560e8ae3774b327`
