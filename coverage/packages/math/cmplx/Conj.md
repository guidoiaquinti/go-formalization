# Independent review of `math/cmplx.Conj`

**Verdict: FAITHFUL**

The pinned function preserves the real component and negates the imaginary component. The initial theorems constrained the real word and required that two calls restore the input, leaving the exact imaginary bit change open. Replacing the sign-bit XOR with XOR by 1 preserved both registered proofs. On binary64 input words `(0,0)` the mutant produced imaginary word 1 instead of `0x8000000000000000`. The no-op mutation was also accepted by Lean. The repaired theorem characterizes every imaginary bit, complementing bit 63 and preserving each lower bit, including NaN payload bits. Both mutations now fail the kernel check. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/cmplx/conj.go#L7-L8) · [Lean model](../../../../lean/GoLean/Math/Cmplx/SignAndNaN.lean)

The Go 1.27.0 darwin/arm64 comparison passed 60,400 pairs, including 400 boundaries and 20,000 per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent shared control passed ten exact Go and Lean witnesses, covering signed zero, subnormals, infinities, and signed NaN words with distinct payloads. Omitting conjugation disagreed on all ten inputs. [Comparison](../../../../difftest/math/cmplx/sign-and-nan/check.go) · [Reviewer control](../../../../difftest/math/cmplx/sign-and-nan/review/main.go)

```sh
make diff TARGET=math/cmplx PACKAGE=math/cmplx SYMBOL=Conj
```

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The fresh replay preserves all observed real and imaginary payload bits apart from the imaginary sign. Omitting the imaginary sign XOR again failed the per-bit proof. The independent control checks ten exact encodings.

An independent reviewer confirmed the registered theorems characterize the scoped result and replayed all 14 comparisons and 20 controls on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `59621cad7b642749ffcf655d224e8097c4be23e1069dda5a34afc3e585ca12e2`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=math/cmplx`. The verdict applies to the recorded scope.
