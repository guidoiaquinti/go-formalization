# Independent review of `bytes.Buffer.Peek`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferPeek.lean) · [Comparison](../../../difftest/bytes/buffer-peek/check.go)

Evidence SHA-256: `569c5f5899a22bb3041c6d8347b04903324d7c52c166314e443d5cd5df374b2f`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c969af7302071809c98a2e4abd46566a2d4c174041158bdb25ea0dfe9328b480`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f9a38c7f8a166dbaa92a2debe80314ceb1c6b1cb63642f077046f0753a55f458`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `63501a7baf078e1fa84f96267dad2522ea40ac36682d48e4f47019f1b8ed10c2`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5783e6ea3da0fbbf7004e5042c262256e8a676efceb5ed1b06ae9d2bf9dd2189`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e5005aaaf12c238b8381b67b812470b4b74ef80d3c0b22dc324e33f482d6e77d`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5fe5c3a0e5b844853cb41d61563d1211ef1071cc586783f2891d09e720d738ad`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `740b93a6b858e3ad100991d674bdcd04cbbe9e37017fd5249a9148f3bca547bb`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `86b167647fd961b023cd56e19e5fc70310038085e9a30661a43c770311ddb5c7`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `058daac2df80c88fee3b0701e03cf456707da3d9be302e7de3348f09496646d4`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `8598deac1bdd6e0e062f7763b64b14a79d662a15041343e0885f87cc4c9cedbf`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `176bbd09a9e5969596ca4cc48f45f795d21160d1eecfa5791285cbfeb7f6cc1c`.

I independently replayed 19,643 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 in an isolated worktree. The registered control passed with the mutation results described in this review. The scoped Lean model, Go comparison and control match the integrated files. Previous digest `905ea9d7283a8e6f56d037abc3d4947271f5d5eb777db863356a0136c322e45e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c117d8206866a6a61fa19217c67c60517ecd069c42c1c41103d0d9e0c8703e29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df3b8682d373c6fbfc0708a0de067da756403e8111132634493b5b2b0b689c97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `654924ab213c0a2fb7e736527fe9d09769b2ffe35d0a0236ee607bd9f410f1f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfe5c12ff3503fc6cc92188cf43450bc84e6285398137d72826e08de75077de7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `230e64f14de1efd90d99ef7067c0342eb2ec65823902d0b2fc8a9ab672067a61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04a2f6e4f5b07e6e2f89880bda659c867a5874f6966131a4bbcadc661dfb8f9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80b283bb4585e0321bc1230d8c826a01c6e43234e6f411638c1c1555cbc106f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `158eba55de38dda4025c62a6d11261ef73945a34e40a2176931eea31f67abe2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9ca58106c057c968344e8d3ea7e5de8ee1d19dd6cc0b4aaf2974278079990aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bdbd47efb8ae4bf4f2714e78b534d084e678c29295a696e78f0889f4204c5d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40a805b5c15f686ee1cd7ef6972ff00b127b28ae19fa5d7c935b863c64627603`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c1d9ab9383644c55e9a14437a99baf6d176ea37f7bfb888c6964e9ea57e8717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `819383fc50cb05357da008894bf17f69df3b412d41f76c4cb05efadf37c49c1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e09af6327ccfa969ee1b1953e8f9a6943d5fa8504c069ceeffb0874b73ee8a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef6b4e3ca688a7b5f23ed0293e9eadbef6d133f25f48141a24e940bc408ce063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1451dae2df0060583f7a96ae4f4dcd1f72ce0871661e172c7096cfa275eabbe0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac1bb5afeabea0f44ab40d239ccd8f5c65de2e2af09f8966f1f4b8114755c7e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c9203ac89ed8b586c4386e2b6316a310aca14edefa84746a5d27ca9b29e2b86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83e02098b5b0e2e25f4b81e1b207936c89ee9451022e3591ff0dc37af267ab29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b02ebc612fdee755d10052b17f5d2e5a19d269da2184c80f8721cd134ed737a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `456a26e0b7d7908329ba570bb790456f33ab673ec461fc55ed5f0028110ed30b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44848ef27b3b617f277b1390b600be9ab2eb74c178758b81a27b31c053dd6319`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87a8e2ad4ec0fa4b11c42a5746986c7accd7bf91f87fd174086d4d97e79fb174`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5280aae7a942cf32a22ea1d5c968d1ab125d004c2bad9dd6b02ea24e16d3057d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8f6005e60085d34c7694a854f86daa7f7be640bd60cf694e560f861ee488352`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f05cda795c2ef294dc1a9b9971daf410d61a9fdf941f8366b44bd5a95e56b1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b6e13eb8b86b9f5505e61936aee6dbc3d4cb7f48bcd9a1079af23441eb06791`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8de728c71be1cc27426a2f580f23dcd6fa28c91508f87098af465957665c64c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5816ff425c49935983c2bd839540e54e7ed6750b600e8a45128d26c15e116b31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea5ed952cb320c99b94b22700473767fb9aa447af77f2540071ae5ebb4767156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47406b8cfb7168ff86af79eae067ced3596ec770617e089549acf5f374d9dfd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dc8869a551b3add84f178015a053fc89c736ebab1b9ebe424938146e6fa6859`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fa268657c9d0778424bf41395b858dad63bcdddd37070de3e744a844bb60684`.

Go 1.27.0 returns a two-index view from the unread offset, so capacity extends through the original end of backing storage. Counts greater than unread length yield the full unread view with the exact io.EOF sentinel. Equal counts succeed, and negative counts panic before changing any state. Nil backing, nil receiver, spare bytes, cursor and previous read flag are preserved as applicable. All 19,643 boundaries and 60,000 samples at seeds 17, 2718 and 65537 matched. [Model](../../../lean/GoLean/Bytes/BufferPeek.lean) · [Comparison](../../../difftest/bytes/buffer-peek/check.go)

Nine independent fixed fixtures passed, including signed count extremes, nil backing, exact length and a zero-length view with positive remaining capacity. The public control mutated a retained spare byte through the short view, successfully unread the preceding byte, and checked that the overlong call returned the original backing and io.EOF. The fixtures distinguish an inclusive EOF condition, clipping returned capacity and treating negative counts as zero. [Reviewer control](../../../difftest/bytes/buffer-peek/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
