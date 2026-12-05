# Independent review of `hash/fnv.New64a`

**Verdict: FAITHFUL**

Evidence SHA-256: `e1e6adc7dbc42e5f2fba24d1669e401211695af86ceced25098ff8b300f92a1b`

The review checked the exact pinned Go 1.27.0 declaration on Darwin arm64. Initializes the accumulator to the FNV offset basis for the selected width.

The shared wide-constructor driver matched one deterministic initial-state case for each of the four wide constructors. The independent control checked all six concrete pointer types, exact big-endian offset bytes, and isolation across three constructor calls. It checks the digest after writing byte 0x73 against a recurrence-based golden value for each variant. Substituting FNV-1 for FNV-1a or vice versa would change that digest at every width. Allocation and subsequent updates are outside the Lean theorem.

[Lean model and theorem](../../../../lean/GoLean/Hash/Fnv/WideConstructors.lean) · [Differential driver](../../../../difftest/hash/fnv/wide-constructors/check.go) · [Reviewer control](../../../../difftest/hash/fnv/wide-constructors/review/main.go)

```sh
make diff TARGET=hash/fnv PACKAGE=hash/fnv SYMBOL=New64a
```

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
