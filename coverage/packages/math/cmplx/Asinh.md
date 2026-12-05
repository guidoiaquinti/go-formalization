# Independent review of `math/cmplx.Asinh`

**Verdict: FAITHFUL**

The pinned entry point handles scalar axes and nonfinite cases before computing the rounded complex square, adding one, taking the square root, and taking the logarithm of the sum with the original input. The expanded theorems characterize the ordered shortcuts and spell out the rounded square for the general branch, including fused scalar operations. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/asin.go#L87-L118) · [Lean model](../../../../lean/GoLean/Math/Cmplx/AsinAcos.lean)

On Darwin/arm64 the original exact differential passed 61,156 profiles under Go 1.27.0 and Lean 4.35.0, comprising 1,156 boundary pairs and 20,000 pairs each with PCG seeds (17,0), (103,0), and (2027,0). Eighteen independent cases passed in Go and Lean. The cases cover signed and finite axes, representative NaN and infinity shortcuts, and four ordinary off-axis inputs with independently composed complex square, Sqrt, and Log expectations. [Comparison](../../../../difftest/math/cmplx/asinh-acosh/check.go) · [Reviewer control](../../../../difftest/math/cmplx/asinh-acosh/review-asinh/main.go)

## Earlier HOLLOW review

The original general theorem used the executable `addIEEE` helper on both sides, including the addition of one to the square's real component. A scratch mutation returning the first operand from the finite fallback when that operand was binary64 one compiled all theorems. For ordinary input `0.25+0.5i`, it produced words `4599784096019234981 4601969059297018788` instead of `4598740800614105233 4602693310434670990`. This leaves a material proof gap in the registered claim about the rounded complex formula. [Lean model](../../../../lean/GoLean/Math/Cmplx/AsinAcos.lean) · [Reviewer control](../../../../difftest/math/cmplx/asinh-acosh/review-asinh/main.go)

## Re-review after the rounded sum proof repair

The general-branch theorem now uses a separate word-level addition specification for the real and imaginary square, the addition of one, and the final additions before Log. The specification distinguishes NaN operands, same and opposite infinities, finite and infinite operands, paired negative zeros, and the rounded finite result. The bridge from the executable helper is kernel-checked for every input pair. The original dropped-addend mutation now fails the bridge. Scratch changes to the sign of the arm64 real-square product, the fused imaginary-square correction, and the signed-zero infinity shortcut were also rejected by their registered proofs. [Lean model](../../../../lean/GoLean/Math/Cmplx/AsinAcos.lean)

On the repaired baseline, all 61,156 exact profiles and all 18 independent controls passed again. The local scope remains Darwin/arm64 and compares result words or NaN classification. Native amd64 execution, NaN payloads, and floating exception flags remain outside the local check. [Comparison](../../../../difftest/math/cmplx/asinh-acosh/check.go) · [Reviewer control](../../../../difftest/math/cmplx/asinh-acosh/review-asinh/main.go)

The independent re-review used the current scoped comparison and control. The 61,156 shared comparison profiles and 18 controls passed again on pinned Go 1.27.0 darwin/arm64. Omitting the addition of one before the square root failed the general-component proof. The verdict models the pinned rounded expression, including the cancellation behavior already recorded in FINDINGS.md.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `9ea43b70940e8f5c938c61a44fce34fd729a05f39c94abef7aa98aa28381d210`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
