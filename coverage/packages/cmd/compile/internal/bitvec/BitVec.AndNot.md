# Independent review of `cmd/compile/internal/bitvec.BitVec.AndNot`

**Verdict: FAITHFUL**

Reviewed author commit `e3e7767` against pinned Go 1.27.0. A pair with different exclusive bits distinguishes left-minus-right from the reversed operation. The native observer also checks exact aliasing of either source with the destination. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the independent oracle agree on 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Five independent literal fixtures reject eleven incorrect observations across the six declarations. The registered scope covers valid packed vectors and nonnegative search indices.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/bitvec/logical/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/bitvec/logical/review`.
Evidence SHA-256: `2be1242603b98b899d017927c5c804f09cf45e432690507f8504023c61ff7679`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `53305c96034823716e2063bdeaf46e2ac45e66365d0d70695171c38c421f53d6`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d75ac77c60a6c575601ab4bc3008ef22f22ff5c7aab03d93201797fd9db7594e`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9089e2dec954cdede351b09735f739bb9c461c37bba6786d652334188e8009bf`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `356d72449b576c4f7a88a7ae2489d162d78559cd07e58fb09848032cf76a9012`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fd98d1157393112e61fd8a7e28b5d9054798b1b139f14922934b8b0476ef04bc`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4a89c3290a8de0f77610f06a5d3d636ddfa5a1aead182386948752c0d1b7667a`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a5c7a56dea9c909932c04323a16a7db425c1b0a57f1c3d7d9c54237bf1f01460`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `11aa4069b580d4f79507b4602d5d464f19dc3cd06e9111063d62f79a44d4e7ec`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `9fef840cbab2cf1af10275938a0dc7241620e96eb66c58ce6b3fa59e77460cf3`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `0b8e703b4932042185f583e699c049e834695313e7e8f1db85a2f91c129819e6`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `f212b88b305a1121d2e2a4732929357702b7499729a83691eadf3dda85f30675`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `67ebbf7d77c1d9a72703b499913f0a3d1b918df35b0bf3ba679ca2f5e4f50f64`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `553e20007c55ee055fabeeb7d3023993004d760c4341ee9361a2b235b7a48e2b`.

The loop subtracts the second operand by ANDing with its complement. The Lean zip and per-bit oracle check asymmetric inputs and both exact-alias configurations.

Go 1.27.0 darwin/arm64 and compiled Lean agreed with the independent oracle on 4,096 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537. The shared control passed 5 fixed inputs and rejected 11 incorrect observations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84fddec60477ba545bd8503d375a847afeab16c9fc377a347b32bd0acdeacd00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fbeaa8d263c063635d29722424a910c3b6432749586f9c4982c7637fb0a049d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75e45bd2a82232dc9bbd410ceaec05828faf1392d5430d018d21d675c2dcdd60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e16869b680eb7bae8b0896e92e31e44aefe9013226902a68b32a9eae29687bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfad6a600fdfa4c25afb28782b4e3ad2f870fda099fa0ea567d555aade38cac3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52f23fb101f2ae68406acaccbf8df0d12e50f0ce3f495fd1c1bebd7cf9ced979`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1baf228db50b2000cf672acdde4670ab926a94d25cb552f675f25dad50b32b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `348467d023e0aea3acf0597443ac863429513b55590b76cd671454cecccb9a12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa89d5b186a1fc3f046a55dc41a3519dd304526e870d96a5322e0961483cf941`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e518987faaad0209f6355f71b13333da0379bc697a28a9642534d65577d70d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a3bdcb6a92f747b814fdfbc911f00aaaabb04ab868acd8d6a56e7bfbc6f22a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4996ba257ff63c79fce635f9cbd6f77c92e08070d5182b9eae7eacc246ba4f97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `073be155d92dd6944dc09374794318c7a29ff528630dbaf94ed0196e9154543d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09f32426e2ea5fcffa40a42fff57d73efb7e9e17e63cb8b84349a99afa124f1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `007cda92bf41b9b642d9efff3b1a8d72db0a352e5a026400b9518f68d0a85bb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6f94052bec8fbcade6291d98d97e42a8288d7392ee8178919d00f26d9014ce6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac1d492e06bae9905a710b1213f5f0bbec46e009d1fec2aa4c1e5a46c6aee451`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edc13a07bf38cdbfc2d3530a98a32a4c89c229e585c225cdeb80ec4ff0aa145f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d934f8312d78e6424492527eaa907588c65f343c254eddac1ba75da3f50c2069`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab7375f343f9d319d1d19d4445a63063255732cb4735188e341b2066ca82af70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df8f483abe8c29e5cd78d4cb0de812d84cfea99ee6395afb41aae3bb1bc334cd`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
