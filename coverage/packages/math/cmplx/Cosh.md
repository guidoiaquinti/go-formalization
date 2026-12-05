# Independent review of `math/cmplx.Cosh`

**Verdict: FAITHFUL**

The pinned shortcuts obtain signed imaginary zeros from the product of the zero input and a zero with the sign of the nonfinite input. Infinite real parts with nonfinite imaginary parts produce positive infinity and NaN. A NaN real part with zero imaginary part retains that signed zero. Other cases multiply cosine by cosh and sine by sinh. Registered theorems characterize each shortcut and both rounded products of the modeled scalar pairs. NaN payloads and floating exception flags are outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/sin.go#L156) · [Lean model](../../../../lean/GoLean/Math/Cmplx/SinhCosh.lean)

On Darwin/arm64 the shared exact differential passed 61,600 profiles under Go 1.27.0 and Lean 4.35.0, comprising 1,600 boundary inputs and 20,000 pairs each with PCG seeds (17,0), (103,0), and (2027,0). The 16 independent Go and Lean cases use fixed expected words or NaN classification. They cover signed zeros and nonfinite shortcuts, ordinary finite products of different magnitudes and signs, and infinite real inputs with finite nonzero imaginary parts. [Comparison](../../../../difftest/math/cmplx/sinh-cosh/check.go) · [Reviewer control](../../../../difftest/math/cmplx/sinh-cosh/review-cosh/main.go)

The kernel rejected using cosh rather than sinh for the ordinary imaginary product and replacing either signed-zero multiplication shortcut with a constant positive zero. [Lean model](../../../../lean/GoLean/Math/Cmplx/SinhCosh.lean)

The independent re-review used pinned Go 1.27.0 on darwin/arm64. Checked the signed imaginary zero with an infinite real component and the two separate products in the finite branch. Forcing positive imaginary zero failed the infinite-real theorem. All sixteen controls passed.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `ca2c7478a20501ea7362203201b4f2c62ffe7ebb73b47e09dc9f88652580a297`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
