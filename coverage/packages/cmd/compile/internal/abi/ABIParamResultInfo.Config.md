# Independent review of `cmd/compile/internal/abi.ABIParamResultInfo.Config`

**Verdict: FAITHFUL**

Reviewed author commit `43af242` against pinned Go 1.27.0. The control changes the stored pointer between equal-valued objects and requires the exact second pointer. The scoped Lean equation passed the kernel axiom audit.

Pinned Go and Lean agree on 1,620 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Three independent literal fixtures reject fifteen incorrect observations across the twelve declarations. The scope covers initialized and bounded metadata, assigned offsets and the registered alignments.

Run the [reviewer control](../../../../../../difftest/cmd/compile/abi-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/abi-metadata/review`.
Evidence SHA-256: `98be8ff733d1624ad4d80455013f5f70f567b6ec68aa5118049810b795a94c17`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f45809a315b33428ced35a6d128e308139b32120365bd726b65f84f2dd41db47`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `19c634ad70d504a838c3582bcb82c164c28827f276cd339e2106dc24a0e6867a`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c8b1005eb38a34e3ba908c2fac5d52527377e02accb78a406208805d5af4daa8`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `19e5bdc91c94c2345f4298e9e7f84bc22854004e09a7bcf69ee736e6ecc4e05a`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `729793f7ea71e73a1ae0c8e5903761aa45bc2437325cb7a0a156327e0e9185b2`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `de1531926aafdd442d94aa22827c99ce13a30dc22d793111b6b4d9f10a66db8d`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9dd84c1c61a1869f81121371cc1a8551d20fd50574e465a7070a74ecefd79b74`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9a2fbde709d60710beb719c66038032f6a4e535efaca7059ca0d41dc202ebf4f`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `9e1abb46378b70df9c05dc8597931421126490ed6501f22c572b9a3a6d10ef53`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `59a8acb750d08f3638c9e74861dc8ec4433cf354933e6b278064537c9f97cc09`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `0de7830f0f2cff3e1ea845a01811164b8780e2701493abd39bd5401b6e179e28`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `8876bce9d7a9f0ef4e110dcecb874e34e8c4110d1e4adae51e251afbea7a966a`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `9fc6a75316918923c2e647984b832efd5699a107a7b4d7fc34d5407de347a7ac`.

The model uses an identity token for the stored configuration. The native control distinguishes returning the original pointer from returning a copy with equal fields.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 1,620 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed inputs and rejected 15 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9af3eb20b8a2e09497b40ded26cd8fd702f71b1727c032224eddcfa7ddb87aef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ea88df0329a89155507511f7a42652ec43e52a87bd56be980c329791b6741c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f39ddb5eea411d79adeb133870710af80d53c410ca78c586c5f3237794a4cdc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5184ae6eec11ba48789b05c3c608f1ddfe28edc290aa0760950a8af8d24d81b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5cc5f60d7d7ff073e47981a74f57aaf2cfa0e491ddb70017478502714c72bde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81a23bf774c69e93f30203ce58fdd0a871817e45f69b50522d148a93dafac3c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dff4a307172144b1d8ad4f24ef0a37744d8352222b5a513b9671603d5d91a7ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6874c27689cb2c711139e6f92ea660c42aa448c415f80c64b89ec12609b45dbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94de99c7fa9d7332b1d6b42bc133f56090716b74c8dcea30c5ddd61ab7d7a8d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3059c298b0f709bda9873c278b4c56a5e8d7227975e1eabeb131bb568b0d7a8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5b62c8de4b9ac2b97fc71931fbba2a71a831e9315bd770d41afaad549fb40e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b5c379d82f814abd7285819a37f6546fa1b2b8552cd1b7e4cc296ec95a9ad79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa9807526027a45ee39e562848985aa15f14d6280b74475283cb9f1dd9796d65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e43228170fce8ac2ab155aff66fa38c505d88f1003065bb892145ba8c3274074`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8813b2ee591c23b73943319be8f2528715255948df4f1c44cf4bef21b910392`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e59bf30747e2f28290c922f1959448cb64f1e594f5d846fc8f1b386bec3491cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b705f431656994dff85e31f9b0df0ed05112883ba8f1cb21dc3fb9e0242600f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a794784f9fe1a133cdfbd7a4433012bd5000351a2f44e6f3a447814661ad96f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77b7090db540a60254fb3a4b90ca5e985f83ad54bda56a5a23270c1d516b9496`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff55b56da3b1ad11804fced341a57c5dc590d239b45fcca460bf07a4398b7ea0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc9e0e61d7bd9e76c74c6f90e7278c5ace45893e28e96eac05a73d0f3244a858`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
