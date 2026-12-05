# Independent review of `math/cmplx.reducePi`

**Verdict: FAITHFUL**

The proof covers both reduction branches. Below 2^30 the rounded quotient plus one-half is truncated before subtracting the three split Pi terms in order. At or above the cutoff, the proof identifies the retained product words by integer quotient and remainder, then specifies normalization, centering above one-half, and multiplication by Pi. The existing zero equations preserve both signed zeros. Omitting the third subtraction, dropping the product carry, or skipping centering each broke a general proof. [Model](../../../../lean/GoLean/Math/Cmplx/Tan.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with Lean on 60,027 reduction profiles, including 27 fixed inputs and 20,000 per PCG seed (17,0), (103,0), and (2027,0). All eight reduction controls passed. The claim covers nonnegative finite inputs and signed zero. It relies on the existing rounded scalar models and does not bound error against exact real arithmetic. [Comparison](../../../../difftest/math/cmplx/tangent-helpers/check.go) · [Reviewer control](../../../../difftest/math/cmplx/tangent-helpers/review/main.go)

Evidence SHA-256: `300ce395ca3c2e5ec85cac96e5d055872c6042bcff417a48c00b739897283f95`

## Previous HOLLOW review

The pinned source uses a three-part Cody–Waite subtraction below 2³⁰ and switches to the three-word Payne–Hanek product at the threshold. The model preserves the cutoff, the high-word normalization, and the final centering. The local claim covers nonnegative finite values and signed zero. The four registered theorems check both signed zeros, an argument below half-pi, and the exact cutoff word in fused and unfused profiles. Forcing positive zero failed the negative-zero theorem. Routing 2³⁰ through the small-argument branch failed the cutoff theorem in both profiles.

The exact replay passed 60,027 reduction inputs as part of the shared 120,267-profile comparison on Go 1.27.0 darwin/arm64. The sample includes 20,000 words per PCG seed (17,0), (103,0), and (2027,0). Eight independent cases cover negative zero, the smallest subnormal, both sides of half-pi, the cutoff and its neighbors, and a large exponent. The nontrivial cases compare the doubled-angle trigonometric identities with an absolute tolerance. The differential checks the exact pinned output words for broader sampled arguments.

Run `make diff TARGET=math/cmplx PACKAGE=math/cmplx SYMBOL=reducePi` or `go run ./difftest/math/cmplx/tangent-helpers/review`.

Independent replay on Go 1.27.0, darwin/arm64 passed the comparison and reviewer control. The registered theorems cover four point values. They leave the full Cody–Waite and Payne–Hanek branch equations, including rounding and the centering step for arbitrary nonnegative finite words, unproved. The comparison and control exercise these behaviors numerically.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous fingerprint: `d5c0e53203b6f5449b107dee1c43a5e8352cf8293bc6b880ca420805ba2e9539`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
