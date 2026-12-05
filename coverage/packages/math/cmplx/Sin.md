# Independent review of `math/cmplx.Sin`

**Verdict: FAITHFUL**

The pinned entry point retains the signed imaginary zero when the real part is nonfinite, retains the complete signed input for zero real and infinite imaginary parts, and retains the signed real zero when the imaginary part is NaN. A nonfinite real part with infinite imaginary part returns a NaN real component and the original signed infinity. The remaining cases multiply sine by cosh and cosine by sinh. The registered theorems characterize each shortcut and the exact binary64 products of the modeled scalar pairs. NaN payloads and floating exception flags are outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/sin.go#L53) · [Lean model](../../../../lean/GoLean/Math/Cmplx/SinCos.lean)

On Darwin/arm64, the exact shared comparison passed 61,156 profiles under Go 1.27.0 and Lean 4.35.0. It uses 1,156 boundary pairs and 20,000 pairs each with PCG seeds (17,0), (103,0), and (2027,0). Nineteen independent cases passed in Go and Lean with fixed expected words or NaN classification. They cover signed zeros, nonfinite shortcuts, ordinary finite products at ±2⁻⁴⁰, and finite nonzero real with infinite imaginary input. [Comparison](../../../../difftest/math/cmplx/rect-exp/check.go) · [Reviewer control](../../../../difftest/math/cmplx/rect-exp/review-sin-cos/main.go)

Replacing the preserved imaginary zero with positive zero failed the shortcut theorem. Changing the ordinary product factors to swap the sine and cosine contributions failed the product theorem. [Lean model](../../../../lean/GoLean/Math/Cmplx/SinCos.lean)

The independent re-review used pinned Go 1.27.0 on darwin/arm64. Checked the special signed imaginary zero with a nonfinite real component and the ordinary sine/cosh and cosine/sinh products. Clearing the imaginary zero sign failed the nonfinite shortcut theorem. The shared nineteen controls passed.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `967fec855a4cfe79e9b0f5a16d5f7c7ef15429a1150cd1872d15bd939efb7d9d`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
