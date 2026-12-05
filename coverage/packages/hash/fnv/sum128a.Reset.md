# Independent review of `hash/fnv.sum128a.Reset`

**Verdict: FAITHFUL**

Evidence SHA-256: `60f686a87047a39079c1315ac142e508b360856b963e086303771eff98244f61`

The review checked the exact pinned Go 1.27.0 declaration on Darwin arm64. Reset on a non-nil receiver overwrites the accumulator with the offset basis regardless of its previous value.

The shared driver matched 300,042 comparisons across the six variants, with six boundary values and 50,001 seeded states per variant. PCG seeds were (17,18), (103,104), and (2027,2028). The independent overlay called each exact private receiver method on zero, asymmetric nonzero, and initial states. All 18 exact state checks and all six typed-nil panic checks passed. Lean rejected checked mutations that clear a 32-bit accumulator, preserve a 64-bit accumulator, or swap the 128-bit offset limbs. The Lean theorem quantifies over the old accumulator and covers non-nil receivers. Typed-nil panic and aliasing are outside its scope.

[Lean model and theorem](../../../../lean/GoLean/Hash/Fnv/Reset.lean) · [Differential driver](../../../../difftest/hash/fnv/reset/check.go) · [Reviewer control](../../../../difftest/hash/fnv/reset/review/main.go)

```sh
make diff TARGET=hash/fnv PACKAGE=hash/fnv SYMBOL=sum128a.Reset
```

Independent revalidation confirmed the model, claim and replay evidence for this declaration after the FNV Sum theorem and reviewer control additions.

Independent revalidation confirmed the model, claim and replay evidence after the FNV binary-state and wide-write proof and control additions.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
