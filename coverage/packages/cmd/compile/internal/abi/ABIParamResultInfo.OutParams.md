# Independent review of `cmd/compile/internal/abi.ABIParamResultInfo.OutParams`

**Verdict: FAITHFUL**

Reviewed author commit `e048ff1` against pinned Go 1.27.0. The nil-incoming fixture still returns the separate nonnil outgoing slice with capacity three.

Pinned Go and Lean agreed on 60,600 cases using seeds 17, 2718 and 65537. Four independent fixtures rejected seven incorrect observations. The native comparison preserves the stored slice's capacity, nilness and backing identity, and uses valid indices and stack-assigned offsets. Compiler frame construction, fatal paths and bounds panics are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/abi/assignment-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/abi/assignment-metadata/review`.

Evidence SHA-256: `1adafc2ff95235b33ed1f98e2f4418b5888931bf84966aa91692e6f2468b5dab`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b85cb54a30685fff6cbbc7295fa357611b07ee319c2ba15e00cf559cc8e367e9`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0ed70f6750453e13bfda55cd54655df099705471821f9d81ca1aae3f8355203d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e0199768cc1ce4074622fbdd60c1806dd77d701bdc35bc42da135d62b5653e56`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7c76145f5437e688fe103ec2d524e1a51dadb99f3507f08d0baccd83cb4e93ed`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `feceede264ee7a9abf699ee6ad45227b2e2e0d16e1ab39ed583af4bc80ffa800`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `084d8dcf5b7e01ad85ecc8cab4cc14ce945fc3bcd887423e1d2adfcb223720cf`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `dc2a7202bcff1a3feb8b94f52ffb481ff8968986bb31c1cfe5699aae8d2fdfa4`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d76f919011869490a62c835050d105ded86d3f8b33d14229ac46664b1ef63fe4`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `57a12556dc2af781122b388c5468de68d915b708a692e76053d174d90006e041`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `be6308f48db1484811e24ed3ef51ed6829019b23bbd067975714eeaf1d8f69af`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `d26e42e02c91d664eddc0b3dd8490eb3d871e1905e673c00a1f937486dae63f0`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `7857fadd468baa82e990c15fe5a5a911b5f384b80d610da5ab6216aa8ae66e97`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `fe5f7f82aa21ce9adfed1f4976b3b3c124cbf12fba920b099cb09be0aef1e2e7`.

The native accessor returns the stored outgoing slice descriptor, preserving its metadata and backing view.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 600 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 4 fixed inputs and rejected 7 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5006f4ed7f317b727b60181c4a6ba9c8f9424e9b0b2f82fa6cc94cfd4ea16182`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bb49e8dfd30b3c5163c6bb6ea720df40b13f7f45c2eb909e7d50904f8b23f6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49a12d8d24c55fcc5400971a57f0a19c4f63b38e29a3be7a2260215ec2fde738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69a24210dd4f7072567d897f9518e46abde0edf79e7839b8ea9bcf95dc4a0b0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87575da99d336fb39d20369a4a900ef8734d0a283a655d3713e49e9cdc657b5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3605fa7cf76f2da540a70e0f665821d9292737a54914d66147f6549d8cf775be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bec0f15fdf9d66c3346dc406114e928ee4213a41d94a171f2a07fdf2fe84e11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5e22d0f0be7363f672c8df7cf817eb3d8efb1de55f372469d8e568c486492a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbf491ae46a62fc39b81ef0f5a32275642af5229af6af59a75c3d7fc4dd8bd5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8863d79a0ef7c1d5e7b780fecf0f3a21bca4ebd9cdc12a70694800ce442f2e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4ab42281eb9be3e8799d727f428c54763f8bb3366737d6c16630cb088e5ead3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `663f1e7ac6eca4ed9d7a864180c13a8fe53fd5590281e882923456644eda70f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `095c9a6a9f019184d73a2f6be7785706eafc64dbc3ad2b48f90382cf3f56e14e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0554ec677261cf37aa5f2466e5e607d95ff20fe1bd4dffaf9a4683de414f87f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d01343891722095c48d6ac90747e21470f131ae1945e1a7397a9f7f219fc0eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e1cebcc5d91881268ec92fe9e03fea158fd1ef5b10c8e5849de3a887672186e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbe7bf07eb589e8249535261806adcf2a517a1d38594d3c58fc3ced6b6653627`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5884658f727bd6fab645c647149cb97d7d9e45abc35a1c349d3d8b181b369d30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae6f3aa1b2cd6de73b02a21465554f7b5154213348e0e87337e3c2d598d3c09c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f0addb3e59dc8f6df93f904adabf194b7fbc88f686d2900452246fe9429a8c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66c8704720c2dab30ede3ce54483c6eefec6ff52ebf814c1e5d13ee5444260e6`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
