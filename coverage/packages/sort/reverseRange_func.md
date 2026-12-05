# Independent review of `sort.reverseRange_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/RangeMoves.lean) · [Comparison](../../../difftest/sort/range-moves/check.go)

Evidence SHA-256: `5a109a453ae00d0d9ddde434c1ce8fbf13ff305c923b86358bb22b74638ff5c2`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f322578dd337edbc940c460f32436a7d8d2aad40147c5cf760a4450ab85dfe56`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2ebffa9de42a0e10c1314794be338e8415704cb542ec2991a1f21912b7c5bce9`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0e2863458ad40e3fc3551caaa4b561f8c31ac18023c15bb5f1916fb01176761f`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7665e1cdb6cbc70d297909e30fad25803303f9847eba453813416458e47b612b`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `da65808ebe7015acf7559d507ca99080568df80b75bf06d9bc30a0f9cc0bd687`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `abf275d8571fab1945fad1c991df51cb9b5982ca402f7c5ef805846e90250183`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8bff0372657ba9191b124040cb8b2cae4f0878d450a839d95f2dc1c9179a4726`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `cd771c4c7b9bd7f901f715649e070b776b8944565beaae1d53e7222c0a935120`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `f85ac39055a3dcb2be4b566bcc1b9e5eab7f77f52485eb4a414860400e3622b7`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `fadf291e5b209566bec6f90043a36bcf8c486a81511e3dc2517da7f73eadfc0e`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `29ce0b2980af30617af5d6c19bea306ad71b0e396d40bfc3e0ff753d05569fcc`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `aaf8f69b8333244b5c061924d2317abeb97a5b44bbd4d98efecc6beaa0328cdf`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `69224e547ccf2e29d0bf3a335f5f40c25fa88ef631d1e27dfff343fd22d2c9ce`.

The source walks the two ends inward over a half-open range. Lean emits the same ordered swap pairs and proves their count.

Pinned Go 1.27.0 and Lean matched on 455 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. Six mutations were rejected across 16 fixed trace observations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1055651fb41da8c80e7c7fe7d02b5fc2d14afea1b765d8f49d0b6d55df2bed77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a8c2fe6b21ff3992266d32aa9a2e295f10f14db08ef8be05ff3b9ca2acf5a59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `359bf8635a0ffd01bfe90051bc5eeb457b333734457aad6c815571f0b8419715`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c3762d15f1fd8c5da9a328e1d72fbebf55c6ea2f465cce9516cd8335cf4962d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d74c479465a7e3d1c1f3e03b7b537a43ee7f07857c919b1aea9ba9dd96e84b8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `874eeb1aa4abd40d402834d9b770934586885826582ffc2c6d7054cf810bf16e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3de9a67d7f0a496e422bba87edda482c18f6a7eeee93bb48f44f5de23daaf53a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91a6e63977815beabaa3f9f0d4fc0ed3c425bfc546d24935daa9feea95111c10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf8da7f12c3af114994bf2fb8430783843eeb7c75d0c752e62242dc86a22289d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c9bbbe2875249ce852ec2c080af03ca2975da1303b52500d806d5b13760569c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a67e9480f634791de4fa19c65d03ec5367c062d083cca1b485f692f49a382720`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2016b6f6b5b2784d78378ff2823bfbd69f93119e4a96fe48502daf7d19b39a63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `589b9f7f8b0a05e8ef21d416efdb40c3abd3e1a8f206cdd5f46e4dc1bcfc0d72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cde491215acf1e2ed1e260317dcc8dcada375b7735e618ec36d4f9a21fa445a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88699afeb8c4ec338703b47e9d94e604ca98b822934c90f20be2b1a5f880e1d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a0253050c493e26ec50bd7f3f5b8b0ec28f1ab6771516f82bba0516d4b01bbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5c4ff59c791a2a39feb7734af9d969ac794c7e830b67733fc783614a531664d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcfff640db0fa998e1d3f1700d6da57f059b073ac2d627bffc3ddb7546eadea0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e83443d6087201f8fe9b0f82793a848835914dbae1d00c0f87f9d4d87f306436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a86e99a28d6bdbbe0a5b74587f627ab1c8d3bfea93011c0e96e30dc192f42a1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2b748a441f876cac49f8af7aededf299ee6820566f71769a07690e314ef72b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6117a3a365bd332353383110455ef3609c242e17902be66378f778fc6b70322a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c1041a3b0457b6086f2066892fdaaaaefde41f61c184c27c09f623fd27f9c8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32fbade52b127dc909f472308ea628f4455f9b63a3bcf5dea729b8dcecdf3cd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9389a078c82083f8750b4b5711ff182d810157f599d8062ed35cb4d477f0380a`.

I checked the Go 1.27.0 private implementation against the Lean trace model and the independent permutation oracle. The helper swaps from the endpoints toward the center and performs no swap for a singleton. Reversing the order of those disjoint transpositions changes the observable callback trace. The native overlay calls the exact declaration, records every Swap, and panics if Len or Less is called.

The author replay passed 455 exhaustive geometries through width 12 and 60,000 seeded cases (17, 2718 and 65537) for this declaration. I ran `go run ./difftest/sort/range-moves/review` on darwin/arm64. Sixteen independent literal traces matched native Go and Lean. All six variant-specific mutants were rejected. [Reviewer control](../../../difftest/sort/range-moves/review/main.go)

Scope is valid index geometry with nonpanicking callbacks. Rotation requires two nonempty blocks or the all-empty case. Exactly one empty block is outside the pinned caller domain.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
