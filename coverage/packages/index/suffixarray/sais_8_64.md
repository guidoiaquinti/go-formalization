# Independent review of `index/suffixarray.sais_8_64`

**Verdict: FAITHFUL**

Evidence SHA-256: `de1c8fc2a5165e2e5e2c736103ec6db6790df2b2036a177710485c085d28642f`

## Independent proof revalidation

The registered theorem proves the final offsets are a permutation in lexicographic suffix order and checks the scratch marker for both trivial and nontrivial inputs. The independent reviewer confirmed that reversing the output in the shared model now fails the kernel proof. For text `[97, 98]`, the reversed result `[1, 0]` violates the order predicate. The 69,855 native comparison profiles used seeds `17`, `2718`, and `65537`; the 24 reviewer cases rejected 30 incorrect observations. The model abstracts the induced sorting steps and scratch internals, and native integer alphabet inputs use order-preserving offsets.

## Prior review history

Previous verdict was HOLLOW.

## Current review

The theorem proves the singleton result for a single scratch marker. It makes no statement about nonsingleton order. The registry claims lexicographically sorted final suffix offsets for the full input domain. Replacing the returned order with its reverse in `finish` preserved all four registered SA-IS theorems under Lean 4.35.0. On text `[97, 98]`, the original model produced offsets `[0, 1]` and the modified model produced `[1, 0]` for all four declarations. The missing kernel property is that the returned offsets form a permutation in lexicographic suffix order.

The registered comparison covers final order, including 9,855 fixed and 60,000 seeded cases with seeds `17`, `2718`, and `65537`. The current verdict concerns proof coverage. The earlier review below records the scoped comparison and its controls.

Reviewed author commit `603afa3` against pinned Go 1.27.0. The scoped theorem checks the singleton suffix index. The source returns before touching scratch for empty or singleton input, and explicitly writes -1 after induced sorting. The native overlay checks preservation of the input, spare backing and unused scratch in the trivial cases. The Lean model captures final order and the scratch marker using lexical order of suffixes. Induced sorting stages and other scratch values stay outside the model.

Pinned Go and compiled Lean agreed with the direct comparator on 9,855 fixed and 60,000 generated cases on darwin/arm64 at seeds 17, 2718 and 65537. Twenty-four independent literal fixtures reject thirty incorrect observations across three scratch geometries. The fixtures distinguish repeated suffixes, prefix ties, high byte ordering, integer symbols above the byte range, and nontrivial marker invalidation. Tested texts have at most 64 entries with sufficient scratch and zeroed output. Integer tests use order-preserving byte offsets. The scoped kernel audit passed.

Run the [reviewer control](../../../../difftest/index/suffixarray/sais/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/sais/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Sais.lean) · [Comparison](../../../../difftest/index/suffixarray/sais/check.go)

Previous evidence digest `d038809f3be6f3a1945fcb66a63bd12b8bfc025b43843679c6e8905bd0fd9e61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eb554d9cbfb84e3230a53f63730864808e2dbbe2df14818318143a2bbf90deb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8fcf1efdfe302c1772a3697996385981702b80b21f11073e0c303f469843d97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e22df3ab61d3d6e4146a32a5821195de2a6d103e7f2fd0bae418d832da9a834`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19cdf6a753c9ae6efa49af0b4204bffd7eb522454bac31a4686f28b403b58199`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d559d535e7a0eb88a81711b2b372638457ca490d83b86acad5e239ef366bd075`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21a44f78fc5fb8e0cd41689132461f38615b340b833e47f6a9762bfa179e8f22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1afbcc338d3cb9e2fb4dc0e6d6db180e2c750637691d5abe175d809d656571d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `125bc3c5a43c4cc41c57b3e29b1def5bba6f684e92c8898c6e595441830dc8bb`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model returns unsigned-byte or nonnegative-symbol lexicographic suffix order as appropriate for byte symbols and records the native scratch head behavior for trivial and nontrivial inputs. All three scratch configurations passed the fixed short-text, repeated-prefix and ordering controls. The model abstracts the intermediate stages and the remainder of nontrivial scratch. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,855 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `1087b90f67e608dbdcd4b222e584f2346c05bdb5c2c23475c249b877ab3af64a`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
