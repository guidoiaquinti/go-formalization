# Independent review of `encoding/gob.arrayType.string`

**Verdict: FAITHFUL**

The repaired `arrayTypeString_revisit` theorem takes an arbitrary distinct prefix and proves that a repeat of any prefix ID yields the complete decimal-bracket prefix followed by the revisited descriptor's name. Together with the acyclic theorem, this covers every finite resolved array chain. The previous newest-ID-only mutation now fails the generalized proof.

The refreshed scoped replay passed all 782 original deterministic profiles and the registered reviewer control on Go 1.27.0 and Lean 4.35.0, Darwin/arm64. The control checks the nonadjacent repeat in a resolved descriptor graph and verifies the exact repeated name on two calls. Nonarray leaf text remains an input to the model. [Comparison](../../../difftest/encoding/gob/array-type-string/check.go) · [Reviewer control](../../../difftest/encoding/gob/array-type-string/review/main.go)

## Previous HOLLOW verdict

The pinned method creates a fresh seen map. The array formatter emits each unseen dimension and returns the name of the descriptor at the first repeated ID. The acyclic theorem handles chains of any length. The two repeat theorems both repeat the immediately preceding ID, so they leave a repeat of an earlier nonadjacent ID unconstrained. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L321-L329) · [Lean model](../../../lean/GoLean/Encoding/Gob/ArrayTypeString.lean)

On Darwin/arm64, the exact Go 1.27.0 and Lean 4.35.0 replay passed all 782 deterministic profiles. A scratch model that returns the descriptor name only when the repeated ID is the newest seen entry compiled every registered theorem and passed all 782 profiles. The independent control registers two ordinary array descriptors before setting their element links, then calls the formatter twice on the resolved cycle. Pinned Go and the original Lean model returned `[2][3]reviewGobArrayOuter`. The mutated model returned `[2][3]`. [Comparison](../../../difftest/encoding/gob/array-type-string/check.go) · [Reviewer control](../../../difftest/encoding/gob/array-type-string/review/main.go)

Evidence SHA-256: `936beb7e5e82f9f1598750222ba2c2ff7454331410c83f13d7d4337bc9ce7b2b`
