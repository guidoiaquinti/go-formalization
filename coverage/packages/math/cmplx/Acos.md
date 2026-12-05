# Independent review of `math/cmplx.Acos`

**Verdict: FAITHFUL**

The pinned wrapper subtracts the real component of Asin from the binary64 half-pi constant and independently negates the imaginary component. The component theorem fixes the half-pi word, separately rounded subtraction and sign-bit flip, including the NaN classification. The claim delegates the inner inverse function to its pinned model. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/asin.go#L133) · [Lean model](../../../../lean/GoLean/Math/Cmplx/AsinAcos.lean)

On Darwin/arm64 the exact shared differential passed 60,961 profiles under Go 1.27.0 and Lean 4.35.0. It covers 961 boundary pairs and 20,000 pairs each with PCG seeds (17,0), (103,0), and (2027,0). The 14 independent cases passed in Go and Lean. They cover signed zeros and axis values, finite arguments off both axes, infinities, and NaN classification. Most expected results come from explicit axis identities and scalar operations; the two off-axis cases use the upstream Asin result to check the wrapper independently. Local testing excludes native amd64, floating exception flags and NaN payloads. [Comparison](../../../../difftest/math/cmplx/asin-acos/check.go) · [Reviewer control](../../../../difftest/math/cmplx/asin-acos/review/main.go)

The kernel rejected both a one-bit change to the half-pi constant and removing the imaginary negation. [Lean model](../../../../lean/GoLean/Math/Cmplx/AsinAcos.lean)

The independent re-review used the current scoped comparison and control. The shared 60,961 profiles and 14 independent controls passed again on pinned Go 1.27.0 darwin/arm64. Returning the input imaginary component without negation failed both the single-component and complete component proofs. The verdict covers the wrapper and its pinned Asin dependency.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `0636a3d5c368649c48dbd7d25a70dbc7d80813deb6f15b37d39eff9aeb2773fc`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
