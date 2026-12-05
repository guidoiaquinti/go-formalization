# Independent review of `math/cmplx.Sinh`

**Verdict: FAITHFUL**

The pinned shortcuts preserve the signed real zero when the imaginary part is nonfinite, the signed real infinity with zero or nonfinite imaginary input, and the signed imaginary zero when the real part is NaN. Other cases multiply cosine by sinh and sine by cosh. Registered theorems characterize each shortcut and both rounded products of the modeled scalar pairs. NaN payloads and floating exception flags are outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/sin.go#L86) · [Lean model](../../../../lean/GoLean/Math/Cmplx/SinhCosh.lean)

On Darwin/arm64 the shared exact differential passed 61,600 profiles under Go 1.27.0 and Lean 4.35.0, comprising 1,600 boundary inputs and 20,000 pairs each with PCG seeds (17,0), (103,0), and (2027,0). The 14 independent Go and Lean cases use fixed expected words or NaN classification. They cover signed zeros and nonfinite shortcuts, ordinary finite products of different magnitudes and signs, and infinite real inputs with finite nonzero imaginary parts. [Comparison](../../../../difftest/math/cmplx/sinh-cosh/check.go) · [Reviewer control](../../../../difftest/math/cmplx/sinh-cosh/review-sinh/main.go)

The kernel rejected swapping the sinh and cosh factors in the ordinary products and replacing a preserved negative real zero with positive zero. [Lean model](../../../../lean/GoLean/Math/Cmplx/SinhCosh.lean)

The independent re-review used pinned Go 1.27.0 on darwin/arm64. Checked the real zero sign with nonfinite imaginary input and its mapping to the ordinary scalar products. Replacing the returned real signed zero with positive zero failed the kernel. All fourteen controls passed.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `a5fe592b69be60040c5c3ccb02bd86c8e9bbd9d99bdfc145e6ea4c2851a1c20a`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
