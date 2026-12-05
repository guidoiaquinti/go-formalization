# Independent review of `math/cmplx.Asin`

**Verdict: FAITHFUL**

The pinned entry point handles scalar axes and nonfinite cases before computing the rounded square and taking the logarithm of the sum of the rotated input and `Sqrt(1-z*z)`. Its final rotation uses the logarithm's imaginary component as real and negates its real component. The branch theorems characterize signed zeros and the ordered NaN and infinity cases. Independent word-level specifications pin the rounded square and additions, including explicit fused paths, before the existing Sqrt and Log models. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/asin.go#L51-L83) · [Lean model](../../../../lean/GoLean/Math/Cmplx/AsinAcos.lean)

On Darwin/arm64 the exact shared differential passed 60,961 profiles under Go 1.27.0 and Lean 4.35.0, comprising 961 boundary pairs and 20,000 pairs each with PCG seeds (17,0), (103,0), and (2027,0). Nineteen independent cases passed in Go and Lean. The cases cover signed and finite axes, NaN and infinity shortcuts, and four ordinary off-axis inputs with independently composed complex square, Sqrt, Log and rotation expectations. Local testing compares binary64 words or NaN classification. Native amd64 execution, NaN payloads, and floating exception flags remain outside the local check. [Comparison](../../../../difftest/math/cmplx/asin-acos/check.go) · [Reviewer control](../../../../difftest/math/cmplx/asin-acos/review-asin/main.go)

Scratch mutations that removed the imaginary sign flip of the square, removed the final imaginary sign flip, or normalized the signed-zero component of the infinite-imaginary shortcut all failed kernel checking. Shared adapter proofs also rejected adding rather than subtracting the arm64 imaginary square term and dropping the finite addend when adding to one. [Lean model](../../../../lean/GoLean/Math/Cmplx/AsinAcos.lean)

The independent re-review used the current scoped comparison and control. The shared 60,961 profiles and 19 independent controls passed again on pinned Go 1.27.0 darwin/arm64. Forcing positive imaginary zero on the scalar real-axis shortcut failed the real-axis theorems. This verdict covers the pinned branch order and rounding within the registered scope.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `04dc1177535ec66ac1633ded741b626e0e60a1ab94fbc418f7e608fe0e7e241c`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
