# Independent review of `sort.pdqsort`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Pdqsort.lean) · [Comparison](../../../difftest/sort/pdqsort/check.go)

Evidence SHA-256: `763491642d96219c7aec703f13fff3e5a2ca8b5b8d1f9d4ff355f0f71dc681ab`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `061cdb0c4fac0fc653c549156b2a9909cb95ecbf87918998302b23e537bc4d39`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f2189d5ddf12da0acc61b6138455d297f30dce584921173fb6a0fae328c69c92`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `56002a68443a881e58c1008267a412eadfebc409ba015c6e29fe882efa4bceeb`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6324aff12893253de16852dbdff8b40c0a802d00c3bd69c71475b27f3a4c38df`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `20c792edb215d4ef7e58a218ad2992aa45bcd3994442f0fa838715e5b8757015`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `59f3eb3b33a2230cfd16c2e6560d425eff6e065be9a807aac119cf899e170ea6`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `e5c7110124ff981c1141da5c0cb74ef7b9d9d879cebeaa9bdac3fcb0ab0ac3f8`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ad0823e65bc601a7177cab905a3e3b970f4acdcc1deb9da0fc6cfc94a1d3bcc7`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `34b62a911f1031aa6c12b18a480d25f8023c65a611302c53b3326b540eed349f`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `d11c262cff855a038cfae6803021617b879a190b8a9d093d5a025cfeb369ca73`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `cd5c9f32f1a9ed5b20861f17e18f58b45f36643f2600f2cf4592654c8903dbf6`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `17cf5486c0cf2f6df4bc184ba0282309793e52d7cb69e7929c0e5e16299fbc7e`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `7d4d2ebc6036ce371812953cf9fa48a570e5bbc0932e5611d77c1b294d440489`.

The source chooses insertion or heap fallback before pattern breaks and pivot selection. The model follows the pivot reversal, early sortedness check, predecessor split and smaller-side recursion. Kernel results cover the insertion and fallback transitions, while the full callback trace is checked differentially.

Pinned Go 1.27.0 and Lean matched on 2,645 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. Ten reviewer fixtures passed, with six fallback or threshold mutation witnesses.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4f475db3798b3c8d9e5dfe4d25f25e76a53fcfcae5424517f836484481c2057`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ca0a203e213aabb99b4457b9df5c28314f4a894cebed90dda4566941eb46aa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0898d2942fa217b5760445df967256bf750246d68f50872bc35d382bfca2fd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffca4b93b95c84e782c5e537340a439ceca25fda15c37a2987f6d941e2705837`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `162a56aac71820af1f9a9cd7cb3b6e73de0f6b231d157376468658ae9218ab8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `024800ced803087e5379de102ed3372797cdf4a4025600bff29cbe7b88a0f31a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9aa6726eddabd9c6d6824c2af7f0fbbed8ae29444e67fc3e525ad2e782fbd7db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6df63ee06f7b71de0768c89ba7a93106138cdea7cd6f12134bc5687f5d234d44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5be911fe5f8f6da1c1a3b831d22332c12b1d8c39b1ba5f9762f151e4f01e73c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba3f0c6df935d130d536cf53fd1c9d682be5b7e1ce3490862995dab23bbafaa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c83599b4e7f530f86798de0cc728b30d2b57b60b03b09fdd96754732d423fc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62afdebaa5e15da7320c000220be3767d27d838cdaf7e5b98c40164341c0a954`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb4c884aff538fda58407a3abf1102fce36824f93d141db5762b801506d15ef3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad4385ab77654073751aba2accad7f319814e6af6102a25ccbdc18ea45c21df9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c45dd5b9f2c6c69b7af78bc13eecaf8b19e5fa3416c5c173acb8f33380d088c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `136fa122d2c3377f37ce283bdba11fd8e93fb7130cbcec53a5f19e59b7c587d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13ec987961919ced3655704e648a02e0d27bc760a27b8121aeede53ece0ffb0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79a2d6c8f659f7aeb8925281cf564550c613bf4c354bd2d7ab0a70508eaca92f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cebb3572cbbe63151fbbb793160a12538e642be7992366dfd273f3a76cb86907`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1f29c896087cc139a1343b08676c955e508375a749b6dfb538f6b7ed53ffaa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `380855d19def49953cee3fd74fbe9261e216be696e5ef691347af3e042422e1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0422e661b031791ebe8fb6ab4989ce1f5f80346170f1976bfeeae7fae8becf01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3481b9c1fd98bee4a7f7a4961f56c506a7571a8a6ab8633a9b9f78d088f9f96d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be4931ef8ab14f970b6baa4d432604c0c37e76080a11c4b6eb967df64233e340`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2d751754d23571f69ebcdadde30cfb06474fb92913b74938e29f67c33bcbabf`.

I traced the pinned Go 1.27.0 control flow alongside the Lean model and native overlay. The small-range branch precedes the zero-budget heap fallback. The model applies pattern breaking and decrements the budget only after imbalance, handles the descending hint before the already-sorted attempt, and follows the duplicate partition and recursive-side choices. Each step entering a child or continuing the loop excludes at least one element in the tested ordered domain, which justifies the model's range-length bound.

I ran `go run ./difftest/sort/pdqsort/review` on darwin/arm64. Ten fresh fixtures matched the exact native callback trace and Lean state. The independent predicates distinguish the two-element insertion trace, the zero-budget heap trace and positive-budget median trace at length thirteen, and the descending ninther and reversal trace at length fifty. Six variant-specific threshold or fallback witnesses rejected the wrong path. The author replay also passed 2,645 boundaries and 60,000 seeded cases at 17, 2718 and 65537 for this declaration. [Reviewer control](../../../difftest/sort/pdqsort/review/main.go)

Scope covers valid half-open ranges and indexed signed integer callbacks, a nonnegative initial budget, and an interior predecessor no greater than the selected elements. A universal sorting theorem, concurrent access and arbitrary callback effects are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
