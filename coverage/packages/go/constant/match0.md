# Independent review of `go/constant.match0`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Match.lean) · [Comparison](../../../../difftest/go/constant/match/check.go)

Evidence SHA-256: `b800ecca439b85d506b43f2baca95e08bb672a20f14b718789c894648506b304`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `30379ea137c6406d9f8766f2d11cc00c1381931b2b9b77dde8cc75018b599977`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `9ddc558a3d5a7c9d8d90cdd59f10d8cc81f6002c9633560e2d4c6e47f9d3f3ad`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `70a40bf721aba9aa134978ad69476171b2bcf20ac093bc5d9f4944dd7fb66798`.

With the stated lower-rank precondition the pinned helper selects one of the concrete numeric promotions and preserves the second input, or duplicates the first input. Lean captures both the promotion and second-input provenance. The direct match0 calls use only the strictly increasing-rank subset, including 60,000 lower-only samples.

The current replay passed 405 boundary rows and 120,000 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 8 fixed reviewer fixtures passed against Go and Lean. Duplicating the first input for every pair failed two controls.

Previous fingerprint `e5e616e1fbff9e06f67b5a3f97b69315252ebce759edd436fd12fcf90d68e991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2ed550529d9deab6a18986467b43df3da074a016b3edf72c4cc522b3d5e17d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b49c76cc904d8ba9f64c19a352b453a12961be3ab484001c1a1d03127bcd2622`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57c4baff409f5a7f315d79ddbb623dd9420f7394397e1e0bf13ce4bd21682d65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1afcd1d36ef688094222abe95249217cbd3b92c781f2276cc769d1ffeeeb41a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25a6f9eb8061a8ae42908dffca5c4299e2ef735c4020ea747ebc1e6d9cd31d6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a05cb67d1b11324055362b1ab77500a286bb36c1da4ac5550239418cd60a077`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `802a26a566f999c00b3b276a791d0c5c6d19af07ca56b0ca3937c514ff259756`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75729df22915e6f452c658c5763c6a931e42841095cadb5662ad4c03ec6b285e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `986a666e9bc59d540cb76f13c831b0d2da7471dc6fda7fd76a0b5eed777809e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d2a526bdcfaf2965ec1b5068d72981c24b73b73f3bff3052993a7d543fe66d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `941da0e8d10c4fb7be4937c68d9b5ffa5c75b85699ddfae0893e24825b3b93c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54e2ea518e85026c1f9718ef77757cf54f9399331d7364f7d7ca1cda559c4110`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02263472666a974354fc6d1401134740183e9fb76dc36cda227c9019c1eaa084`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e41b0ad97332175364ce2b230f99ded402244db389a164f87a5a6811fa8206c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26bbc0d5510eb1cce13719bb2cd5271ac49a4cd30a9c48b3049252bdd38365e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b39140029b4786b9744fa152e58019b133e2d0b9c773ac9226f990fd1e8da551`.

For a lower-ranked first operand, promotes it to the second carrier where defined, preserving the second operand, or returns both as the first operand. I checked the pinned carrier ranks, equal bool and string rank, the numeric dispatch table and the swap back to input orientation. Native compares identity of retained values and exact rational value after dyadic promotions. Complex lifts preserve the source real operand and add a zero imaginary part.

Pinned Go 1.27.0 and compiled Lean agree on 405 fixed rows and 120,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Eight independent literal fixtures exercise both equal-rank orders, nil and unknown duplication, minimum-int promotion, descending rational-to-float conversion, and identity of equal-valued heap operands. The reviewer checks reject a changed result for each declaration. Every direct match0 call meets its strict ascending-rank precondition. Inexact promotions and arbitrary unsupported carriers are outside the observed payload scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/match/review
```

Previous evidence digest: `19d146983795350aabc32375ff149f447811cf820d789e7115d42ba39bc35405`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
