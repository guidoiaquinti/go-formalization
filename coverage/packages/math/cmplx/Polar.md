# Independent review of `math/cmplx.Polar`

**Verdict: FAITHFUL**

The pinned wrapper returns `Abs(x), Phase(x)`. The Lean wrapper calls the same two modeled functions in that order. The `polar_components` theorem checks both scalar calls and the order of the scalar arguments for every input word pair. The `polar_zeros` theorem additionally requires a positive-zero radius for every signed-zero pair. The scalar models' recorded rounding limits apply, and the comparison classifies NaNs without comparing payloads.

The scoped Go-to-Lean comparison passed 1,024 boundary pairs and 20,000 pairs each from PCG seeds `(17,0)`, `(103,0)`, and `(2027,0)`. The independent control checks eight signed-axis, infinity and NaN cases on native Go and both fused and unfused Lean profiles. Reversing the returned components would disagree on seven of the eight cases, including `Polar(-2-0i)`, whose expected radius is 2 and phase is −π. The same mutation fails `polar_components` in Lean.

```sh
make diff TARGET=math/cmplx PACKAGE=math/cmplx SYMBOL=Polar
```

[Model](../../../../lean/GoLean/Math/Cmplx/AbsPhase.lean) · [Comparison](../../../../difftest/math/cmplx/abs-phase/check.go) · [Independent control](../../../../difftest/math/cmplx/abs-phase/review/main.go)

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The current comparison checks the two ordered results on the same input word pair. The shared control uses nine native witnesses and eighteen Lean rows. Exchanging the radius and angle failed the component theorem.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `738ba1572e23d2a6941db8bf8a8e05521f3c9a9aa32ed703775f31f9b57668e3`

The shared control now also invokes Abs and Phase directly and adds the `1+1i` diagonal witness. The exact Polar replay passed the same 61,024 comparison pairs and all nine native and 18 Lean control rows. Swapping the outputs fails the kernel and disagrees on eight control witnesses.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
