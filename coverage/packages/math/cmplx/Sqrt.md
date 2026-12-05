# Independent review of `math/cmplx.Sqrt`

**Verdict: FAITHFUL**

The pinned entry point handles both axes and imaginary infinity before rescaling the nonzero components. The axis theorems characterize the signed zeros and separately rounded imaginary halving. The off-axis theorem fixes both scale words around the magnitude threshold of four, the two rounded operations that produce the square-root argument, and the multiplication and division that assemble the components. The sign of the scaled imaginary component is tested after rounding. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/sqrt.go#L58-L107) · [Lean model](../../../../lean/GoLean/Math/Cmplx/Sqrt.lean)

On Darwin/arm64 the exact comparison passed 61,521 profiles under Go 1.27.0 and Lean 4.35.0, comprising 1,521 boundary inputs and 20,000 pairs each with PCG seeds (17,0), (103,0), and (2027,0). Thirty-four independent controls passed in Go and Lean. The cases include signed axes, NaN and infinity classifications, and exact rectangular roots in each quadrant at three binary scales. Three pinned subnormal cases preserve both behaviors already recorded in the findings. NaN payloads, floating exception flags and native amd64 execution are outside this review's local checks. [Comparison](../../../../difftest/math/cmplx/sqrt/check.go) · [Reviewer control](../../../../difftest/math/cmplx/sqrt/review/main.go) · [Findings](../../../../FINDINGS.md#mathcmplx-sqrt-loses-the-smallest-imaginary-input-before-taking-the-square-root)

Scratch mutations that changed the large input scale, swapped the components for a negative scaled real part, treated scaled negative zero as strictly negative, dropped the real-axis sign, or skipped halving the imaginary-axis input were each rejected by the corresponding theorem. [Lean model](../../../../lean/GoLean/Math/Cmplx/Sqrt.lean)

The independent re-review used the current scoped comparison and control. Pinned Go 1.27.0 darwin/arm64 matched Lean on 61,521 profiles and 34 independent controls. Erasing the sign of the imaginary zero at a zero input failed the signed-zero theorem. The re-review preserves the recorded pinned behavior at the subnormal boundaries.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `7e7d64262cf59d0a436e2126d31e45bedb9f7b95aa2e1802b18d901ba60eb509`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
