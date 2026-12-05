# Independent review of `math/cmplx.Log`

**Verdict: FAITHFUL**

The implementation uses scalar Log of the rounded magnitude for the real component and the original phase for the imaginary component. The component theorem fixes this for every modeled input. The zero theorem fixes the real result at negative infinity for every signed-zero input pair. The claim delegates scalar arithmetic to the existing Hypot, Atan2, Log and rounded binary64 product models as applicable. NaN payloads and floating exception flags are outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/log.go#L57) · [Lean model](../../../../lean/GoLean/Math/Cmplx/Logarithms.lean)

On Darwin/arm64 the shared exact differential passed 61,296 profiles under Go 1.27.0 and Lean 4.35.0, comprising 1,296 boundary inputs and 20,000 pairs each with PCG seeds (17,0), (103,0), and (2027,0). Sixteen independent Go and Lean cases check signed zeros, both sides of the negative real axis, infinity and NaN combinations, radii below and above one, and inputs with known integer magnitudes and both components nonzero. The decimal expectation uses the fixed multiplier word. [Comparison](../../../../difftest/math/cmplx/logarithms/check.go) · [Reviewer control](../../../../difftest/math/cmplx/logarithms/review/main.go)

Replacing the nonzero-radius scalar logarithm with the identity while preserving the zero branch was rejected by the component theorem. [Lean model](../../../../lean/GoLean/Math/Cmplx/Logarithms.lean)

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The current exact replay passed 61,296 inputs and 16 controls. Removing the scalar logarithm stage failed the component and zero proofs. The native controls check both sides of the negative real axis, signed zeros and radii on either side of one.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `59a412b3daa5853479d57bbe47a3242e64225d2c01372594af00b49617be6999`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
