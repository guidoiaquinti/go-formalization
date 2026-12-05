# Independent review of `math/cmplx.Rect`

**Verdict: FAITHFUL**

The pinned entry point obtains sine and cosine from `math.Sincos`, then multiplies the radius separately by cosine for the real component and by sine for the imaginary component. The strengthened product theorem fixes both the operand order and destination component for every modeled Sincos pair. Separate theorems characterize nonfinite angles and the positive-infinite radius at zero angle. The model delegates finite multiplication and trigonometric calculation to the existing binary64 models. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/rect.go#L10-L13) · [Lean model](../../../../lean/GoLean/Math/Cmplx/RectExp.lean)

On Darwin/arm64, the exact selector passed all 61,156 shared profiles on Go 1.27.0 and Lean 4.35.0. This includes 1,156 boundary pairs and 20,000 each from PCG seeds (17,0), (103,0), and (2027,0). Eight independent cases passed in Go and Lean with fixed expected words: signed-zero products, finite products at angles ±2⁻⁴⁰, infinite radii with both zero and nonzero angles, a NaN radius, and an infinite angle. NaNs are observed by classification and floating exception flags remain outside scope. [Comparison](../../../../difftest/math/cmplx/rect-exp/check.go) · [Reviewer control](../../../../difftest/math/cmplx/rect-exp/review-rect/main.go)

Swapping the product components for nonzero angles and normalizing negative zero in the imaginary product were tested separately as scratch mutations. Each was rejected by the strengthened `rect_products` theorem. [Lean model](../../../../lean/GoLean/Math/Cmplx/RectExp.lean)

The addition of the Exp theorems leaves the Rect definition, its theorem statements, shared comparison, and reviewer control unchanged. The shared 61,156-profile replay and all eight Rect reviewer cases passed on the updated baseline.

The independent re-review used pinned Go 1.27.0 on darwin/arm64. Checked the separate rounded sine and cosine products and the nonfinite-angle branch. Swapping the products failed both the component theorem and the infinite-radius zero-angle theorem. The eight native and Lean control cases passed.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `9f2683e919d8b1f6bb55c2ad6b8187f5d8e049a9b484ff7978e3443ea8db1790`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
