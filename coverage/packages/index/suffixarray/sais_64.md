# Independent review of `index/suffixarray.sais_64`

**Verdict: FAITHFUL**

Evidence SHA-256: `4ffb8287a4460943a6f9cfb39919f812654839a17516f740642787b4ef75ef0c`

## Independent proof revalidation

The registered theorem proves the final offsets are a permutation in lexicographic suffix order and checks the scratch marker for both trivial and nontrivial inputs. The independent reviewer confirmed that reversing the output in the shared model now fails the kernel proof. For text `[97, 98]`, the reversed result `[1, 0]` violates the order predicate. The 69,855 native comparison profiles used seeds `17`, `2718`, and `65537`; the 24 reviewer cases rejected 30 incorrect observations. The model abstracts the induced sorting steps and scratch internals, and native integer alphabet inputs use order-preserving offsets.

## Prior review history

Previous verdict was HOLLOW.

## Current review

The theorem proves the scratch marker after a nontrivial call. Changing the returned order can leave that marker intact. The registry claims lexicographically sorted final suffix offsets for the full input domain. Replacing the returned order with its reverse in `finish` preserved all four registered SA-IS theorems under Lean 4.35.0. On text `[97, 98]`, the original model produced offsets `[0, 1]` and the modified model produced `[1, 0]` for all four declarations. The missing kernel property is that the returned offsets form a permutation in lexicographic suffix order.

The registered comparison covers final order, including 9,855 fixed and 60,000 seeded cases with seeds `17`, `2718`, and `65537`. The current verdict concerns proof coverage. The earlier review below records the scoped comparison and its controls.

Reviewed author commit `603afa3` against pinned Go 1.27.0. The scoped theorem checks the invalidation marker after nontrivial sorting. The source returns before touching scratch for empty or singleton input, and explicitly writes -1 after induced sorting. The native overlay checks preservation of the input, spare backing and unused scratch in the trivial cases. The Lean model captures final order and the scratch marker using lexical order of suffixes. Induced sorting stages and other scratch values stay outside the model.

Pinned Go and compiled Lean agreed with the direct comparator on 9,855 fixed and 60,000 generated cases on darwin/arm64 at seeds 17, 2718 and 65537. Twenty-four independent literal fixtures reject thirty incorrect observations across three scratch geometries. The fixtures distinguish repeated suffixes, prefix ties, high byte ordering, integer symbols above the byte range, and nontrivial marker invalidation. Tested texts have at most 64 entries with sufficient scratch and zeroed output. Integer tests use order-preserving byte offsets. The scoped kernel audit passed.

Run the [reviewer control](../../../../difftest/index/suffixarray/sais/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/sais/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Sais.lean) · [Comparison](../../../../difftest/index/suffixarray/sais/check.go)

Previous evidence digest `405a79218de350f064aef80edd3577ba802a5caaa4478e5ecc90ddf86c45f063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c2ef6778ac087d06ac1957b76246227dc605230d323e6750e44ef21a6127f85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2399d497ec23644e92a3484a3e95d652f05f7361befdf0bba6fc6b7158b45bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb4683bbbff55efc3d699f1774d7b0ea9052690400fa7fd1a2b27abaa134cf64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e3dbbee3b67ed63ca0a1d155135f9648b2146cc260eb197bc3a619d8fd2a1c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45fa59096f38435ecd7a5e6d3d5cbc619032580524844c0877cc522cbf3901ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efd33eb3644886134fffc175cf25a466a4cf9a48c47c66f504d550cf09424076`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a089306b9f60db48d318b437ad51bba2217e4075974fdaf749c8c0af3847431`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dc6e79c312cc21cfe35ce50d19e9557035a3089467e70d0ace1bb8ed8a69cee`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model returns unsigned-byte or nonnegative-symbol lexicographic suffix order as appropriate for int64 symbols and records the native scratch head behavior for trivial and nontrivial inputs. All three scratch configurations passed the fixed short-text, repeated-prefix and ordering controls. The model abstracts the intermediate stages and the remainder of nontrivial scratch. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,855 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `f1a73ac9fbef444a512cd1be21477988a70e8dd04293861fc712703e8b7eef48`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
