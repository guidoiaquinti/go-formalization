# Independent review of `archive/tar.statAtime`

**Verdict: FAITHFUL**

The Linux source passes `Atim.Unix()` to `time.Unix`. The Darwin source passes `Atimespec.Unix()` instead. Both select the access timestamp. The Lean theorem proves that the access components determine the result for every input, independently of the modification and change timestamps. The claim covers canonical Unix instants.

The exact Darwin arm64 comparison on Go 1.27.0 passed 50,441 profiles, including 40 boundaries, 16,800 per PCG seed pair `(17,512)`, `(103,512)`, and `(2027,512)`, and one real file stat. The exact fixture cross-compiled for Linux arm64 with the Linux source selected. Linux runtime execution remains pending. The independent Go control sets distinct access and modification times with `os.Chtimes`. The two Lean controls check distinct stat fields and a pre-epoch instant. Selecting modification time fails the theorem and would return the distinct modification timestamp in the control.

```sh
make diff TARGET=archive/tar PACKAGE=archive/tar SYMBOL=statAtime
```

[Model](../../../lean/GoLean/Archive/Tar/StatAtime.lean) · [Comparison](../../../difftest/archive/tar/stat-atime/check.go) · [Independent control](../../../difftest/archive/tar/stat-atime/review/main.go)

Evidence SHA-256: `ea8451ea949e6260900c7c3b28fb81110285762bd4c64b755b899c78050ba809`
