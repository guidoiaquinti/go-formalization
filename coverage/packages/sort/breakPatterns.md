# Independent review of `sort.breakPatterns`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/BreakPatterns.lean) · [Comparison](../../../difftest/sort/break-patterns/check.go)

Evidence SHA-256: `0fc4638a32f355e536b8b947446b67d11974027bc7747e74e4b25a78d63eda14`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a23b9be877cb4ed2b377df42d16ed77a41568a8749c78a7632940596c03facba`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `37724365a10b1f4dc16e6ede7d02f57a01379a76759a2f0345158eda33a472f1`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `63cb0e3de70bcec387433adc2795b58110942c42994e58c34acd590af6551f14`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `eeec065025c324471f5228563f1e3061aa872f9e0732f69b7c2931841bdcc07b`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a5865017444e176a29633bfd308f8a83e7f947b8f1a9c4dc56d8f9ac26607a39`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c39d0de9d6138bae72db42d0740dcdf08218ee24fbb1b8c2c3bd5d35a5856909`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `cedaa6ef85287e2fa74caf039cedcb683a0ffa51a55f843c94d1a77953278c53`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `db29d9b163491826fc70b222926e85dfccad228680bd584e985698980c639a3c`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `e68f170fb1ebe5d264981bfb4dbfd8cbd9221e0a94b8d66a941b83496097553d`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `e8566cc66d38bf8c692e0ad8ed2428d0cac6cdc0127e33f43fed563a2c1bd73c`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `f7ec958f2a08f7c34befab26f0a62fd4082adfeb75eb6657cc7084e3861a9417`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `0d0d1fbb910d4953337d2ecd67393df57103a99716e4b0af1e4d3ed099217cc2`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `5869fc4004ae138b4f68346981ecaab3f9f6fdd74bac6ec3771d2ee7f659d14c`.

The length gate is eight. Otherwise the pinned state is seeded with the range width and generates three masked and corrected destinations for swaps at the center indices. Lean uses the same seed and trace order.

Pinned Go 1.27.0 and Lean matched on 1,260 fixed inputs and 60,000 sampled inputs across seeds 17, 2718, 65537 on darwin/arm64. Thirteen reviewer cases passed and six mutation witnesses were rejected.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `021f4863931a47c8724c654a3979dd3ffb67157488c403a3c39dc5a0a67ea737`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b40ca79251a1d18d97be940a7857a3a603d292812e8d00f9e46014016d2d2ed3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b7e98b6eb35982167c9fed320e52ffa92170a627f1b394ba500c544becf6eff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7fe211246e3756d15ba93ad9904e4ce57d9c37f28e8e8a8240bb5c1f294933b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a24c44a709efd452ae8453d5ab1257e828c6267890ad22bcf6f027a0e0c8956`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09b0d58133d2b99f07320375a5ecdcb49ea5c3979273dc5d5e681abdd3c8f52e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ecd82c688c4a22765cf67e15e2e3b69192a1f3b734f663b75d406fdacc88846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d601da2d8ec0d541cc61117222822581a43fbc411dc17bb9ee154866aa4c62a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd306ba15064b1c7fc04af36d176887700b0a365f2ca26565c85faf7189ca77f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf4036a51615dc496f758743c289cda6c4b0cc5d21b945fa7583f313375d6fcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c0e8b9860c7144be9ccdaaf6bd6d453c2cfc47d5f0c1f81ebb6cd6717f9c434`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2a9d2d6aff13427741afe2425069acef72c55f4ae1e9273d8dc33e0e7369c6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e371d1f24d09fb04904c2311f8fa635f5e3312b1d23ee1f306871fe2cda2d18d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e35e7b8876e74f83707b890ec0d33eb21100322ea514b8de125de85fdfbfb8dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2de54b9161bbe2eb98e14c3c1bbcf56082e9cb7e455dc0177baa6cf8dc9c2f4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1eca6d6d894d6327a3c1543c949462f8359b66f5ba1da9d633d34c58a757dd65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3cbae8b173dd320871bf2b37ee57f41f5493d3a59ef8f452759e1e640f5263b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `793f25eddb89f45748ef3353077abaeb3b56ecc5922d5a6e0b9c77448bc50442`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbbc12e1a7b7cb790aba84b7f66322f64aa447a1e04e169ecc1473c9b88a8aab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b92c54bfd636f3a60a61e7766c4f5a06b90e792e4fb786585e025ec94cbabeae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `840283d5f6503237bd3ddd92fbbaff0b7f1a2c2e1e1aed7a65fca97c1b30e46c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dca4bb201c8ac4285e8967b08163ae419c1e29ba0efe4c29d8c902c71389aa52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84220bbc31870209ca6bf6b49306661879abc01a06ace14a90f9ec6835a21234`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7bbae6bf203bc8fff2328a3848cf1db84178fcb4ff4457cbfcecb35b6397510`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a858494f2a3f45f73c19706ce34c2344727aee62fcc5fa275c92cdd28a248349`.

I inspected the pinned Go 1.27.0 implementation and checked the Lean model against its arithmetic and callback trace. Spans below eight have no callbacks. Larger spans seed xorshift with the span and issue three ordered swaps. Starting at 19 with span nine, taking random modulo length selects the wrong second and third destinations.

I ran `go run ./difftest/sort/break-patterns/review` on darwin/arm64. Thirteen independent cases matched compiled Lean and the exact pinned Go declarations. Six mutation witnesses failed as expected. The author comparison matched 1,260 boundaries and 60,000 samples at seeds 17, 2718 and 65537 for this symbol. [Reviewer control](../../../difftest/sort/break-patterns/review/main.go)

The modeled ranges are ordered and nonnegative. Callback panics and a nil RNG receiver are outside scope. Native 32-bit execution remains unverified.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
