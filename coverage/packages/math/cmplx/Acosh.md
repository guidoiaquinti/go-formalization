# Independent review of `math/cmplx.Acosh`

**Verdict: FAITHFUL**

The pinned wrapper handles all signed complex zeros first, returning positive real zero and signed half-pi. For other inputs it rotates Acos according to whether the imaginary component is at most zero. The nonzero theorem explicitly distinguishes both signed zeros, negative and positive components, and a NaN comparison. The claim delegates the inner inverse function to its pinned model. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/asin.go#L139) · [Lean model](../../../../lean/GoLean/Math/Cmplx/AsinAcos.lean)

On Darwin/arm64 the exact shared differential passed 61,156 profiles under Go 1.27.0 and Lean 4.35.0. It covers 1,156 boundary pairs and 20,000 pairs each with PCG seeds (17,0), (103,0), and (2027,0). The 16 independent cases passed in Go and Lean. They cover signed zeros and axis values, finite arguments off both axes, infinities, and NaN classification. Most expected results come from explicit axis identities and scalar operations; the two off-axis cases use the upstream Asin result to check the wrapper independently. Local testing excludes native amd64, floating exception flags and NaN payloads. [Comparison](../../../../difftest/math/cmplx/asinh-acosh/check.go) · [Reviewer control](../../../../difftest/math/cmplx/asinh-acosh/review/main.go)

The kernel rejected treating positive zero as positive for the rotation, flipping the imaginary sign in the at-most-zero rotation, and returning positive half-pi for every signed zero. [Lean model](../../../../lean/GoLean/Math/Cmplx/AsinAcos.lean)

The independent re-review used the current scoped comparison and control. The 61,156 shared comparison profiles and 16 controls passed again on pinned Go 1.27.0 darwin/arm64. Making the zero branch return only positive half-pi failed the signed-zero theorem. The verdict models the pinned wrapper and its Acos dependency.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `aa9478f846e37d3574d9d0445aede8143dd10af1fd71286f9de9de1f346d2f05`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
