# Independent review of `sort.nextPowerOfTwo`

**Verdict: FAITHFUL**

Evidence SHA-256: `40fbddbad607c31402c6dc5ed84378daadb4d18ccc19ab4f14093161e6796a05`

## Independent proof revalidation

The universal theorem proves the least exponent with a power strictly above the unsigned word and returns zero when that power does not fit. The independent reviewer masked the shift count modulo 32 on 32-bit words. The prior 64-bit examples still passed and the new width-parametric proof failed. The comparison passed 60,390 profiles with seeds `17`, `2718`, and `65537` on darwin/arm64. Native 32-bit execution remains unverified.

## Prior review history

Previous verdict was HOLLOW.

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The registered theorems prove only zero, eight, and the 64-bit signed minimum. They do not prove that the result is the least strictly greater power of two for every native-width input or that overflow gives zero. The native boundary and sampled checks passed; the missing universal theorem is the review gap.

Previous evidence digest `cb446b02c127193dd13ba9aeef9a7c3188e9ca59b88b3d1d2702e72dbb0a08b4`.

Previous verdict **FAITHFUL**.

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/BreakPatterns.lean) · [Comparison](../../../difftest/sort/break-patterns/check.go)

Previous evidence digest `177b7bf7ffd68736a863ced7655bd9da5b5df5234fa6d2a546447e772d88f415`.

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a9137549f3373495c5b7975de889b0655793533a8981db4d90af0beeadf39fbe`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1f1ad1f704f848985fb6fcd2da806b055cbb41e61f673a344125ce3fc977df86`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c5aa10d6536e4275d079208e45f38e1955c9e5472a3d1b9807663c5eb56171ed`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `05e8122976ff47d85954ce4a0b5aec0402dd53a4ec97607ce4fddb36af8e4444`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5f2e3bd7f7ab2e7c7f321c1f3b593d658df924779b7a9ecf08529123c66f2f5c`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `147e5d2f09c824e47c9d79ff3a4812b90c0fbc7e09ddee964da0ea674d37565e`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `144822b3e4be09a3dbe86afd68eeca64a51ad8b08414ba37ab343a8c9e041979`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7aed1138422c0c6fe74977c46be2dd5f300742e164849829e2aa781ca1c120a5`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `ad3600147cadf56d160d7c240e7f7e08f7eb40c49ebebfff0a86791224e13769`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `320f91f6eb5bcb8a036f64661d1978059a7f493a7cf1564943a9fa5fffc40d58`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c590ee52b71273fd260ee1319806625c146f1026429506094e0c299b9c075ffe`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `d2d88a0539ae370f92344cb9507d33f13ff8fff870558c3eb332a6d85743048f`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `7a3b6179eb0eabcd351969ae32434899a2190c34243fbf3d8f6c005d6e1a68e8`.

The pinned function takes the bit length of the unsigned image and shifts one by that amount. The Lean word result includes wrap to zero when the shift reaches native width.

Pinned Go 1.27.0 and Lean matched on 390 fixed inputs and 60,000 sampled inputs across seeds 17, 2718, 65537 on darwin/arm64. Thirteen reviewer cases passed and six mutation witnesses were rejected.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a955d2f582422f34daeaf5dcdbc25cfe3e859363095f794ec9258da23424d846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d07bb0b3c8135b3cd963b6b25c5b80b45ed59c5d94843b1172f7660f5f166171`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23412c382af1dce003225a416e3bc422fd4f2d3a7b2b5251630489a093e560d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1961a33df30cbe4362ea63d10971d90c9fb6129f8de81ebc630fac7a7e653974`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2de8334ed9416ff56badd67ffd142b9af2b806778665a46c844a4a165a98817d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bddd1ccff8a5d8187d69038eabdaa3c7d8f4f15d6a8612cd3d487e29b6e97b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9474bb991e2ee72721d40934874afe24b7d4106c0147a4c64913752d6212dc80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `729bc6b7fbd2ee8cf817907e67218c00e1a12ea351c3af6efa30453ee3a466f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63df34c4d995f3ce99f1c1e4436dae76e4b311af6d7a6dd8301f19b36ef00f7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4f03d0da23f63ce5eb41c3f4e2dda5d623e89d8f1f14aa0b9070f502a2e47d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b870d0a268038d1f3f0b1b7cab7931cb2c33d82da70c8b6ac6ed12d99ad67d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d70dd470743a52a0c49db64c3982d5797858fdc3022dbc55b3acc7da7c44de30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bbadace0fa866efe0af9c891002cedd45b8cdb719209d068171953e318ab3df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfa3e1d28e7bec2696ea0ba1f9376419a0668ffabe101a1755c6f54ea124489b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a794acbd237ddb338bdb1f4c7e98d89c5af22a24c35e93c2dec24d2b2f38f38a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5231349cfacd651c677101fb9fd9f5efb878c7d03f75b0d927347151ad921564`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86d9d2e1a910c489c7a80685ddfd00cf14e1a131cc1720802f255372b303d891`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `682ceb0f64c7bb00059644f1580e7d08db31076bf13f343bccb721278789703b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39a498023a165c3c791731e1a996d05cc470f12eb00e594b6d88487a085f1c4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1404de561b97c61271487fe4762d31368f52c0ebe23228228b1bfe36f52f6ee5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f8799a63de8c418bdf400aaffd862140d5434ab3ddd4ad529d7035166ac6ef8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a316429593e17ba932dc9d6bebe046d610408383965e78414a195fc36e59774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64e18f7c84da68f5c392cbbbbdad3de9d690a7ab3a8f53da28cec80cfc9e8cd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `576a2bc5c8198aea8cf570f0f3c2d4c599664693381d3d57bb4706fbe4e61172`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f5e989b3d0ca5e5a7c3b408a77265c5763b87f77175f24bd9aea54b7ff62ba8`.

I inspected the pinned Go 1.27.0 implementation and checked the Lean model against its arithmetic and callback trace. The Go helper shifts by the bit length of the unsigned representation of its input. The exact power eight yields sixteen. A negative input produces a full-width shift and zero.

I ran `go run ./difftest/sort/break-patterns/review` on darwin/arm64. Thirteen independent cases matched compiled Lean and the exact pinned Go declarations. Six mutation witnesses failed as expected. The author comparison matched 390 boundaries and 60,000 samples at seeds 17, 2718 and 65537 for this symbol. [Reviewer control](../../../difftest/sort/break-patterns/review/main.go)

The modeled ranges are ordered and nonnegative. Callback panics and a nil RNG receiver are outside scope. Native 32-bit execution remains unverified.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
