# Independent review of `hash/fnv.New32a`

**Verdict: FAITHFUL**

Evidence SHA-256: `797225408566cf4a66e65b01317de7e565a64b7d6cd002697651ad55ebc36e96`

The review checked the exact pinned Go 1.27.0 declaration on Darwin arm64. Constructs a fresh FNV-1a accumulator at the 32-bit offset basis, 2166136261.

The shared driver matched 61,052 state profiles per variant, including 1,052 deterministic profiles and PCG seeds (17,0), (103,0), and (2027,0). The independent control checked all six concrete pointer types, exact big-endian offset bytes, and isolation across three constructor calls. It checks the digest after writing byte 0x73 against a recurrence-based golden value for each variant. Substituting FNV-1 for FNV-1a or vice versa would change that digest at every width. Allocation and subsequent updates are outside the Lean theorem.

[Lean model and theorem](../../../../lean/GoLean/Hash/Fnv/State32.lean) · [Differential driver](../../../../difftest/hash/fnv/state32/check.go) · [Reviewer control](../../../../difftest/hash/fnv/wide-constructors/review/main.go)

```sh
make diff TARGET=hash/fnv PACKAGE=hash/fnv SYMBOL=New32a
```

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
