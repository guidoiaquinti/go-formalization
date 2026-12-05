# Independent review of `runtime.GOROOT`

**Verdict: FAITHFUL**

Evidence SHA-256: `e28ef49006fdcd19eac3eda95f89264b79e959ff9f5a29abf51f774c94ff1f04`

The pinned runtime looks up `GOROOT` in the startup environment and returns
the linker's `defaultGOROOT` when the lookup yields an empty string. The
linker omits the embedded root when the Go build clears it for trimpath.
The two registered theorems characterize the empty and nonempty branches
for arbitrary strings. Their inputs are the captured startup value and the
link-time string. To check the temporal assumption represented by the model
input, the Go comparison launches fresh processes and calls the public
API before and after modifying their live environment.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/runtime/extern.go#L344-L360) · [Startup lookup](https://github.com/golang/go/blob/go1.27.0/src/runtime/env_posix.go#L9-L20) · [Linker fallback](https://github.com/golang/go/blob/go1.27.0/src/cmd/link/internal/ld/main.go#L183-L189)

The exact comparison exercised eight native subprocesses and three phases
per process. The executable without trimpath takes its expected fallback
from the pinned toolchain's independently located root. The trimpath
executable expects an empty fallback. Both executables additionally test a
nonempty startup override and preserve bytes such as surrounding spaces.
Unset and explicitly empty startup variables exercise the same fallback.
The cases cover both theorem hypotheses. The observed root is compared
against a separately computed expectation in every phase. This review
covers the native, pinned runtime contract and leaves platform-specific
environment normalization outside scope.
[Model](../../../lean/GoLean/Runtime/BuildQueries.lean) · [Comparison](../../../difftest/runtime/build-queries/check.go)

The independent reviewer control builds ordinary and trimpath probes from
the pinned Go toolchain. Each executable runs in five fresh processes.
Each process uses four observations, first untouched and then after setting
a nonempty value, unsetting it, and setting an empty value. The control
also checks the child's live environment to verify that its changes actually
took effect. It asserts the following mismatch counts across 40 observations.

| Implementation | Mismatches |
| --- | ---: |
| Pinned `runtime.GOROOT` | 0 |
| Consult the current environment on each call | 22 |
| Always return the link-time fallback | 24 |
| Treat an explicitly empty startup variable as an override | 4 |
| Suppress startup overrides under trimpath | 12 |
| Trim whitespace from the startup string | 16 |
| Clean the startup path | 8 |

The scoped comparison and control replay passed on Go 1.27.0 darwin/arm64
without random seeds.

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=GOROOT
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./coverage/packages/runtime/controls/GOROOT
```

[Runnable reviewer control](controls/GOROOT/main.go)
