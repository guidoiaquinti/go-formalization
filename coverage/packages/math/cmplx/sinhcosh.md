# Independent review of `math/cmplx.sinhcosh`

**Verdict: FAITHFUL**

The pinned helper uses the scalar hyperbolic functions through magnitude 0.5. Beyond that boundary, it subtracts or adds the rounded half reciprocal to the rounded halved exponential. The strengthened proofs characterize the branch boundary, the ordered rounded arithmetic, and the modeled exceptional outcomes when the exponential is NaN, infinite, or zero. The ordinary product equation also covers reciprocal overflow when the exponential is nonzero. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/sin.go#L176-L184) · [Lean model](../../../../lean/GoLean/Math/Cmplx/SinCos.lean)

On Darwin/arm64, the exact Go 1.27.0 and Lean 4.35.0 replay passed 60,039 profiles, including 39 boundaries and 20,000 each from PCG seeds (17,0), (103,0), and (2027,0). Fifteen independent cases passed, covering both signed zeros, ±0.5 and their next values away from zero, ordinary positive and negative Exp products, Exp overflow at 710, reciprocal overflow at -720 with nonzero Exp, Exp underflow at -800, infinities, and NaN. NaNs are observed by classification and floating exception flags remain outside scope. [Comparison](../../../../difftest/math/cmplx/sinhcosh/check.go) · [Reviewer control](../../../../difftest/math/cmplx/sinhcosh/review/main.go)

Using the large branch immediately at 0.5, omitting the half scaling of Exp, and treating the reciprocal of underflowed Exp as zero each failed the corresponding kernel proof. [Lean model](../../../../lean/GoLean/Math/Cmplx/SinCos.lean)

The independent re-review used the current scoped comparison and control. Pinned Go 1.27.0 darwin/arm64 matched Lean on 60,039 profiles and 15 independent controls. Adding instead of subtracting the half reciprocal in the first component failed the large-input product theorem. The verdict covers the pinned rounded Exp behavior, including the recorded overflow.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `0b5c85e44641cd95bd71823e43c5b09c4777a384e1b811fa5cdbf99ed8c0512f`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
