# Independent review of `math/cmplx.Atan`

**Verdict: FAITHFUL**

The pinned entry point handles the real and imaginary axes before classifying infinite and NaN inputs. Its finite branch computes the rounded radicand, reduces the phase, checks the lower sum of squares for zero, and forms the logarithm of the ratio of upper and lower sums. The registered equations pin the branch order, nonfinite output signs, and composition with the scalar word models. The finite specification independently spells out the sign mask, thresholds and architecture-specific fusion, distinguishing the arm64 subtraction and accumulation from the other profiles. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/asin.go#L184-L214) · [Lean model](../../../../lean/GoLean/Math/Cmplx/AtanAtanh.lean)

Four scratch mutations failed kernel checking. Replacing radicand subtraction by addition and disabling fused arm64 square accumulation each failed the corresponding specification equality. Reversing the sign gate controlling phase reduction failed the general component theorem. Replacing a nonfinite imaginary signed zero with positive zero failed the infinity theorem. The checked dependencies use only the permitted standard axioms.

The exact replay passed 61,156 shared Go 1.27.0 and Lean 4.35.0 comparisons on Darwin/arm64, with 1,156 boundary pairs and 20,000 each from PCG seeds (17,0), (103,0), and (2027,0). Seventeen independent paired controls passed. They cover signed zero, axis shortcuts and poles, NaN and infinity precedence, lower sum underflow to zero, both phase signs, and finite radicand and ratio calculations using explicit rounded operations. The arm64 control asserts that its finite inputs distinguish fused from separately rounded arithmetic. NaN payloads, exception flags, and local amd64 execution remain unverified. [Comparison](../../../../difftest/math/cmplx/atan-atanh/check.go) · [Reviewer control](../../../../difftest/math/cmplx/atan-atanh/review-atan/main.go)

The independent re-review used the current scoped comparison and control. Pinned Go 1.27.0 darwin/arm64 matched Lean on 61,156 shared profiles and 17 independent controls. Omitting the zero lower sum-of-squares branch failed the general-component proof. The verdict covers the pinned branch order and rounding, including the near-pole behavior recorded in FINDINGS.md.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `c5a862d99849cbd36f7244e3a9013bb29e7a2b1c1bdf5f556cd504f35d7ab91a`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
