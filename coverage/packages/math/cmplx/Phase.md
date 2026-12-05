# Independent review of `math/cmplx.Phase`

**Verdict: FAITHFUL**

The pinned wrapper sends the imaginary word as y and the real word as x to scalar Atan2. The strengthened proofs fix that ordering, the signed real-axis angles, and NaN propagation. The kernel rejects exchanging the operands. Scalar rounding behavior is inherited; NaNs are compared by classification. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/phase.go#L11) · [Lean model](../../../../lean/GoLean/Math/Cmplx/AbsPhase.lean)

The Go 1.27.0 darwin/arm64 comparison passed 61,024 pairs, including 1,024 boundaries and 20,000 each from PCG seed pairs `(17,0)`, `(103,0)`, and `(2027,0)`. The shared reviewer control directly calls Phase on nine signed-axis, diagonal, infinity and NaN witnesses and checks 18 rows across the fused and unfused Lean profiles. Exchanging the axes disagrees on six witnesses. [Comparison](../../../../difftest/math/cmplx/abs-phase/check.go) · [Reviewer control](../../../../difftest/math/cmplx/abs-phase/review/main.go)

```sh
make diff TARGET=math/cmplx PACKAGE=math/cmplx SYMBOL=Phase
```

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The boundary sweep covers the four signed real-axis angles, and the controls independently check signed angular zero and both signs of pi. Reversing the arguments again failed the component theorem. The scalar Atan2 rounding behavior and the recorded underflow case remain in scope as pinned behavior.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `034b940e1d55a6a3fee3226babac8d5af4b8facb9d74a2c4d7d0b415e5a114d5`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
