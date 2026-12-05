# Independent review of `math/cmplx.Cos`

**Verdict: FAITHFUL**

The pinned shortcuts use the negated zero input and the sign of the nonfinite component to compute the signed imaginary zero. Infinite imaginary parts with nonfinite real parts produce positive infinity and NaN. Zero real with NaN imaginary produces NaN and positive zero. The remaining cases multiply cosine by cosh and negated sine by sinh. The registered theorems characterize each shortcut and the exact binary64 products of the modeled scalar pairs. NaN payloads and floating exception flags are outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/sin.go#L124) · [Lean model](../../../../lean/GoLean/Math/Cmplx/SinCos.lean)

On Darwin/arm64, the exact shared comparison passed 61,156 profiles under Go 1.27.0 and Lean 4.35.0. It uses 1,156 boundary pairs and 20,000 pairs each with PCG seeds (17,0), (103,0), and (2027,0). Nineteen independent cases passed in Go and Lean with fixed expected words or NaN classification. They cover signed zeros, nonfinite shortcuts, ordinary finite products at ±2⁻⁴⁰, and finite nonzero real with infinite imaginary input. [Comparison](../../../../difftest/math/cmplx/rect-exp/check.go) · [Reviewer control](../../../../difftest/math/cmplx/rect-exp/review-sin-cos/main.go)

Replacing the signed imaginary zero shortcut with positive zero and replacing the positive-infinity shortcut with NaN each failed the corresponding theorem. Removing the sine negation failed the product theorem. [Lean model](../../../../lean/GoLean/Math/Cmplx/SinCos.lean)

The independent re-review used pinned Go 1.27.0 on darwin/arm64. Checked the zero-real, NaN-imaginary branch separately from the ordinary products that negate the sine term. Returning NaN in both components for that branch failed the kernel. The shared nineteen controls passed.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `18ea63de8de4eae0be3369c8d5342864a022dc7beda31c06c13a83da4ab6eac7`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
