# Independent review of `math/cmplx.Tanh`

**Verdict: FAITHFUL**

The quotient theorem uses the rounded unrefined sum and handles its zero case. Other theorems characterize the zero-NaN shortcut, unavailable denominator, and both infinity shortcuts. For finite imaginary input and infinite real input the sign of the imaginary zero is fixed by the modeled sine. I compared the branch order with the pinned Go implementation. The proofs characterize the wrapper with the modeled scalar functions and bounded Taylor routine. They do not establish termination of the Taylor routine itself or IEEE exception flags. [Model](../../../../lean/GoLean/Math/Cmplx/Tan.lean)

On pinned Go 1.27.0, darwin/arm64, the exact comparison passed all 61,296 profiles, with fixed boundaries and PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The shared reviewer control passed 11 cases. Its alternatives distinguish positive instead of negative zero for finite circular arguments in Tan and Tanh, two infinities instead of two NaNs on an unavailable denominator, and incorrect Taylor or zero-denominator handling. [Comparison](../../../../difftest/math/cmplx/tan-tanh/check.go) · [Reviewer control](../../../../difftest/math/cmplx/tangent-review/main.go)

Run `make diff TARGET=math/cmplx PACKAGE=math/cmplx SYMBOL=Tanh`.

Evidence SHA-256: `7d13b5c6ef53f74aa78a8989ff3b5891c668d2ffc7ec96d9418f7e68ce0e6c1e`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
