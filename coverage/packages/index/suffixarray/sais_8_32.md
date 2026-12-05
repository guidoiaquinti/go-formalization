# Independent review of `index/suffixarray.sais_8_32`

**Verdict: FAITHFUL**

Evidence SHA-256: `f40c44eb03de380066b71a746c091ec185114c59beb9820200b3be22db7809e4`

## Independent proof revalidation

The registered theorem proves the final offsets are a permutation in lexicographic suffix order and checks the scratch marker for both trivial and nontrivial inputs. The independent reviewer confirmed that reversing the output in the shared model now fails the kernel proof. For text `[97, 98]`, the reversed result `[1, 0]` violates the order predicate. The 69,855 native comparison profiles used seeds `17`, `2718`, and `65537`; the 24 reviewer cases rejected 30 incorrect observations. The model abstracts the induced sorting steps and scratch internals, and native integer alphabet inputs use order-preserving offsets.

## Prior review history

Previous verdict was HOLLOW.

## Current review

The theorem proves scratch preservation for empty text. It makes no statement about a nonempty result. The registry claims lexicographically sorted final suffix offsets for the full input domain. Replacing the returned order with its reverse in `finish` preserved all four registered SA-IS theorems under Lean 4.35.0. On text `[97, 98]`, the original model produced offsets `[0, 1]` and the modified model produced `[1, 0]` for all four declarations. The missing kernel property is that the returned offsets form a permutation in lexicographic suffix order.

The registered comparison covers final order, including 9,855 fixed and 60,000 seeded cases with seeds `17`, `2718`, and `65537`. The current verdict concerns proof coverage. The earlier review below records the scoped comparison and its controls.

Reviewed author commit `603afa3` against pinned Go 1.27.0. The scoped theorem checks preservation of the scratch head for empty text. The source returns before touching scratch for empty or singleton input, and explicitly writes -1 after induced sorting. The native overlay checks preservation of the input, spare backing and unused scratch in the trivial cases. The Lean model captures final order and the scratch marker using lexical order of suffixes. Induced sorting stages and other scratch values stay outside the model.

Pinned Go and compiled Lean agreed with the direct comparator on 9,855 fixed and 60,000 generated cases on darwin/arm64 at seeds 17, 2718 and 65537. Twenty-four independent literal fixtures reject thirty incorrect observations across three scratch geometries. The fixtures distinguish repeated suffixes, prefix ties, high byte ordering, integer symbols above the byte range, and nontrivial marker invalidation. Tested texts have at most 64 entries with sufficient scratch and zeroed output. Integer tests use order-preserving byte offsets. The scoped kernel audit passed.

Run the [reviewer control](../../../../difftest/index/suffixarray/sais/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/sais/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Sais.lean) · [Comparison](../../../../difftest/index/suffixarray/sais/check.go)

Previous evidence digest `8ccbb554a7e3eb69cca5408a5de17be899c2235e18f754596c07c680641fff42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `625cf6c7f23bc9fbf3896a84f41ce86d76f4c67d5594c18938430bc47df404b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a401d48858913d37a8941d8a948266e007b6817bc281871f8f6006b9fa51ea3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43aed333edd74e3753dced9125c61e5702877ce8c85afa4ec2ba63b4dbdb32b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10c8cddea3808b0d39eada526b83c781df593bba475baa661a1f79a658cf0255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58157226cf62418c11467094c2ab8190e49913ff812a056545267eb57b563745`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1ce0806dfcb36e48afa7e622dd941b7b8cc34a9de694c2126a0b00d72c204c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63d082661341effb7abb5de8a555f4843ab6cfd52eafb940bb6d80abd8b2223c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da1e714481492b907c424914ed0cb37934b965d4796c87a311b55c832f9d8b00`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model returns unsigned-byte or nonnegative-symbol lexicographic suffix order as appropriate for byte symbols and records the native scratch head behavior for trivial and nontrivial inputs. All three scratch configurations passed the fixed short-text, repeated-prefix and ordering controls. The model abstracts the intermediate stages and the remainder of nontrivial scratch. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,855 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `45fc35cc885ea9cb377d43864f5474297732fc313870af1c918826eb3ffb6200`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
