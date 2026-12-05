# Independent review of `sort.symMerge_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/SymMerge.lean) · [Comparison](../../../difftest/sort/sym-merge/check.go)

Evidence SHA-256: `3b9144ae2b2aff1966b606c3075644d6e56b153250f339a75fa6074e35328352`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ca768ef11e12f23948b0100233d9026639a13c074de4e8c1dab768c0e44f832d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ed07e9cfe1990f8bea850cb62748ed9980b64eceb1f34f6a817187297e5c11c9`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1b6884abdd01524e79358cb4c3cb6f0da494f938fe5e76b527c69462191c025c`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `01fd40ad0268841ff0de72f04fe10ba3871cda00ed69d9f26e498c2fe740f4ba`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6f69ec2d3a0cee15c499bd3d46c08f2dbe85352d6074c7b6a514375706fd68c7`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `29fd6e390823a34e8f85d48431fe513aa39d9598bfe92371959c2dea008c8d4c`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `68774201363a1543396c4164fd96bfbabddcfd5cd43a21805f5365eeadb9de18`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a84305ddf20969351af906d7869a841ee2a86171282be43819f5333adce64e18`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `b60e8fd341cadb4a87f12a7cda3336f22e39a4af86224f8a121c39f07ca80921`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `30d436d2283eceae7aad8c27fb60039de78f257c41c4fcc6a9dc9312b3300606`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `50dbe6673ba1aebdfb0193739e1104f1aeef8e8e9aa3496b8d0065a0a3551637`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `729dd8696b553356a4a44cdff93d41b8c1b9f8ac91a3bb9f5583ba24d43b4f2e`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `6f0448e9fbff190fe551627d6a8ce668f8d4882d785870e9bfdb6dac6c82a99c`.

The source treats each single-element run with the appropriate strict or nonstrict binary search to retain ties. The recursive paths choose symmetric cuts and rotate before recursing. Lean and the native observer compare exact callbacks and final identities.

Pinned Go 1.27.0 and Lean matched on 15,175 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. Eight reviewer traces passed and six mutation witnesses were rejected.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8370fc64ed5d13dae2127fb986384a30a74f3b545287203c5bb2368f07d5db28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `722b72b5e4e0bbe83dd5e59a76759491b3d15917f1bbceaa5530f19768d87eea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `517722eada150ed70f50c692c025c02cb32ab4cf40aabf04d8839418caed022c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65ecb1d2bdb661f16d669aad634d2992d18fd88dac40774546236b2d1e26ca1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea6b5c755f114adf329e5030ed6d3debcb455b8e6bf81bc076617fc172816f12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0dab40b7d845bad79d8e02e154534cd702101cffabc5e26bd425ce24ebae70a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80f8fd45b4575af9004da230e6feb84f4a9ffc701d2c97059241dccbda984cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fd262aeea27cc6c3d7bba1410a2f9b7a633b8d36827be878b3d791c67b51007`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1db78126cb8bccb96b436ca4eeebbd2e2c35cff152519843a95213daee6004f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22ce4c2ba0b15f88726df17f1053630a9f54c85c9d0f080f33babdac06192cb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f38c200de6ff3fa7a3f5d9c10018e8a2394e41669c4caf77c1a2ea3d91698beb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bc6dc25541658cc3fd22526ab54a8ec746290313679ec4d1ab29d4fc74b7d6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `272587b995d9992603062fe7880fb2b41d8f36120ce3b03ca1073e529f821e0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ff39892e77077346a8f465032c0c20da01817ffaea3a930a74f5fa67c00b825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `662c1eaf0670b1fc8bb68fb86af52b45533a8f9fc0d130597892a56b66d115f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3367e58642df0e146cb2bedb4d3bab1e57237dd283d95ca31953edc308329041`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dfe34a750ca6b834cd2b1ed2609fc44324e927c3cfd6a804cbebb543ca38ae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5517cc91552d24fc11981097ae2af2193db2b031f53d6cc14d0064f299454081`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1535c4d69299f35dd0dfef318027810443825a87e1f4ef881424e89bd53add2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27386d3f8fffbb74a16f9aa7635507fa74ec1f9c88b12082002253e58ce8c957`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `160cca35e7bf79c325c3194a0e88da4f68ba09249345480c5a7242a3a9234f7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0612f06e1ed04c8f203b15a14f862845357dd33a45c9b421c52beec61b62c82a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afc47cbfc14aa1ed0b5d4534adf34d7b931a7dbae40de0bc26e3e9d3dda76386`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6bdefcadbef2a5483f8ba2d89f67a764756f2b0bf945dc0a9b08d5514d88178`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fb0f681fa4f164287c32caeee3fa62f0ace28372e8f1210b2df09c2b81a0b88`.

I traced the pinned Go 1.27.0 declaration, Lean execution and same-package native overlay. The left singleton path searches for the first right value greater than or equal to its key. The right singleton path searches for the first strictly larger left key. The different tie tests retain the original order across the boundary. The general path computes symmetric cuts, rotates the middle blocks and recurses only into nondegenerate ranges.

I ran `go run ./difftest/sort/sym-merge/review` on darwin/arm64. Eight independent fixtures matched the exact native comparison and swap sequence and final element identities. Reversing either singleton tie rule or omitting the central rotate changed the observed traces, giving six variant-specific mutation witnesses. The author comparison passed 15,175 boundary fixtures and 60,000 samples at seeds 17, 2718 and 65537 for this declaration, with an independent linear stable merge oracle. [Reviewer control](../../../difftest/sort/sym-merge/review/main.go)

The domain is two sorted nonempty adjacent runs in signed integer storage, representable index arithmetic and ordinary indexed callbacks.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
