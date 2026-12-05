# Independent review of `go/types.Checker.indexedElts`

**Verdict: FAITHFUL**

Evidence SHA-256: `abf5d4a6fad642bc85b0a9f8ff346af9865300f0ff9f49c0f33de2a548bb294c`

The model advances the cursor after each element, including after an invalid explicit key, and tracks visited indices only after valid keys. It preserves the maximum extent and reports a key failure or duplicate before checking value assignment. The pinned source makes the same choices. The model covers integer and Boolean literals for integer and Boolean targets, with source expressions already resolved. Nested, generic, and other assignment conversions remain outside scope. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/go/types/literals.go#L349-L389) · [Lean model](../../../lean/GoLean/Go/Types/CheckerSlices.lean)

The 4,448 indexed-element inputs exercise bounded and unbounded cases, empty and variable-length lists, and the hypotheses of all four registered theorems. The independent control checks four indexed-element witnesses against the directly invoked Go method and the Lean executable. An executable variant that suppressed duplicate-index diagnostics returned `2:assignment@17` for `[]int{1: 1, 1: true}`. The real Go and Lean returned `2:duplicate@14:assignment@17`, keeping the extent and diagnostic order. [Go fixture](../../../difftest/go/types/checker-slices/testdata/checker_slices_test.go) · [Reviewer control](../../../difftest/go/types/checker-slices/review/main.go)

On Go 1.27.0 and Lean 4.35.0 on darwin/arm64, the exact difference check passed all 9,782 shared profiles and the control passed all 15 shared witnesses after restoring the original executable.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.indexedElts
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-slices/review
```
