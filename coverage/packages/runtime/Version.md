# Independent review of `runtime.Version`

**Verdict: FAITHFUL**

Evidence SHA-256: `2608da49aa9fc2f73ed39f9469c5e053cf3fdec7c7364f3c6553eda11adfd2b7`

The pinned source returns buildVersion directly. The Lean theorem equates the model's output to that build input for every string. The comparison supplies the pinned release independently and checks ordinary and trimpath binaries, build metadata, and the same result before and after modifying their environment. The native claim covers the pinned Go 1.27.0 release with normalized experiment flags. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/runtime/extern.go#L370-L377) · [Lean model](../../../lean/GoLean/Runtime/BuildQueries.lean) · [Comparison](../../../difftest/runtime/build-queries/check.go)

The independent control checks the release against the repository pin and executable metadata under three live environment settings. Returning the live GOROOT value fails all three settings. Development toolchains and compiler experiment suffixes are outside the native cases. [Control](controls/Version/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=Version
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/runtime/controls/Version
```
