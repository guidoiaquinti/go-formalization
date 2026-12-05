# Independent review of `sort.IntSlice.Sort`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/SortEntrypoints.lean) · [Comparison](../../../difftest/sort/sort-entrypoints/check.go)

Evidence SHA-256: `1f45d0f84b672f98890fbde12543fa6d9e9c7b0e1225284ac746c1d37a482f49`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b2c2445769e1d94a3736879b613b04f69e346521446d8bb6ae4b6db713065a9f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9897f2992383b2994beb784518d0e59d866bd8e74cd221412eaa2d0530f53d7b`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `348fb7901528aef071c03301d9f3595e950b9263e45e2d9086cbd599ff4f80c0`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6172bfd579ffbd9de0ea2912f86d0ed662d4948c1e23ce1071d9bb2ce580748d`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ac81a756d817d633ed90f7d30831fa0e958df0dfa403fdfeba309f674d1a3d9f`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `90573835d3a616d9bf661519f527a3bb65dc7efddca46d23d75da08bd2309c14`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `204a3b07198a4ae88bf4a721e88e7a5b17e77214fc5aa36e4982f1ede281259e`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `2903594fab6e4a36a3672af317283f0a9157381cfd8e2355fb4c612adba4fc30`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `81c301546b5bdb045a4dbe344f935a1be8db63532eb9d8f4b03b661804735b50`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `dc04f037da8cb23397f7f557bd26600adb51a441ac51c3915232440f65683d2b`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `a53ff42f75df4c7f258774ae3a40cc769c2e73f424437fc90851c6670dcbe2e9`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `48e88af8dcaa1d6a2b571ba93666285643584e52e4c5b7a9d11684d18732ddb6`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `424efde54e1bdc1fc8805d96cb399a0bf867c22bb5a8e6f79819b75711535d55`.

Go delegates to Sort through its own Len, Less and Swap. The Lean model uses the visible slice length and signed order. The native harness checks adjacent backing sentinels and nilness.

Pinned Go 1.27.0 and Lean matched on 12 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. The shared control matched ten independent observations and rejected three mutant outcomes.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `869856a5380b52e04f63bacde9021822831c767e411e528d77e0f3b5aa087fe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85719a403b187dcd8adf92a39b4d6c349bfcb7f8fdd1432894e74348a4e43815`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b81f7f014f56af7f863d52790ab2bd46b708db38a725b214db1d01078b24319`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25bd191b32e70ef72dfecc4f4edc7a97cfd562a007ed836fcbd62ecf1c310f47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8955f139687c6e7375208c86417bc883dae30f34f2fb909f242477a098c6c25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3728440a8af9e2beeaaa9f7f830ed6a58f5cae887c90fb03b41f03b9b3f9587c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53e5799972d9f6f181932e4fff8e5eb1c78f3a24ceca0659828bee1ff0b668ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f02335d52a732ad0adfeed4cd1092d55e84c40b4e6fd8bc56c65aff341958890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d4f932f9cbeb45f30e4c548ff8146313673e8d1f0a01a97391d965da043ce8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f620661992f757ee76e7abf905748ba37e84c7f46a434cf1717cf7c5cd85b7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de8d3338916bcccf879ac9cd6fd92f5e2cecc0d75add45c9a4e7c95b3bb81f82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3f4d8a6bb5fbaaeca5fc6d13038ac3daec4152e30a1ebf806de6a5204f48b39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c45c09bbfd537e385add3d2fe4f5c694776449d7e446a4e1c2770625e4cea48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9081bb4f01202e264032f553688e6af5aeac2924689866e8e60e63b0940ed810`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19a33874acf784be0c10a7e27321faf3b7edb57bf5b82c904201746f6c306458`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1efed41199232f9d01b4511be81b6a974e5f26b7cb1de2abf3e95abe1b16560f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d91815d712af7f015f13f4f4391c3ee1590e4a0e41ee44495958b3e6eba8c7b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1db5e94a8a6081cecc69caa9ace3b69e81e478ecc4e3aeafd6d9ef50e5c61882`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b663c0d25e0c361d1f2dcc3843fe9f301bfa746e8a0a9768e73b9fca50fa138`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e729678133bd37127e6f7cfaaccc971a9f8f044285c2afa44da60b853e314748`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5ae5be2633410b29d266de78b854c491db044a7f352abbae0bd5a283cddb8b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61fbd5e3784c42d9e766e396e0f61aece83e948df1ab2da9c07a68bb0c951ad7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `363d463425dac9408065a45f9d380838efab9971c0f6509cc48b2f05de22da64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0101004a323d788da8c4df487f7501982f674a3f4822f5f7e7e20092553b0900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2702f7fd4e3af39752e263e557ecdba720d63d87251e0045091929f351099a4`.

I checked the pinned Go 1.27.0 public entry point and corresponding Lean model. Delegates to Sort and changes elements within the view only. Nil and empty views succeed. The native comparisons invoke the exported declarations directly and separately compare the resulting values to an independently sorted copy.

I ran `go run ./difftest/sort/sort-entrypoints/review` on darwin/arm64. Ten literal observations matched pinned Go and compiled Lean. Recomputing Len, skipping IntSlice mutation, and calling a nil Less on a singleton were rejected. The author comparison for this declaration passed 12 boundaries and 60,000 seeded cases (17, 2718 and 65537). [Reviewer control](../../../difftest/sort/sort-entrypoints/review/main.go)

The tested outputs use signed integer storage and reflected integer slice types. General callback effects and arbitrary element layouts are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
