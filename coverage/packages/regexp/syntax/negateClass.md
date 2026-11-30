# Independent review of `regexp/syntax.negateClass`

**Verdict: FAITHFUL**

Reviewed author commit `765c316` against pinned Go 1.27.0. Negating the empty class yields a single inclusive zero-through-MaxRune range. The partial case checks rewriting within the old backing followed by growth.

Pinned Go and Lean replayed 5,040 fixed and 60,000 sampled inputs, using seeds 17, 2718, and 65537. Of these, 55,695 rows exercised valid indices for Less and Swap. Four independent literal fixtures exercised the registered properties and rejected eight deliberately wrong outcomes. The scope uses pair-aligned storage and separated, disjoint source ranges for operations that consume a clean class. Growth capacity and zero-capacity backing identity are outside scope.

Run the [reviewer control](../../../../difftest/regexp/syntax/range-class/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/regexp/syntax/range-class/review`.

Evidence SHA-256: `78cbca596464e76c8a08f714961485d387904150d63d03f6e38c0a56406d112c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2314c636a90344e86d262455c36e0702485e8fcc01a3cb19c8a2afd95c92f7b7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `52370a6da9094a4303af40affa45aa72207514b2728f54e6b6cbf14624550680`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `31c4f6d81fe9edfa069fd012a9328cc38b61979a93c66305e04d2f03268f7ff9`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `26fcd10ac2ba9358526dae39f06b7eabdf02214e371cb8f1185586c232d3f5bc`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4c12e2ab0925d2978470bed79ca8288d61f8cf0f1a2f406c589e948e90e55a1d`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `554de54de384cdb76af324a6c159baac0931f0169ced9b6af315e05cefd1963d`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `37364ce421ee1d1aa6844eb2e66606ebff282b5ecc8519455d907540009d9b76`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d1553c4467195c67717a961eedfffdbb6ebb76f26fb2700b53fa2167d5042806`.

I independently replayed the registered comparison of 65,040 range rows on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. Sample seeds were 17, 2718 and 65537. The registered reviewer control passed and reproduced the distinguishing cases recorded below. The scoped evidence matches the integrated files. Previous digest `395bbc8b0653fa17eb922d5ea25032f98468a6fa6fb7f3fcdcaf82e01ba71de2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1f81723960851373a1592390f4828d535b6e51902b8c750667dbde14980c280`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3b8cb46d79cfc9859582cfa14fde0ea5b1a1fa404a0a8ab81ae61d9b99ef722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea76dd79c4c98db27f9f451f9fb46c16a54c926fba6d4d4e52a1aef99840fbbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `490025ead88e0063188e06f5107526216d279d8cce9fed8e75fc393d8997c6a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acfcfd825a7236a6a70896caec78dc18a2a4164a9710930b0fc3204fe04d1643`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8434ccee3bd412fe9fcd02004f584723ad704883aa985732757bd288359a9b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94ddab9ae53ca7e748754dd29dd221952cae352d81ac116ddd42f8c5bbbe92ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5b49c81a29f8f298e1aaf85101a4ff5e91eafb35f5df5a6ac01d700e1a16fea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab6097560bdbb2547c09339fc95e16919e7bbc4abea6e9d1cafc19474d9074c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08e044470307731077b7795a058fe22559760e4af974f5634757675652410823`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccdcc137558f5d02694976e0b465f1fa27bcce3c61b4971255fc54ebf53bd75c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73a33233bf1183131aeb876c994a295d637be8fdf24f649a5c2c10c4030ba204`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c081dfdd4cf8b7fd3ededab47f161cd262cb8fe248737b94872ba3479de09cfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03cc174521ff3a710329105c0324806d275bb7d9fe10431b10f0e338dd3e133c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbbd3731ab0a14dd0a014a0febc5645260ab4dc2a396f4ab30c354d8c072126a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a79c42f1fea56d8cc98433a4a3de4afbad430e58b36c3b9ef8ce7c06950d8380`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c036f3d38e79ae28df5de9c642aa7b1338dd78b2555cb073b7567c5d898e355`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a02f7f73e37ee04d273a3252683181b0e264b6acf73a8948fb67922e94e942d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7039a44a8e71f7bf0ba4f130e3775d5cd7f0edf0e853f5833c8fbc351a4a302a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2088e38d4a9aa93ddb041ad9d7d15b445e9c8eb8d86fba52fb2549b5e235a3f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6915ec155bc4b00691999adc676a2fc5a018b55b8fb87e42e6effaf3c31d65d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c90903ed7be1d1b8a239279f23de8ae021739d82cb119c6f8105a24aa3469ca8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `217e525148ddd049b3c2ee6504a66419c2e56f8bc63c832ab477fed1077abd29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c330b409821920d5485d8ea2f0119abd7063126c29f13ee9f68a268d0e5bd616`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5179d4cbc9f3089b9113170af651641991935c3fb48a36f9b3e16ba7d4ed263`.
