# Independent review of `archive/tar.statCtime`

**Verdict: FAITHFUL**

The Linux implementation delegates `Ctim.Unix()` to `time.Unix`; Darwin delegates `Ctimespec.Unix()`. The Lean model proves that the result takes both components from the change timestamp and ignores access and modification. The claim covers canonical Unix instants.

The Darwin arm64 comparison on Go 1.27.0 passed 50,441 profiles, including 40 boundaries, 16,800 each for PCG seed pairs `(17,512)`, `(103,512)`, and `(2027,512)`, and one real file stat. The exact comparison fixture cross-compiled for Linux arm64 with the Linux source selected. Linux runtime execution remains pending. The independent Go control supplies distinct stat fields and expects a change timestamp one nanosecond before the epoch. The Lean control also exchanges the access and modification timestamps while requiring the same result. Choosing modification instead fails the projection theorem and returns a distinct timestamp in the control.

```sh
make diff TARGET=archive/tar PACKAGE=archive/tar SYMBOL=statCtime
```

[Model](../../../lean/GoLean/Archive/Tar/StatCtime.lean) · [Comparison](../../../difftest/archive/tar/stat-ctime/check.go) · [Independent control](../../../difftest/archive/tar/stat-ctime/review/main.go)

Evidence SHA-256: `e4bdf3d870fafbe46674b4893dac3924a9a88e7148f875fb3bd67e8c03db61d6`
