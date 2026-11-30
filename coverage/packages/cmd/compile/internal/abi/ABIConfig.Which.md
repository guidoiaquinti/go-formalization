# Independent review of `cmd/compile/internal/abi.ABIConfig.Which`

**Verdict: FAITHFUL**

Reviewed author commit `43af242` against pinned Go 1.27.0. ABI byte 255 detects a signed interpretation. The scoped Lean equation passed the kernel axiom audit.

Pinned Go and Lean agree on 1,620 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Three independent literal fixtures reject fifteen incorrect observations across the twelve declarations. The scope covers initialized and bounded metadata, assigned offsets and the registered alignments.

Run the [reviewer control](../../../../../../difftest/cmd/compile/abi-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/abi-metadata/review`.
Evidence SHA-256: `71bf69c9662db93355bdd096f250bf69b65016e18fe2d0c28572885da1cde072`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f23203636a99e1867bfe939d3aeedb6a1fd1cd2379caaa9c9362307fda0ec0f1`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `85551fdd202b8e0043ea6e13262ae965fdc96c5d6d351877a4afc86146df4da2`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `58b30e5d40af789374ff928785a6c1420fff995dd4b49d638dda176c76c660b5`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8a23506669e4a16b5820feae58b2771c3a09cf3303caee1e2bd44ebc16075d97`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a30c145163177b90d89ad4a28fa57424bdf483fdfba2f734b6bcb279e1e8870b`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3344a1dddd868fcc1ea55aac54af85f255309a6b763dfd72e9502b406306050a`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f66984e1b55b6eed3266c1c82d15e3af67e53bda5b41723fd2780ad77337fdf2`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `852d33eeac5401f54769ca95412782154729ff7359c8e1a3b5374f79b6f149bc`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `34d8cf6b4cdb61cd52eac1b2c0f0fa8617141d2d5b217e6db004d85c6d7d01ac`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `fad64e55859538953421588c819f01f3c8af2bf1c9b967c174dab6fb324b1426`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `4e74af455ef1048181a8f8166054fa08114df579e040fe767b839bd7d0aacc4b`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `a8e789421430e2034ef86342a8c7dce263b529b86bfe5f23e6dc34c82c3694d5`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `652155bfbc1cef61ad14454ba7b8ed46ecfd0e65d0ee3632166f2eb93a8658c2`.

The accessor returns the stored ABI identifier. The signed-byte mutant disagreed on the fixed high-byte example.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 1,620 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed inputs and rejected 15 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00a581631f12f49cf5359d61a418c67d2d9ae96945d1250732010d12f5a0fb58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93f4b663a972dd0dc29878acf94878cc50a948e0f6d9b4a7f2c551f48583f119`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18fea0f68436e684d43d3a51f529adc513be47028ce0f9953ba5f11f798f24e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a50fc8cf28182d9d3b67649eaba689622ccd18bd4682ead103fb5b3edaa5731`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28e16a8e284f9fcbd032bda3262b26c3569e02f63fbcf7e5ae363e7070b2c1bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e03aa71f43744e5316ed0d1fe3f4ea0246c7d29ca105e330c43b2614767224ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `266fd521fb55381dfa08f096a0a7324c3e3920934318e1e228ca408a8136c803`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09b3b2bab0a1b50ee68135d9573a5eaaa8144df577716d1e0c950d3aeb5d587f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a54ef1fafff9bf6dd2815d3ec77b9d25074accf54b992fe791ce0282f3da8343`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3e3277b31bae64732dc2e6f9652d68f4929516b5693711b1c4051d9616bce1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cba4c673bc6ac434c246c6091fa2088e3ee3bd8ac2089afb213e6d89506e8b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9223bce7d7e4c16bad88b01ab38cb86f44f6c91ec7c4093c20e9a435961e3fef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61731135dcfe955a20bb65d5a59feb6781c8b7f0e6a68bc795c6a52d216185d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09ca20eae3ed52d933b5ca4872ed5f0de587363c4a526abfc9792679cc41cc39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c301b2936a09dfd601355ace12dd156e8fb0e3a7df19adc3dafb1ced77e8db3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f70e604c9ec9eb3ad3481af917b1e9ac10869dc8a6ec79ac6dcf40d7c77ba541`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3a9cfe84c9428597ac41efcfebdcb49790f2dd3b2b31c72486a9baa5c96a2d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bccfb667325b26d652de776c0eadcdaf6637233a604704905035cdfc7d05871`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f33cca6b62caaed3782d64b2410ff134cee730c2793d1f82a94b877da68f9b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db87c7a315c248b46ce165f28fec2d6c0a53742048f295e1df7924bc5d4579af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87ed95896f583b777d8fca3ced4802fb44cb0d7001ce3de81776df8dad955f3f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
