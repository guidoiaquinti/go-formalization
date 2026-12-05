# Independent review of `math/cmplx.IsNaN`

**Verdict: FAITHFUL**

Theorems cover the two exhaustive outcomes: any infinite component forces false, and otherwise either component satisfying the separately proved scalar NaN classification makes the result true. The kernel rejected removing infinity precedence. The ten independent Go and Lean witnesses include both component orders of mixed infinity and NaN. NaN classification without the infinity guard disagreed on two witnesses. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/isnan.go#L9-L19) · [Lean model](../../../../lean/GoLean/Math/Cmplx/SignAndNaN.lean)

The Go 1.27.0 darwin/arm64 comparison passed 60,400 pairs, including 400 boundaries and 20,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. Floating exception flags are outside scope. [Comparison](../../../../difftest/math/cmplx/sign-and-nan/check.go) · [Reviewer control](../../../../difftest/math/cmplx/sign-and-nan/review/main.go)

```sh
make diff TARGET=math/cmplx PACKAGE=math/cmplx SYMBOL=IsNaN
```

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The fresh control covers both orders of the infinity/NaN mixture. Removing the infinity guard failed the precedence theorem.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `2a089ff77b99d5e0a9c8215aaaccd24d85b552fdef1086a41e6271930ceefb56`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
