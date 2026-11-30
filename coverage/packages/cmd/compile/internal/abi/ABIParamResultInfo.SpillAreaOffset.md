# Independent review of `cmd/compile/internal/abi.ABIParamResultInfo.SpillAreaOffset`

**Verdict: FAITHFUL**

Reviewed author commit `43af242` against pinned Go 1.27.0. A distinct offset and size detect confusing the two stored spill fields. The scoped Lean equation passed the kernel axiom audit.

Pinned Go and Lean agree on 1,620 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Three independent literal fixtures reject fifteen incorrect observations across the twelve declarations. The scope covers initialized and bounded metadata, assigned offsets and the registered alignments.

Run the [reviewer control](../../../../../../difftest/cmd/compile/abi-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/abi-metadata/review`.
Evidence SHA-256: `eadda9db807c4022f16f1a66fd9d820a8b8aaa30f54f668f4813675481132b13`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2d1cc454bf4613981f1a97465ccd5791e6c94b8231cff4c4bf2fc9d512f8bb75`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7d1cdf0a8513756beb1829ce29e5eeab9a1c4046e676c85be4f923a130e2ba49`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e760833a73b4dc540674c64c69798dbc56dd1d2d00712b5cad78cbe6e5cc75ba`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7edc9125c6625407fc883ba2cd1a94027b6c6dbaec902383a545cd9284ed3641`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `74d8237ed48ad06e10c94e648a623d29215aa9c9b86c0cdff036c84645a14703`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6c9fcd1a8ea43307f451fe7942071835fc57c93b0621a1f977c57fe6a6117fe5`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `59c77bc5a0bd4d2c5aa82ef9f794d2138b2d539e6bc5b44e1b4d6ebbc69bdafb`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8bd278239441a378a6a76ccce0212a3169198e96f1ac01975bb725cce3fd0452`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `b132dcbeb31a908b9f3361bad991c14d9cbb4953c5a0f5d781b976f87125349e`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `de9c16f905e70d049fed63f336f0fd7f8fc832362ca8f9b34626a4b284fac3c7`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `cab170cbc847c78d762cd8552ff54104184d841af15da3351045debd5dd2dba7`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `2d10ea138cbe5ef6038e7bbc216f92583800a81a963ddaf0f0d5e1c95370150f`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `3b3495017268773a6caa8bae9fbdc12232b914160b88d19df253b49596e73888`.

The accessor returns the displacement to the spill area. The control uses a different spill size.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 1,620 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed inputs and rejected 15 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a52b10cb387df5aec0e54a6d99aef738197cb18ae0c535bc2cba248205a8e704`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29e782cccfee47987fe7d35427d1ba3d5d65734dff5377206f81608def9c3a5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aa2894745c9e23d364ec21cde6908febf484e72327e8e9121dfe4a26cbc24fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5eb7b759fefa5c6b802a5fb23f897fcc0299675e1475c8fc77c335e5e9b2a40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63c50d8d11293da4da9dfff4cc20615a800c9e698f16799cc95e9fc638903764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e07dbdf08338400633ce28bc616b9d3c95b0591a465ee28420eaa721c073bd6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bc01bfa1d3ed1fe02cad8a8e55d8ad1297f0e44863ed04152f3ef4265d28f20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbaaa99355ee44cbc4d02e5141ebe93d0f54ab91eec9fb3265e679133ad2b170`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e849ff8d3d9190964b12526f4d1853519cd550cc386b10a32fd9bb56d260f1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab75ad9b93291fdb94e4d7676f01e2c5f0ea38908b2a0ea077cff458c8702dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66d131692755f729ba5f5b93ec384c6fcab5d05e6c9e7e8303caf8932ce29fcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ead527a2dad9a1d041eec6f9b4357479f0f1add95acc161b45a5447814609461`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `658f9f25b09e0acafab137f482fed12ebd9dca63ad93fe6d378224ed0ec21a28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61ad3634a4ef30b637d854ee7c4963951b5d01ab38d5769f9d7ea2eabd76519d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0c678f09d073fe06525730e2d2e89bf30286cc69bfd64f7c062fdfc330b1940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8a734c5f20f6459d8c617efea85adc833b8518f84c3c5bf8472f63505cb6157`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c634d4f73dfed1bc7cf7c9bb762702a17fb07dc61905af97b4bdc46df4d990db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c056110b4643ed2436928ebc39df0d7e2b8ecc49a62bf92ca2299f8ec7098b47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f29de24760ff9b8d7a5daeb1b71b9c985c67d9828c79c358a9539356716074d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a54b540aa1ac39628e77101257dd6ca21bcdf084187b9bb0b167016d725c30cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edeb2316212ebfa6ec6704ad05c48446ab7c6d021fffa9ca5a6ba03c6ddb2b1d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
