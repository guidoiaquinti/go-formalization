# Independent review of `index/suffixarray.induceSubS_32`

**Verdict: FAITHFUL**

Reviewed author commit `fbac8a9` against pinned Go 1.27.0. The source clears consumed entries on the right-to-left walk. Negative markers compact LMS positions into the tail in insertion order appropriate to this traversal. A literal plateau exercises the strict comparison when inducing a predecessor. Both passes retain changed cursors at bucket switches without writing back the final cached cursor. The corresponding alternating-input theorem passed the scoped kernel audit.

Pinned Go and compiled Lean matched 2,697 fixed and 60,000 generated cases, using seeds 17, 2718 and 65537 on darwin/arm64. Nine independent literal fixtures reject eight incorrect state observations. They cover alternating and repeated symbols, marker clearing, multiple bucket switches, compaction order and all three frequency cache modes. The scope covers valid texts of length 5 to 44 with at least two LMS starts and prepared work arrays. Malformed states and final suffix induction remain outside scope.

Run the [reviewer control](../../../../difftest/index/suffixarray/induce-sub/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/induce-sub/review`.
## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/InduceSub.lean) · [Comparison](../../../../difftest/index/suffixarray/induce-sub/check.go)

Evidence SHA-256: `93e4bc7c9c843dad5bc30c12e23530ad4857817c450a16b94c0a326de76bcfdc`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8ecb54535dec328f6100742859165d513c2fb48e8059c7c5b944f32aba8eb40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a50da542067f4f8ca1d422100ab76da689adc0a8a926c045fe23c327ee3e241`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a08e74234da3e4268402ef68401a82c707d8f2e50c44e6b6d7e86db8cb207870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48f15e06bff4f403c33dc9dd348a094130948ce3bfe0da7221e1f23423802791`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4c8335c76c6f3a600890ff5a7ce2d152e3c17cdcbbbaaf1ce8d17eecfead827`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The substring right pass processes the work queue backward for int32 symbols, clears consumed entries and compacts decoded LMS starts into the tail. The alternating text [2,1,2,1,2] produces [0,0,0,3,1]. The literal control also checks visible bucket and frequency state and spare cells. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,697 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `0c8a412419a6af6a22f7bfbfcd8e5130b1f2b00cce5679e4eeb5c6f256aaab8a`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
