# Independent review of `math/cmplx.Pow`

**Verdict: FAITHFUL**

The pinned zero-base path first tests the complex exponent for NaN, then distinguishes zero, negative and positive real components. A real NaN paired with an infinite imaginary component reaches the modeled panic because the complex NaN predicate gives infinity priority. For a nonzero base, the imaginary exponent can both change the radius and contribute to the angle before the two rectangular products are evaluated. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/pow.go#L50-L81) · [Lean model](../../../../lean/GoLean/Math/Cmplx/Pow.lean)

On Darwin/arm64, the original exact differential passed 62,640 cases under Go 1.27.0 and Lean 4.35.0. It covers 2,640 boundary cases and 20,000 each from PCG seeds (17,0), (103,0), and (2027,0). Seventeen independent control cases passed with the unmodified model. They exercise the ordered zero-base branches, signed-zero axes and real and complex powers with independently formed polar radii and angles. [Comparison](../../../../difftest/math/cmplx/pow/check.go) · [Reviewer control](../../../../difftest/math/cmplx/pow/review/main.go)

## Earlier HOLLOW review

The original complex exponent theorem delegates angle calculation to the same `addAngle` helper as the implementation. A scratch mutation replacing the finite fused result with its addend compiled every registered theorem. For `Pow(2, 1i)` on arm64, it returned binary64 words `4607182418800017408 0` instead of `4605103907604359765 4603930471077096940`. The latter pair is the rectangular result at unit radius and angle ln(2). This leaves a material proof gap in the registered claim about scalar polar arithmetic. [Lean model](../../../../lean/GoLean/Math/Cmplx/Pow.lean) · [Reviewer control](../../../../difftest/math/cmplx/pow/review/main.go)

## Re-review after the angle proof repair

The complex exponent theorem now states the angular result through the independent `polarAngleWord` specification. A kernel-checked equality connects it to the executable angle helper for every operand and fused-mode flag. The specification distinguishes the fused finite result, fallback addition, signed negative zero, and infinite or indeterminate products. The original dropped-FMA-product mutation now fails the equality proof. Two additional mutations that discarded the fallback addend or bypassed an infinite addend also failed. The earlier mutations that reordered zero-base NaN handling, replaced the panic with NaN, or omitted the real-exponent phase product were rejected by their registered theorems. [Lean model](../../../../lean/GoLean/Math/Cmplx/Pow.lean)

The repaired baseline passed the same 62,640 exact cases and all 17 independent controls on Darwin/arm64. The verdict applies to the registered domain and exact non-NaN result words, NaN classification, and panic text. Native amd64 execution and floating exception flags remain outside the local check. [Comparison](../../../../difftest/math/cmplx/pow/check.go) · [Reviewer control](../../../../difftest/math/cmplx/pow/review/main.go)

The independent re-review used the current scoped comparison and control. Pinned Go 1.27.0 darwin/arm64 matched Lean on 62,640 profiles and 17 independent controls. Replacing the mixed NaN/infinity zero-base panic with a NaN result failed the panic theorem. The verdict covers the registered sampled domain and the pinned panic already recorded as a finding.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `283181925e1e4e35c686624fe4305e68043df21158e3d65f317b0a42f6008c7f`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
