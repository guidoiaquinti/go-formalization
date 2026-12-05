# Independent review of `math/cmplx.Exp`

**Verdict: FAITHFUL**

The pinned entry point preserves the imaginary zero for positive-infinite or NaN real components. For an infinite real component with a nonfinite imaginary component, the sign of the real infinity selects the result, including the imaginary zero's sign on the negative-infinity path. These early cases and their complement are covered by the registered theorems. The ordinary theorem delegates to scalar Exp and Rect, whose established component equation gives the separate sine and cosine products. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/exp.go#L51-L74) · [Lean model](../../../../lean/GoLean/Math/Cmplx/RectExp.lean)

On Darwin/arm64, the exact Go 1.27.0 and Lean 4.35.0 replay passed all 61,156 shared profiles. The corpus contains 1,156 boundary pairs and 20,000 each from PCG seeds (17,0), (103,0), and (2027,0). Twelve independent cases exercise signed zeros from infinite and NaN inputs of both signs, finite products at ±2⁻⁴⁰, and a finite real component with infinite angle. The finite nonunit-radius expectation uses the separately evaluated scalar Exp and an exact power-of-two product. NaN payloads and floating exception flags remain outside scope. [Comparison](../../../../difftest/math/cmplx/rect-exp/check.go) · [Reviewer control](../../../../difftest/math/cmplx/rect-exp/review-exp/main.go)

Replacing the copied imaginary zero with positive zero in the negative-infinity shortcut fails `exp_infiniteReal_nonfiniteImag`. Replacing the scalar exponential with a unit radius on an ordinary path fails `exp_ordinary`. [Lean model](../../../../lean/GoLean/Math/Cmplx/RectExp.lean)

The independent re-review used pinned Go 1.27.0 on darwin/arm64. Checked that the real-infinity shortcut preserves the imaginary zero sign before the ordinary scalar delegation. Forcing positive imaginary zero failed the infinity shortcut theorem. All twelve native and Lean controls passed.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `d1b365f827b1a764a27ff762f7e93ab1c532bc5b50fa36f4a9df91b0040a31fa`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
