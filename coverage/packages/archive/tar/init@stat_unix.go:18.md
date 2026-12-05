# Independent review of `archive/tar.init@stat_unix.go:18`

**Verdict: FAITHFUL**

The pinned initialization installs `statUnix` as `sysStat`. The two Lean theorems characterize replacement of any prior hook and delegation of metadata to the installed callback. The native fixture checks the startup callback identity and observes its effects through `FileInfoHeader`, with name lookup disabled.

The exact Go 1.27.0 darwin/arm64 comparison passed 12 deterministic cases across a regular file, directory, and symlink. The fixture cross-compiled for Linux arm64. Linux runtime execution remains pending. The independent native control calls the already-installed hook with synthetic ownership metadata and checks that it updates the owner IDs and timestamps while preserving existing names and the header type. Two Lean rows check delegation with and without metadata. Leaving the previous hook installed fails the installation proof and would leave the ownership unchanged in the control.

```sh
make diff TARGET=archive/tar PACKAGE=archive/tar SYMBOL=init@stat_unix.go:18
```

[Model](../../../lean/GoLean/Archive/Tar/StatUnixInit.lean) · [Comparison](../../../difftest/archive/tar/stat-unix-init/check.go) · [Independent control](../../../difftest/archive/tar/stat-unix-init/review/main.go)

Evidence SHA-256: `051ece4669d4ca1332cf256cfbe8a46f6eed6b18eb98c2f11293974330e7bb3e`
