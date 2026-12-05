# Independent review of `math/cmplx.Tan`

**Verdict: FAITHFUL**

The quotient theorem covers present denominator scalars outside the infinity and zero-NaN shortcuts, including the Taylor cutoff and zero denominator. The missing-scalar theorem gives two NaNs, and the infinity equations cover both nonfinite and finite circular arguments. The negative-zero real component at the finite-circular case is fixed by the sign of the sine of the doubled real argument. I compared the branch order with the pinned Go implementation. The proofs characterize the wrapper with the modeled scalar functions and bounded Taylor routine. They do not establish termination of the Taylor routine itself or IEEE exception flags. [Model](../../../../lean/GoLean/Math/Cmplx/Tan.lean)

On pinned Go 1.27.0, darwin/arm64, the exact comparison passed all 61,296 profiles, with fixed boundaries and PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The shared reviewer control passed 11 cases. Its alternatives distinguish positive instead of negative zero for finite circular arguments in Tan and Tanh, two infinities instead of two NaNs on an unavailable denominator, and incorrect Taylor or zero-denominator handling. [Comparison](../../../../difftest/math/cmplx/tan-tanh/check.go) · [Reviewer control](../../../../difftest/math/cmplx/tangent-review/main.go)

Run `make diff TARGET=math/cmplx PACKAGE=math/cmplx SYMBOL=Tan`.

Evidence SHA-256: `ec28843e25f4782b3a6a7d71dbe69ace93189719a6f262e938b114f3fca66f4e`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
