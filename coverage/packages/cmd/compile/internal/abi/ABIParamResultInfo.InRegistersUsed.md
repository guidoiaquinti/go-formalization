# Independent review of `cmd/compile/internal/abi.ABIParamResultInfo.InRegistersUsed`

**Verdict: FAITHFUL**

Reviewed author commit `43af242` against pinned Go 1.27.0. Input and output counts differ in the literal fixtures, detecting an accidental read of the output count. The scoped Lean equation passed the kernel axiom audit.

Pinned Go and Lean agree on 1,620 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Three independent literal fixtures reject fifteen incorrect observations across the twelve declarations. The scope covers initialized and bounded metadata, assigned offsets and the registered alignments.

Run the [reviewer control](../../../../../../difftest/cmd/compile/abi-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/abi-metadata/review`.
Evidence SHA-256: `5caaa9e8a1aac888d2ad1ef8dcd37c5c146acb821e8f004bb369c87e43f4fdcc`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c439b373c3cbcb16b7ad19b5591a40ff7e04f45292f4c169695af42d90303c84`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4310a36ef6c54224dc26e2156cacf0300cd3cc7e82392647c33b142ec8095dd5`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0b162602d5c614e2643d9cc88edb656e8f6a8e0c62fc261c595b3a2f28a00784`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `894bff23cfa18998cc4efbe985f46aaa0457118d60178ad48e1d336e3d8aba3f`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9e0cc460cfcefe8fc6de18ae81ab528595bafade39dfb1864ecdebbe7971421c`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ac5dd7df66b33e89d37d9f19a385017bdf649f05b8cc92da6206c8f3433edb68`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7c4fea014c2533778cb26cbf149634d128dad806d47f2311629b9c29430e8855`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `6acad0f968e3eee1d159c049b17a61345d7b16e259306628abdf941007703cc0`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `66b5279613c457d0a8ef08292f971d5928ba027e16f653184bd43c48c1080788`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `6d574f9e3e6acdc611671b73f3984ec7989849e0f79e2f0f6c7ed875270cc629`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `a12cbb7ef64443f78c70ed7644dfbdc273ae7260d15153052ce7b70002c7b1a9`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `cd73023cb4b4ce74ee963049d8b8fe785894e1a2767094b8a1cf1231b4a48708`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `6f9c23900d2af50ba5865a37c79e7663aa0156600558a8065116dc46a943b5d3`.

The result is the stored input register count. The control distinguishes it from the output count.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 1,620 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed inputs and rejected 15 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f44ac83ef02214515fa4056d63fe821ad881dbff18f032e7d75706633d169ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5437c9224e6361388cd95b24a1c3e0a992a7efae4804ac6036f206db8ede4789`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e9ba4f9f7d3b2155622199eb6509827b77f44e0b09b48b7cb3df95c0eee2938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1004f87edf86289cd9aabd78d01ce1988e45eebc051084e0094a369e61d6ddc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09739d159be41bdd263766ca61a696c650926d503e551d892388f224ec49182d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49c4e717e795d3f250898dae3d8b5f27cbed601ea7fcb9fd2b766763cdf8af2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d05e9487c9f06a1be00e14741afd7cfbb7b6825c02d2402e3a52ed1305e0e18f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac45610f6c26ed857c2fe648f8600d80e1b4ac45a95a4da0fa1e3a60467d9804`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bcac83f13420937fb2fa14fed052ea2516e4c594d5c3caa0a4c0039c08e45e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29634c457171ee67d91da9cbd59abc191a646fe2b0db80b130bbe681555aff4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f55a87bf9b50b1e70210cd93041aa5bea6c3f5d499545b65f1593c9da3291b5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36941a21187c1191d52b45f5fed1a72a42008d9a7136877197b868abc7da0d0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9744ed748d822d7614f03f8f120b015ded72ef45bf27c327bdf226bf90839677`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d09e7e5197a23b902e8965331544e482ed72255adf9f0c0ff3b16615004f0814`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eccbd8f642743f83f670098743f5695e3e8844c99915dc4c1ba14420e4690d29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `effdd0d69ac82a16e6f1f788ea448681069a8414588b0d24dbba9b808f14df11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f14056e5a5b7895714d9e65014086763fd28b99345fb6fba71d68e97c5f05da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e60df862327a1b669bac385df8c536183cef85a1c0aaa95301f07430a694d172`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f50a917bd2cbd91fd02f1333b2fc527879a9d30d3c01ab8688772ebfec292fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81b97e983926900b4a790524e889a68ee1554004826081736561c610d406887d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cd3685fe3fc929080a08ca8fe1de182e5447689e7f8ede2bf5812ec4b285f70`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
