# Independent review of `cmd/compile/internal/abi.ABIParamResultInfo.OutParam`

**Verdict: FAITHFUL**

Reviewed author commit `e048ff1` against pinned Go 1.27.0. The index-zero control selects the first outgoing assignment. A later case verifies the second pointer even when its offset duplicates the first.

Pinned Go and Lean agreed on 60,600 cases using seeds 17, 2718 and 65537. Four independent fixtures rejected seven incorrect observations. The native comparison preserves the stored slice's capacity, nilness and backing identity, and uses valid indices and stack-assigned offsets. Compiler frame construction, fatal paths and bounds panics are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/abi/assignment-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/abi/assignment-metadata/review`.

Evidence SHA-256: `5c3c79389054c1b96a79d747d4a6ae6339803055c9b40251d72bf9a8073a18a4`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c0d82df8e89dfb7cb438f880ccf0aa4084810360e2248ce24fbcf364d05ce9b3`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a455a093699fa50eab503d37fd5141d527a75d6ee1bf0b1e243bbef3ab1ec209`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f8fe9a5289b4b07ce0a02c2ac78fd1d29b7cda525bdc871ebbead9ea4b992130`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5587db5642d3f7cff4564724f43fd7882e87a89a13e5ed1db338c45a3d167fcc`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `88e01b0930d7eb8689d84d6906d20aea7d104be826e4f15416b3f4bfe26706d4`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ba2fc89c51828badfc61c60f93bce2def2e8bd2fc661dd04c4d0b17872c3447e`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `03fa3771441ad5065512cf2d6dac2777e6104f33a53ab795825e3d20b843910a`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d32f20b896d5f0623f2c5d990f89f96e6944204ae26f98dca5f376c7cf9d965f`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `38bee60d4226a10e2e6008f5a00163f23a1c399e0a62aacd27cdc1ab8d3973dd`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `f13b4e8ebdc6c02d2af0547dc05bd1d4a30144f2056c8cbaa58b71896fc36d1f`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `936fafd51b4707e91e0db0149ae9606f7803c1baf259e30221444ced8389efe4`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `6cb665d9f308df3b1931591059edcc640eb4871c4079ab7e3198a0d5413cbf9b`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `0c2f27097ac6ccf4ecb3058f989422542faaad9ba32d85522681fb2c047aba09`.

For a valid index Go returns the address of the stored outgoing element. The Lean offset selection and native pointer assertion distinguish returning the wrong element or a copy.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 600 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 4 fixed inputs and rejected 7 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04ff395e26bb389ca9b6537e1bbd01a8791262d14f2f3d0735f0729a421a02aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d586d3dae566270ceb17866dc89084673a475be0eec90faf97c173ecc12359a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `904e8ff93785dbf59cfaff4d46bd80c35bc6dc3bfa4e9b2fd2cabcb31300ca3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa71addd6521c49fc68f97ae70297531c9e947ac1240fd0bde426e0d1e413319`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `271d9c27fd6577ab2e083ce9ab5a98e6ae9a97fa6eaa7c5db596a3cba050ab06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f7bd480f505af1d58b342a7b2e9f7a848c3fb7526af8b1b66bab1124d9e0f68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb1b3dc5cf6a5fb0d5cd4886f9c0386f1a24441e10529bb694dfaa4b912554cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63681baa15c704b5c91a40d73332b8bd407021752d0e6c7b23832bc50671996d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b057234818aeeda4d23d46a0ec2c1cf026bede3425e91174f9423224c4733342`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bd12cf6006dc9e625874aefd32da494dede5f1ce345910e0dc5f396cba66492`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `956a93e74c77c913d09f077ce106b569cdae8fb080eb4a52b1eb46dd6e1be2d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac075538ea19cee4a7b5cc18498d073ffc54e6d2514362dfef69f70531c08ecf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e1ab861d0b7337eb82466c0489b0b97db47e159aa68d0e61946a326db00561f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e475f2ea03ca28de074a29079b4f47140d7d935060e35a38c66f5b632b43cd4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `142868c2fdb370753fe0409b8923a1a14eab5c06cc97a2b4797c6ec00ea0d18e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faf4d73391b3dfc2c8c3211c1bcc3e7031fd19ca5df2c97bd347fef2c5a62658`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e11522936a5d0226e4a007699aed47c53d0c0ed669dac2c434c5ccd4cb76c09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4edd8c1dae9e236e7025777a0e4caf1b175f90be36f8b8b0502df200ceb2a43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e5211ac16d0d44821f5c205fd52c76dffb76604f6befecad557ae2825047314`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `556278da8fdcfadc84961522298be62466df2ae7663cd9f832b74f1022e6def7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a540f4df6c6710356860078cb777ada0a048265ddfd4eb05f07a0a81d5abf342`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
