# Independent review of `math/cmplx.Abs`

**Verdict: FAITHFUL**

The pinned wrapper delegates the real and imaginary words to scalar Hypot. The strengthened proofs tie both inputs to that call, establish symmetry, and give positive zero for all signed-zero pairs. The kernel rejects omitting the imaginary component. Scalar rounding behavior is inherited; NaNs are compared by classification. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/abs.go#L13) · [Lean model](../../../../lean/GoLean/Math/Cmplx/AbsPhase.lean)

The Go 1.27.0 darwin/arm64 comparison passed 61,024 pairs, including 1,024 boundaries and 20,000 each from PCG seed pairs `(17,0)`, `(103,0)`, and `(2027,0)`. The shared reviewer control directly calls Abs on nine signed-axis, diagonal, infinity and NaN witnesses and checks 18 rows across the fused and unfused Lean profiles. A real-only magnitude disagrees on the imaginary-axis and diagonal witnesses. [Comparison](../../../../difftest/math/cmplx/abs-phase/check.go) · [Reviewer control](../../../../difftest/math/cmplx/abs-phase/review/main.go)

```sh
make diff TARGET=math/cmplx PACKAGE=math/cmplx SYMBOL=Abs
```

The refreshed review reproduced all 61,024 exact comparisons and 9 native controls with 18 Lean rows. Replacing the imaginary Hypot argument with zero failed `abs_components` during kernel checking. The three registered theorems use only standard permitted axioms. The amd64 runtime remains unverified locally.

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The current replay checks the real/imaginary Hypot delegation and positive radius for all signed-zero pairs. Replacing the imaginary argument with zero again failed the component theorem. The review retains the pinned scalar rounding and NaN scope.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `ba06d523a7a3e5a95b3a5f627d0e24e76461ff4c37cd23ab00f61ca4e62113d3`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
