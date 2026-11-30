# Independent review of `cmd/compile/internal/abi.ABIParamResultInfo.SpillAreaSize`

**Verdict: FAITHFUL**

Reviewed author commit `43af242` against pinned Go 1.27.0. A distinct offset and size detect confusing the two stored spill fields. The scoped Lean equation passed the kernel axiom audit.

Pinned Go and Lean agree on 1,620 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Three independent literal fixtures reject fifteen incorrect observations across the twelve declarations. The scope covers initialized and bounded metadata, assigned offsets and the registered alignments.

Run the [reviewer control](../../../../../../difftest/cmd/compile/abi-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/abi-metadata/review`.
Evidence SHA-256: `16f4b8bcd0f12d1372afe70720ce8ddb6675b558f22a5b3c626899055e855007`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6bddc477b31fd3baa3f7d31f9ddca1af9589bce656b53fd34890199d9d22e286`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `055e6a6487d4ed26f31e38d3577127182df1bd89ecf51920b386ca7611886f97`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d96880eb879734c12a9eccc8ce43186d88cad7f71b96fa8c47bb827580789997`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e5b49bc33c23f7c7561489c26420c7dc3d00159528784d3585d8c570018ac965`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7255a63b55bed29f79e98cab5c1b884750e4d119c4b2f4f237f9aa6a1d6088db`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `50ab665e392c679d2a10416d9d21c688805777b229c20f5f8ac6311eb04a70aa`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b449d2c00bd149d9b1070c89e6160cc8c01e79903febeba11665cca943842d05`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `361612182d7b3065f1857494382d7009654e2c7d6f951dbd313c5dc563b4ff22`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `c31cfb8d08040305fe092c9cee9133cd9c435644f6928dfa52cb9ab7adb13251`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `38c2a35f5e9200412d8fd39249cc15cd76dffbd1f592559028088bdfb270f963`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `45cf019b23539fc6bb20af680818dd643e91fcc08e8757840ad204d1cea34aa7`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `303ea4d1b73995a0d09e8415e9c5203f0fd1af0beae95efa54f9f7c925915f3d`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `6ce3387aba212b875c88a9b8f150101cae0bf10daf505646d05beea2c4be6ef0`.

The accessor returns the stored size independent of the spill area displacement.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 1,620 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed inputs and rejected 15 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6236e497669e22edc04a78774efe9d0b674ed7cee96f03f06a9138c0ab948f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `663a64593ca4734caafa17f28c0ce53315d972bc29acd3039206808f71800516`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a83386aa510b6e1c5eb28364babc2511829102fb658e0b90e661f61fd850925`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49a6213fcce796937b109990376f676506d85c0a480c0e1c8aec15855b76989c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c956e636815b7b697a6b95cbc662910d27095c44736ea28e45200dc59c58476e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9552b9c1b2504dd4877c351cbe38139cd6e97f8573ca053f295385a0616bbe75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a68ea30f56515e0d5f558a1b550a20f4935716ff2755457b10883e8de6ec036`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad112b9458bffb032c5dbd7a0a76c4338be46052f340a421989b1e10f752d4ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01aa468b428feed0e06241770d41572276d40ea90c12a83936aa2d26b60957db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fece163c73499f3ab140f156fd3c57ae9b989bd6a09af4a3f7f9876451b0dc99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40b13564fd2c9ed1c13388ca2b92821fe58744eb91c735fc1d22a7959ec84e19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `136a1fc4d531d5605334ead6f199468ec6849d4f932aaf9806dcd0ee6b75e87a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `961c8e5388a7d683a207be055ff9d1d56d8643330e0a149d11e06329669db0f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8030311a473c028198887d5062234f55a3432a95601a5efd499854331a3ab63a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14d2ffe3145cf23b8c4bf15a4de269a06c5011ed13595310a482d90c59512757`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `636a6f53f6166667942624d422d857895efed45c48a0272245bdf29ec2c5faee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18b0de72105998c0889e6bd9fcd0d8ff161b235a335c02f904854e52c7363a5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b028a10a95274d15d12a358da45c01f9c1068aca84bd7e43063c62e0c3a7bf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8bdd665addec6df772859083bae5c2a1a2a53e7af445cd20eaa68c6044a9115`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c943129e04e2a167fbe7727e613c1422f3f884eabdb9f936ad4d70904ff417fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61625729f4a5da56faead7744e1b4093644af354328eea8569bd0ebb77485cf9`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
