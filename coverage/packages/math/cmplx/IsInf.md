# Independent review of `math/cmplx.IsInf`

**Verdict: FAITHFUL**

The theorem gives the exact two signed infinity words independently for both components. The kernel rejected omitting the imaginary component. The independent Go and Lean witnesses include either infinity sign, infinity in each component, NaN and infinity mixtures, signed zero, and subnormals. A real-only classifier disagreed on two witnesses. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/isinf.go#L10-L15) · [Lean model](../../../../lean/GoLean/Math/Cmplx/SignAndNaN.lean)

The Go 1.27.0 darwin/arm64 comparison passed 60,400 pairs, including 400 boundaries and 20,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. Ten independent control rows passed. Floating exception flags are outside scope. [Comparison](../../../../difftest/math/cmplx/sign-and-nan/check.go) · [Reviewer control](../../../../difftest/math/cmplx/sign-and-nan/review/main.go)

```sh
make diff TARGET=math/cmplx PACKAGE=math/cmplx SYMBOL=IsInf
```

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The fresh control covers both infinity signs in either component, including an infinity paired with a NaN. Omitting the imaginary classifier failed the component theorem.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `b4abecd81352071a88d509926135d3834706a6dac3c492d39b474095a8abc56f`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
