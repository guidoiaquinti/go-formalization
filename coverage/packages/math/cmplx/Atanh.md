# Independent review of `math/cmplx.Atanh`

**Verdict: FAITHFUL**

The pinned helper rotates the input into complex Atan with `(-imaginary, real)`, then returns its imaginary component and the sign-flipped real component. The strengthened theorem fixes both output components and expands the output sign flip to the exact binary64 sign mask. The helper delegates calculation and exceptional outcomes to the modeled complex Atan. Dropping the output sign flip still satisfies the one-component theorem and fails the strengthened component theorem. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/asin.go#L217-L221) · [Lean model](../../../../lean/GoLean/Math/Cmplx/AtanAtanh.lean)

On Darwin/arm64, the exact Go 1.27.0 and Lean 4.35.0 replay passed 61,156 shared profiles. The corpus contains 1,156 boundary pairs and 20,000 each from PCG seeds (17,0), (103,0), and (2027,0). Fifteen independent cases passed, including all four signed-zero inputs, real and imaginary axes, ±1 poles, infinite imaginary inputs, NaN classification, and two mixed finite inputs. For the mixed inputs, the control checks exact rotation with word-level sign flips and the independently evaluated finite mathematical formula within a tolerance. This review covers the pinned composition semantics. Native amd64 execution, NaN payloads, and exception flags remain outside the checked scope. [Comparison](../../../../difftest/math/cmplx/atan-atanh/check.go) · [Reviewer control](../../../../difftest/math/cmplx/atan-atanh/review-atanh/main.go)

The independent re-review used the current scoped comparison and control. Pinned Go 1.27.0 darwin/arm64 matched Lean on 61,156 shared profiles and 15 independent controls. Omitting the imaginary output sign flip failed the complete rotation proof. The verdict covers the pinned rotation into and out of Atan.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `b260b694679017b6fd70e3a8795da1bf77b37044a2625bc9e1ae797aa77f6cba`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
