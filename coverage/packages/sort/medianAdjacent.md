# Independent review of `sort.medianAdjacent`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/PivotHelpers.lean) · [Comparison](../../../difftest/sort/pivot-helpers/check.go)

Evidence SHA-256: `2fa8d8f648e413fe38a712c0ccaf8ebda2cc58a6c4f46e04872e1d6564cd9b33`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c9dc5632e9905d0724c20c8440f2fdd348185f6b67e084c31bcc080568f99b72`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bcea4c2dba59d7e63e6c2c33a6cc6da6ed58b1a93c592da8d70ae8b88153b39d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8c212d432b2e4f3fa17ea6a5f12a618974c4d9b78d67f0a9ad7d80ff75c5e800`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b4bd3785529225a22d5768d01fd04d21038a23336ffdbd24d3d49006407f9a01`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `45aa147c07fda30751d64804a19c349e9e67cb421331b641255b90a2de157a0e`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `796ae52ae8dd814aba8432e5377fb5587c02560d37476241271b0bebe30c1b18`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7025b5bb8027b16cfb1bbb1c88e5de4e44ddc7d677c35a9a975592b23110a9fd`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `88794e0f4b29e435ac62470bd8f8fedaef78f2e8a0371f8f1b4f62f161c73707`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `85bbe9f53c6e0c477dc42ad566c99edace33335b187baa11bea08fbbc8df881c`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `4abbdd1e34e4e54aa761b03cc8aabf7153fac66529475c6471e66787e6b94037`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `8c0637136c81f6c1ef5ed1594ecc640491400b10d0fea6fdfd6ebec3976a37a3`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `2a9fc9ed815c80256b6d54342cbaca6785aca0b10ac4de9270272a592a28c71b`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `98d0358c5f51646136a322ce14438043d85b6250f738f3c4545393db6b269824`.

The source calls the same median network around the central index. Lean uses the left neighbor, center and right neighbor within the recorded range.

Pinned Go 1.27.0 and Lean matched on 240 fixed inputs and 60,000 sampled inputs across seeds 19, 2720, 65539 on darwin/arm64. Eleven fixed traces passed for both Go variants. The unchanged counter, omitted ninther and missing decreasing hint mutants failed 3, 2 and 1 observations respectively.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e38e4eb580160f716edc3ad7116a1b59249fc1ff3189bf93fa787300838574e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07b6a1f315a2dd96af49dcdb4ac9c7faa3dd72a68117d48ba14a690363ad6ec2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66afedae5347fe1e4dab3056950184686d83a05c34905d0bf8ce94dbf6c1bdbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bfb0c2c95caa5ab03ad394e5390e0da4cbd00ecb634f52289ac2f17cac4b9a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59326988c187db6f7570a7d0ff269a36de4973c13c3cf677ce6abbfe5a033378`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `352a05011df8bba9de8e4ed134cb6390ee26984221c84151f0aaddf33d193d5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2b6be195d9f861e27cd93d881657d0ab00505fdab78d76a0493b715afad254e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `849d0589f97ad39f2f8b4f1eab196a150a1f8831b20cfd0bf6b8c674fb8470d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e73dd35c4807cdfef8ac6066243e6f7b45d3fe0b0f585e9fba796dc7f01f190`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7bc0d3e98005f4ca07ab21df7b9eeb611b2fc0d0c839d63d152ced284563cae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be20417cdfcab8dcc2c11c72e0758b810b299fe2a785e2949614926820e7354c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eda4dd264931c4c146b4ec92a85603c96ca28211c34ba1701c7efec9092e0f1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e359ff737aae637da3a7f5bac50a306097d7f6d78b7f872a46dfe4b2116660a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37b1d5816ef625b3e4de5fdb0d7052fbb1210a46f8e6a97269d720a66efb202a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `062541b656557682b24628508613af8fc291aeceb0c4c87ae955201b79c52422`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3a7b5a747411894628f25a448fa671cb9e968f7dbbf319bba39b2f67bfbbbdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23685f831f94375bf52afae1221597956b4da68ee3d24cb8a08341ba51b05f3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8517f70a08d38023094cf4cf23a6802f1724e985db1c6ec1fa61ebfb20918a8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7ab2951a23efb40e957d03e19e3b2c4318808bc6a4565c251dab7136d239730`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3b15c5909738068472039a500581e712577e53e2f7e271898dedbbd553b3f93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1af0cc964eabaca4786b073447a7267d4a9cecc7a137706d9d85746ee363caf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f394ffdb9ac0da7622742a4b2f97c7f40ae86253d78743e52c6d3d3b48fffbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59ea4d77012802d49a253cffc2a6a5cb2f810d63c89bf39cc1450ea4d833bd18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5df78558874a2e62046f96f3277bdf9bcc457d581dc1215d6129d3e24465248`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4be03f8bc0ef0f7877e39edad143f683e975451d53ca5c25eac264e4e7dc0ef`.

I read the pinned Go 1.27.0 declaration and checked the model, theorem claims and comparison. The network receives the predecessor, center and successor indices, and updates the counter through the same three comparisons. The Go package overlay invokes the exact private symbol, records the ordered Less arguments, and rejects any call to Len or Swap. The comparison covers both callback implementations with scripted replies, including scripts that need not describe a consistent ordering.

I ran `go run ./difftest/sort/pivot-helpers/review` on darwin/arm64 with Go 1.27.0. Eleven independent literal traces matched both native implementations and compiled Lean. Leaving the swap counter unchanged failed three fixtures, one for each helper that takes a counter. Reusing the median-only path at span 50 failed two fixtures. Dropping the decreasing hint failed one. The author comparison independently enumerates 4,096 complete ninther scripts and samples each helper kind with 60,000 rows. [Reviewer control](../../../difftest/sort/pivot-helpers/review/main.go)

The scope is sequential access with valid index ranges, a non-nil comparator that returns normally, and a valid counter pointer where applicable. Counter wrap is modeled on signed 64-bit Go.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
