# Independent review of `go/types.Checker.index`

**Verdict: FAITHFUL**

Evidence SHA-256: `91fa0dcdbdee27223ad0198137d55fdbffdf4c675f1f09813cca598e49277b36`

The model represents operands after expression evaluation, distinguishing typed integers, integral and fractional untyped floats, dynamic integers, unknown constants, and nonnumeric values. It keeps the checked type and constant, applies the negative check and exclusive upper bound, and preserves the diagnostic position. Wider operands and expression evaluation remain outside the scope. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/go/types/index.go#L420-L479) · [Lean model](../../../lean/GoLean/Go/Types/CheckerSlices.lean)

The 78 index inputs cover the hypotheses of the registered theorems with limits of -1, 0, and 3. Typed uint8 constants, integral conversion, the dynamic sentinel, and failures are compared as observed Go results. The independent control checks six index witnesses against the directly invoked Go method and the Lean executable. An executable variant with an inclusive upper limit returned `int:3` for `index(3, 3)`. The real Go and Lean returned `invalid type:-1:bounds@2`. [Go fixture](../../../difftest/go/types/checker-slices/testdata/checker_slices_test.go) · [Reviewer control](../../../difftest/go/types/checker-slices/review/main.go)

On Go 1.27.0 and Lean 4.35.0 on darwin/arm64, the exact difference check passed all 9,782 shared profiles and the control passed all 15 shared witnesses after restoring the original executable.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.index
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-slices/review
```
