# Independent review of `go/types.Checker.sliceExpr`

**Verdict: FAITHFUL**

Evidence SHA-256: `08f7c8855277b93e910910a81c9d9996f81020e24b97c7436e9eb404ce01bff5`

The model starts after base and bound expression resolution. The pinned implementation selects the result type, adds one to the known static capacity for index checking, checks low, high, and maximum independently, and reports the first reversed pair of known bounds. The model preserves those decisions, including an unaddressable array and full slicing of strings. Generic type sets, malformed syntax, and expression evaluation remain outside the scope. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/go/types/index.go#L233-L400) · [Lean model](../../../lean/GoLean/Go/Types/CheckerSlices.lean)

The differential fixture checks 5,256 slice inputs, including zero and differing known capacities, dynamic and fractional bounds, and the hypotheses of all four registered slice theorems. The independent control checks five slice witnesses against the directly invoked Go method and the Lean executable. An executable variant that lowered addressable-array capacity by one rejected `A[:3]` with `bounds@5`. The real Go and Lean results preserve the valid `[]int` result without a diagnostic. [Go fixture](../../../difftest/go/types/checker-slices/testdata/checker_slices_test.go) · [Reviewer control](../../../difftest/go/types/checker-slices/review/main.go)

On Go 1.27.0 and Lean 4.35.0 on darwin/arm64, the exact difference check passed all 9,782 shared profiles and the control passed all 15 shared witnesses after restoring the original executable.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.sliceExpr
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-slices/review
```
