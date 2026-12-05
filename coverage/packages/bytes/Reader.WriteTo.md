# Independent review of `bytes.Reader.WriteTo`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/ReaderPosition.lean) · [Comparison](../../../difftest/bytes/reader-position/check.go)

Evidence SHA-256: `86895b0314b374d73f66f56d73f09b8ac04da5aa50d4b3a9448b9da415c6e39b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1075cc04f1139fe153a4cc6799d686f208dca4a46cccb64e320e8ad4eb46a432`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `15d50ea53310b4833d6c69a8daea597f88630348b9c18e9727f5b6ba51a3af78`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9ce187278371d7135b286da145f1b7469123f9163fb00c950034c3078220934a`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f7e7ef3b64056a88ad27eef8c003bf30cf901fab28d108c5991b921abf865f93`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0cc9559ddac5416e2ec1d3286b9bb3b2518020b60096ad98da8c0761605d5df7`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `554d9d8f8961f4ce45cdc782ed74dccdc5715a8f6675b44d2d5311eb46214e87`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0e980fee92d8b1b0e9dd01a4bea659ee43533611379d25cf91761b54c1f53772`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `53d921c319fb0d5bc7d251664c12aa172cd2da315cf2aec2d7e97c5eb3cad130`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `9b6125aff3868d6facb096bc3f4cc00fe751fc2bc19f658b7dd68b7ae25293de`.

I independently replayed 8,403 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. The source, model and registered control matched the integrated evidence. Pinned Go 1.27.0 darwin/arm64 and Lean agreed, and the reviewer control passed. Previous digest `cb30002d3ef32cd1115270f3d2370bfd6bc4bd1a645228110859886f4b3d9f31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bda822e83a529ecd63f059e5ebda397305d706702c75afebcc68db3861d7ad00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dc15bb4af3ae36bfe207e7e57c130167bf6d75956eb83c04951c1cc75e2dbba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f832e78f9be8a8b21ff22a4a3722f859767d9b14a2f1fed2adb1c85913884410`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `561eb1c076af6f7cbfb41aa2b95bebebd9e2d2e518f56f26ef59f4241a2f29f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84b7bb0c932b74a616598d091efb9e543279d0409bcbc83245a34a1e4487340c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `107f3066217fc828807a3443a0c0fd116237a454a86c135d19c4812189ac32b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `374982f9c57c9288cb63ef14dd3e30ae045f35bd9af2ab3919eea4178c81c73d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55b38d6a7e4226d415beebc64c4c65c91018fbc274cde9b8b05aab2a53d4bec0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dee48b0c897ceeec9e29ab448a306f0f08bedd9c783c903450913e9bff801b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `564b08d9a762699de8a34e960480087707a274a7c766b4c35ca4a6cb73c58b58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df1340eb15b12f49ea422921da846a4737e9393d0297aba178d9f971ac2bd195`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f33e49353a31b934b5036814d6b7349aa9735f1fa18d2760c31a8370eb5a9f87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aff74aa3c7868879c57dcb98f730f59f0a4d4c8a5b035716f88e88da1d2bcb2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `343e5a9cbb37520ee51418e1c14c6e1297ac8f58620248037b8689a846a3cb92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `448a046474ec440f11e7d173ae394f74773a242bc4c08fff049e491b3bbb7a3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61ea73bf2e81d93608f316acd0598669eb20678f199c4e947529ffd5d33a6e7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b021396bf9457048b8e0a4c11b5f6f76d3362bbaea7526b8bb68ef21c84f727`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00b64f28d5a0cb1a0903df8dbe1ba88bf0f6563cf38d098ea023961cf6e1f92a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc76ab27ead7b29d193d3928c7bd1c68d4f52707be8439edce9abc0086f440b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2385200a698e8f8d3b3a7e011f1036f40640e492c2e6a8c568c0edef702a4cf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1c2a00ad9f3c2bd8bec0abbcb847bd37ad43287e026a2735cec996176e1f6f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `424466cf50f8cf0827a2a497de99eb1758008aa8239c749d074a7ca6abaad1b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e1c54af1f6a7cab96fd03438eb9a5f075ce1aa427bb1f4662471cca7cdf6bc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29c06495d84ae150e27a055985cb31074a24252d75af3a0a597a937540854844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `326f2f30662db9e9ea4042b6ff1f66ed204321154c3b25cec384c4da77126c95`.

I read the pinned Go 1.27.0 declaration and checked the model and native comparison. The pinned method invalidates the previous rune before dispatch. EOF bypasses the writer. A live reader passes one slice with the original alias and capacity. On return, an overcount panics before updating the cursor, any other count updates it, and a writer error takes precedence over the short-write sentinel. The negative count fixture preserves the signed count and cursor change.

I ran `go run ./difftest/bytes/reader-position/review` on darwin/arm64. Eight independent literal paired traces matched native Go and compiled Lean. The checks rejected retaining the previous rune after an invalid whence, saturating on overflow, substituting short-write for a supplied error, advancing the cursor before rejecting an overcount, and rejecting negative counts. The author comparison matched 8,403 boundaries and 60,000 rows at seeds 17, 2718 and 65537 per declaration. [Reviewer control](../../../difftest/bytes/reader-position/review/main.go)

The input scope is sequential access with a nonnegative initial cursor and legal slice geometry. Reentrant or mutating writer callbacks are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
