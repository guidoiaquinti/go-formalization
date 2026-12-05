# Independent review of `math/cmplx.tanSeries`

**Verdict: FAITHFUL**

The paired-update proof compares the model loop with two applications of a single-term recurrence. Each update advances the degree by two, performs both ordered factorial multiplications, advances both powers, and adds a rounded term with the appropriate sign. Only the second term is used in the stopping test. The loop stops on a NaN ratio or an absolute rounded ratio at most 2^-53. Changing the comparison to greater than or equal to failed the general recurrence proof. [Model](../../../../lean/GoLean/Math/Cmplx/Tan.lean)

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 60,240 series profiles, including 240 fixed profiles and 20,000 per PCG seed (17,0), (103,0), and (2027,0). The four nonzero control cases passed. The direct comparison observes final output words, while the proof characterizes the bounded recurrence. Go convergence within 64 pairs and IEEE exception flags remain outside the claim. [Comparison](../../../../difftest/math/cmplx/tangent-helpers/check.go) · [Reviewer control](../../../../difftest/math/cmplx/tangent-helpers/review/main.go)

Evidence SHA-256: `9522a86e5d4dae14e3465333bef2291999ceb7856db131dca4ecd58169ccaf0d`

## Previous HOLLOW review

The pinned helper takes squared magnitudes of the reduced doubled real argument and doubled imaginary argument. It advances the factorial and both powers through two terms before testing the relative significance of the second term. The Lean model follows the ordered rounded operations and bounds the iteration at 64 pairs. The registered theorems check the zero result, sign independence, and an exact nonzero pure-imaginary profile across fused and unfused arithmetic. Forcing termination after the first pair made the nonzero theorem false in both profiles.

The exact replay passed 60,240 series inputs as part of the shared 120,267-profile comparison on Go 1.27.0 darwin/arm64. The sample includes 20,000 pairs per PCG seed (17,0), (103,0), and (2027,0). Four independent nonzero controls cover both axes, a mixed input, and a small imaginary component at the half-pi pole. They compare with stable squared trigonometric and hyperbolic functions and check exact symmetry after changing both signs.

The tested scope covers finite doubled arguments and bounded imaginary magnitudes. Nonfinite, over-limit, and fuel-exhausting profiles remain outside scope. Run `make diff TARGET=math/cmplx PACKAGE=math/cmplx SYMBOL=tanSeries` or `go run ./difftest/math/cmplx/tangent-helpers/review`.

Independent replay on Go 1.27.0, darwin/arm64 passed the comparison and reviewer control. The theorem list establishes sign independence and two concrete outputs. It leaves the general two-term update and the relative-significance stopping rule unproved, even on runs that finish within the stated fuel. The comparison and control exercise the loop numerically.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous fingerprint: `25dded1b339d6cb3a36c7ae366b3979c7f3d31b04d29b7cac483cfbc3fa9e81f`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
