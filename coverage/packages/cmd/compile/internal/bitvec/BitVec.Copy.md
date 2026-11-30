# Independent review of `cmd/compile/internal/bitvec.BitVec.Copy`

**Verdict: FAITHFUL**

Reviewed author commit `e3e7767` against pinned Go 1.27.0. The controls distinguish retained destination tail words, truncated long sources, and copying packed bits past the destination logical length. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the independent oracle agree on 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Five independent literal fixtures reject eleven incorrect observations across the six declarations. The registered scope covers valid packed vectors and nonnegative search indices.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/bitvec/logical/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/bitvec/logical/review`.
Evidence SHA-256: `6e1f20750612eb2d5098eadfffedfb3603d592e903df9b2bc2c02891f8661e11`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e3bdbb587a2331eb78e15ec3f32e2c8235435a563132b74741ba92e7fc2c7ead`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5d661393d6449d1dd071cbf6f26bb65dd8857b17007547d875a978c6a16d0616`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `753089dff4f2dd1db9a54663ecc7b37e0203da27ebc6539ef74b8002b4df2a6b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bf318503f2addc33e099d62dad532a590cfc61be694c0ad61f57ad143e50409f`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6f7e64c7b7998fc1dd9978889e45e6aeaeb305e586cf1b5559386b82a1f3ed89`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6cda7d53f7df6c99a5b3b5b73dd8f4dbceee1fe944f688e48800ef1333458632`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b0eff89b615af5e9109392d6264ae939a6d316e795fb7b891022ea7cb81b6bed`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `6fe12064ca2d892cfa6659d1be3a9faba0ed4049162efd2ac3cbd9b331dfc2a6`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `dbb3d5a8e14e303fb77a81e897f2c264d0f739c8b1649d0e9b9f2674ede85dce`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `02140735f4e1b1b02bd37c05cd2332c8e3034414ff0c2ff7264d42ae1e1951d5`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `e4b4bd5bb33d754abc9160b8ac54ad86b7d869cd014d6e9bce4b18518a24136c`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `111302a984e617e22bd3ef74a7f926493cfdba4b80d996b763b8cec5f7eaa42a`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `f3bf7931f1bded6facdd8e82ef2b25a027329ea3ea00db2a380935034d2aab8f`.

Go copies the shared-length prefix from the disjoint source, leaving the rest of the destination untouched. The differential includes different logical widths and observes copied padding bits as packed words.

Go 1.27.0 darwin/arm64 and compiled Lean agreed with the independent oracle on 4,096 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537. The shared control passed 5 fixed inputs and rejected 11 incorrect observations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `463c2a4d572161d6abd25438c0a80f83a3ccdbf2c59c81d25f7acce0ed23132d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff9f8b49c427de804309b98f965b080bfc4cd689596881d7ecac29ebd920118a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9112071b2cb03e2e3a5692cd8d30909fac13c0b5b6c49120813a2a8e2fa7b3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `195056da2412d95de0ed705444bb7ca714a0dc065305a90caddc620c56294d12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dea2a3191f8af1030d62a0b07cdb77b58f6bcfa3331943eb86d54620132db3c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a69f85d92895000d4de30086deedda877fa0c98212b3fa302aae228fe571d589`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56952b0009add25644c2e3e8d906fe62f02ad94bf58c318c0ce01c25a0bdf99a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `591dd1144bdff293b758c1d20f13f2ce4b7057a3c6773d3e44bbd863f8e98e7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11142f694d502546b41e9e7a2287d13ed9757dec8111974039bc2735256a505c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff50187583bf447756398e39637824e30e83ee5b3823e4796d5f9019c3d863a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63b05e5d19b78c0c9b57f8bf7de8f79de63c54ea4de9f571c15fa7f53df2a4fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88832262ec332f11437b659daff53f7a77f9fcc164110ee33adbd695daa1ec71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1b597a13d6fe33750230372af80979d0a7e5222d63f8814b15024f571ff05bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ee85fc83a3035641ca80bee4dad5b2e8956997480b46902ee7049ac85c3142b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35476c88737369c8756b3f1c499170bcc1b2640127f9c46331162568023b1b8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3fcaefa8a795f97c1651d6ea1584a3c1de11a4c67f022ebbc19059ad0065fdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `675901ad500da3a4a883d62c2c491ca0297c3cefa0f8ba8ccc29a2ef7dec7cfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a9fdb8ae6ca60ca1559ad61c5b98edf4e048c0b5ecea2f3cd01c6b07e08fbe1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70edf71930d29d071165d166b524460db7040c0ad178e564b6bd2e248ba4980c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1e55539156286187a82f51c6f81451b53b241a77acc157b8c347e9d708f9f62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2baed751281a5c8609bc187a8fa6a725e5162d70fe749beb86a382bca3f4642c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
