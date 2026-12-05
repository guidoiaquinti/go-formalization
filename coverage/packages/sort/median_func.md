# Independent review of `sort.median_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/PivotHelpers.lean) · [Comparison](../../../difftest/sort/pivot-helpers/check.go)

Evidence SHA-256: `7a78220b6e7c7daefbd5ca63eafec855e08afc547d33330e4e5ea03b635617f4`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `997e13194ee687e21e42b557ef40ba9f7e115ce624172c19636c2edf48a6bc9a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5e5a4e6d701a3d8760e537b0879973626895fc459429b2e1db3e4640d903fd37`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6e7e3b47c4ce62a4d1b85979f9a2d115748b56379174aba2edb887743e0955e2`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `88ce028107cad731d7ec238f625b25890780c7cd20efabc1165e853f29f21ee4`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2a9154d4560b2be11c12b74265c5b2318bf44318aa5ff3b432324413cd29d506`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ddf6183e4ebcf5aed749ff185c392b908992185aab2aa92a771101a3b9508b93`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f609df2b6cad8be210fb85ea7ae21d35d444d0259bf268f3d106b75a7b622830`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7b4e880081d9174f8f9d3b2172427ba61f3a6819f861077e791e13cb5a666b2e`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `195ceca0a91df8943f5b5ed0b79bb03f957215b1284e7ff50e1e79ae68ef902d`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `6739621108c5f1c7f549c1ee3dbbf0c9dfa4901dba9ab2cad8e504037cc21dcb`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ee7e763364cf2a370c01ad927e6f8d4a560a5c01fec594dbd3860c6bd18b0a6b`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `ecfa8318fce1d10e01cbf080ef0d4b3e7ef4927a85709bf6f8f902f649f0a8f2`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `78c133879ecdac36aafcec3128d1e19677bf4b4de4d723012de56fe7fa365681`.

The three comparisons form the source index network. The model updates the counter and carries each returned index into the later comparisons.

Pinned Go 1.27.0 and Lean matched on 240 fixed inputs and 60,000 sampled inputs across seeds 18, 2719, 65538 on darwin/arm64. Eleven fixed traces passed for both Go variants. The unchanged counter, omitted ninther and missing decreasing hint mutants failed 3, 2 and 1 observations respectively.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea43e6497da7e4aef8c38eeb5c6d4f043cd9977514a2b8d628d86dee04263741`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e5f20f9e6454fb870a95bcca59eeb2eba3eaa5f042a9d0488c48b816ad8bb8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8175edda64f06b80fe1c1b0da231547d139fbf70008488fac89ec66a5ed4764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9850f424c980d6d429a5f6d06d701e3254bd5a4556d7ec64ce936ba5bd6bf411`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51289f14ec20b9abd9fac49202d542c6b35745b758464c95c273ef460bc42f9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00f811bd0f136b5521b23baaa407af83521851d33767728f5aae511037d61b6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `678ec72702c8eb51cb2ee8d2a3d562c672315281a1476f860d47083108143c22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c6b7556e24dfd93cae8ffc323b334c77cfe0a4f6b9adad335e601ba0c7be696`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d334c38fddbc3e89b0ad3e0000599fd0a3598735ff6eb45a1f820c09cd25620`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1df6c286e4d812f90d615ab1351dc5ee18cfff434a0cf9ba1f5452348cae99d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19b3c9e9bc6ebf02cbeb88e2aeee3dc5b78fbde8fdf8fa3ac5712fef2274f7f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b36e3e98e4b82490496b46f3718440a6ba09c6e92da4a9c2bbc16c6e460e94e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `454fcee5adf8eb1253e2e5f944270e4fec4707b377294c070271355ad4f8cb31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0e9fe264fc451f872a0eef85ac717da98e6f50d2945840174b81ab613e866b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5debdc14694dc41664cb1d965bff7069b97a62edec5a9a5eb0c62eb742de166e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe23f946df9dcfb08291b3444bae705204be7720858aadcbbc8551adb0707e74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `852937e9a53bca3dc84cb1346bd37a7c40f258c7171e546504739e15e5a6aaf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9eed6339557f6924d5bc21178fdab5695c805254ec601675ef99fcaaed31fdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fd80644005785e2416d78f2ff9217dbb8b1ce172e28767732946a6bc3fcd2a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88db9d9c3e4817de8a7041b9b8b4bec2c5d3847cc5bffdcc6d8ba674fb15211b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38600213cec5bb6623dfb22772112f44963be7cebffc93d61ac80cae745d5c65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `068cb6dc44fbb52a500ff257221e0b1df72e8225162ef1ec07a66bbb02074a34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4a704e5e071c6ca30a1d57bcf7c3b31d79ec135b4d017f5197fc50964386635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5af25c03abc4a4e02a84a3ee053dc080f821c7a3dcdb7da3c639a25bd1a881d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2daca2181b421c62614f0e2fcc082a31d2f6e600a63d81d9795ccebdb70040c`.

I read the pinned Go 1.27.0 declaration and checked the model, theorem claims and comparison. The three comparisons run in network order against the currently selected indices. The result is the middle index after the network, and the count changes by the number of true replies. The Go package overlay invokes the exact private symbol, records the ordered Less arguments, and rejects any call to Len or Swap. The comparison covers both callback implementations with scripted replies, including scripts that need not describe a consistent ordering.

I ran `go run ./difftest/sort/pivot-helpers/review` on darwin/arm64 with Go 1.27.0. Eleven independent literal traces matched both native implementations and compiled Lean. Leaving the swap counter unchanged failed three fixtures, one for each helper that takes a counter. Reusing the median-only path at span 50 failed two fixtures. Dropping the decreasing hint failed one. The author comparison independently enumerates 4,096 complete ninther scripts and samples each helper kind with 60,000 rows. [Reviewer control](../../../difftest/sort/pivot-helpers/review/main.go)

The scope is sequential access with valid index ranges, a non-nil comparator that returns normally, and a valid counter pointer where applicable. Counter wrap is modeled on signed 64-bit Go.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
