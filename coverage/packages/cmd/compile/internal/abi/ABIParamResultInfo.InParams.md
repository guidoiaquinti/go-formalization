# Independent review of `cmd/compile/internal/abi.ABIParamResultInfo.InParams`

**Verdict: FAITHFUL**

Reviewed author commit `e048ff1` against pinned Go 1.27.0. The nonnil empty incoming slice retains capacity four. Native checks compare the backing pointer with the input.

Pinned Go and Lean agreed on 60,600 cases using seeds 17, 2718 and 65537. Four independent fixtures rejected seven incorrect observations. The native comparison preserves the stored slice's capacity, nilness and backing identity, and uses valid indices and stack-assigned offsets. Compiler frame construction, fatal paths and bounds panics are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/abi/assignment-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/abi/assignment-metadata/review`.

Evidence SHA-256: `d6cdab2057f737f986f0404b07fe6cdd128e4c588759c1cb75a3c643400eae5e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `df91b7bff380748f0818581a81f8a8974e8e16f6c69fd5b5f27ab4751b7bdd1a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0d66c3dc26c584b98985626d55fafc057cf303b9c0aff6dd15d20d577d00fce0`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c41735fb0f862ec85bb37b656c85de10dc7da64a9f878f0c1c3f1e8f6ccc5e61`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `af3d85a194c4c86f847a3525a095dce26e444e044c1bb273eb72295bb9bba6ab`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b1cba87bc8992832bdd772d72667377e96ca7cb6b746db81ef23f31b5fe52ef6`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `af73f8248a7b1cf9251e66402734dbf07a53984a9a2a8a716e0ae85e49bd095d`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4a243c59adf4a2f7a23ae7d050f1270786f1347ade7a3f3b4fb7fba600aae4ed`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `2d67babd02d836f8b11645668dfc6cf1de862eb2d580475d753108f51aa7608c`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `00db4a4e4f79d744e433d988380480086776bf1d88f0320b6ae31609d176da34`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `248f72ca68d33632a9ad919f1bca88336ab1cfe101cc40d90d2f509911aec6cf`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ac712484b05bd7561718200b1e16aec868c5de280fcfab5dc6b9a09ad25e2c7f`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `b471c4ed6c42e7da412c7459fdabef3bc717214587dc7b4deb3b7196664a7487`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `faadef1867ff69d1da13312845c3879650f6388ee22bce7b35cb5223c6ee8156`.

The native accessor returns the stored incoming slice descriptor, preserving nilness, length, capacity and the backing view. Lean models the metadata and representative offsets.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 600 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 4 fixed inputs and rejected 7 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bdbb7d43247b09eddfa09400f810fbe4c9f2461f2f0c76a4003b0bb3e62e41a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6da3982d179c8cb58ff7077ef8796f6b339a3561283c1c11a8427094542d434d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c036c7fe45743c36745cae8e44e5a1b8fb34e8a377d4a672a7a52336eeb3f2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b0a38055c7d19d1c811467092637e7251be1cb7ee9b6c2ddf6c992249d31837`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `930a65e5011de4e2ff97ab91642dc80617de796e041ab7cbc69ea89290bee2d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cfc62630320faafbdbda46573a46bae8a9b9f77848ce687da40aa005d1417f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e45d159d3049626ba7e20fde35450075d6125ff132ea5396555f961726c1a00b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10c698ca413ac884645741691eab556a5ec87f1487f1a082a835d5cff8851fcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebbd477718d6c4ea248da1aadf090ad0dadea2f8ad10c20dbd6ec2680f644879`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db9f62a2eb779547d283856a3ffd2d124bc05f562ea9fbaff77b9b83e211ed95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80cb2c769edea9f7c8ac4771effb38f6aa5bdd57572f4ca2daae423c22fd874d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b939a10e787c5ac2c583c50da1aa0949aab215955ee01853ba5d95147ec2941`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a2d27d50759d03da80b6568a5b30730a5a652e67d955d3adfb9cf1521a7043f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db50d162909f5044e051017e41220a77c07b21430f159bedd9e47dd46cd7bb84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5a63b4ce4a58ed74cc669d58f5b7377b19007bf4c0f6d55a638ababc4a45088`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a3421eb8a2ffcc20b7ff9327c0bba86147673cc11163902fca13d8f36e03cf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b06efecd9471055c431cbe5a438c46904e5ebdb782f5e9e9131dde53d83035b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b46cf3afbb884118b6fbdbcbc08124f2501fc953eb6dacaf8a212798cd4d752`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac5d79048bad2f78b85f18e1550e7e42b4bb156088be747eb52d08f49d2717b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2bc6786faebb14bce8d4d84e63f42bf3d61dcae0460a825954f4a7f9e46fa65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `145cfa98ccbf1a63974aa383444014ec92d0e0a134e8e92fad556d380293d985`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
