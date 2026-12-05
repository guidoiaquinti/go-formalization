# Independent review of `encoding/binary.PutVarint`

**Verdict: FAITHFUL**

## Current revalidation

The model writes the transformed signed digits in source order. The short-view controls check the exact prefix present before the panic. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `0e764511f5fee08304137363f7423218c83485b696480157454f949c2a1766f9`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `c007af2e8f7378909fd71f1cbf032bd7efbfe5f13b2a6dee2805fc98b8fef407`.


## Earlier revalidation

The independent review checked the exact general payload and prefix or backing equations against Go. The pinned comparison passed 1,070 boundary and 60,000 seeded cases, and the reviewer control passed. Go 1.27.0 darwin/arm64. Sampled seeds were 17, 2718, and 65537.

Previous evidence digest `08c2ac4bf71c74fe2d2930e7dc0484f5c5a624f653c6d1ba91f269923117d73f`.


## Pinned replay

The full `encoding/binary` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Encoding/Binary/VarintPut.lean) · [Comparison](../../../../difftest/encoding/binary/varint-put/check.go)

Previous evidence digest `d7be46f7fa18323737e0e6d4401fcc1e19387ed3882d948ba7aaf4ed2959ff23`.

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ac63e87f58e114df2a262ba928ac2907a92598a426d8a336868f2ccdd1b5c36f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0533d6009e61fbe512a00838e53b0c0b97022c580deae87a8c38bf9709a22566`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9fd38a50d3e930bb67dd213bb063ec19ff6663c990e7b917f8c27070094847ec`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a9786c5866c84fa9e63eea08fccd44fdc851bf64d4f4fc5b33d7e0c2ec566ed8`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bbe647a058eb1e37eb613f7c7cfbfeb95ed84f1d49980f0a4fe6b455c2e20c71`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0760af5ccbd7a8dc5d2664bf170bc37e5a4e3267e5b1b0d8d2e054f8a3f10958`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0f02b3efa1ea007c488e7a83c93635ef25232efc1332fefd983670436a33bf15`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0ccc8762d2bd34a359bdbb9a27733c69e32ddf26f0eaec5ad0602a62aa254d95`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `7b2c92e40e67352c29eb17903fbefa49a4f0ff47c056e0fe7278d189ff5709a7`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `72bf3d31b006230f2f413654efe75a4dd9f26be22d857a161be8da3a47c29eff`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `279ca3b12a46722579f6a78260879444d9edcd0848bafa12ee9a74fc2b1e73a0`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `0d325b6e0d85113ce422e8c1336e18d8e7e3e776c5c7c35974083e8f3962c3b7`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `9b30eb56b1fc7ea1d8c740026d09207d27b95b3c0f1a93c4f44a98299ca7df77`.

Pinned Go indexes the visible slice for each successive byte. The Lean model captures its completed prefix before a bounds panic and its exact length on success. All nine reviewer fixtures passed. Prechecking the entire size failed six unsigned and five signed fixtures. Using the unsigned value in the signed wrapper failed four, and using capacity as the write bound failed six. The signed model follows the fixed-width shift and complements it for negative inputs, as in Go.

The independent bit-position oracle, pinned Go 1.27.0 and Lean agreed on 1,070 boundary cases and 60,000 sampled cases across seeds 17, 2718 and 65537 on darwin/arm64.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c71a09196460dc6d7a5e31f93645318e95e5c470641450a91bb1d073e80c201`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7371452579afdb16b019fe9579e11eab63bd76e89df35d8088cf667bf2e52e61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1950f7b2bf1ed48f9a3003d51a434b01024b72991f1483298ca34b1b658714dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `946dadf9a67e523f3403e23156b64dca6d7226be6ffada5fe5ef044fb0b2e6a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3724f882819cefdd4f1592c4da52c4055a660b940f3758afe714f76895f5ac9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d9a6695872c32f8b27284b92bd628a2a73591bf2b72c4fa6f967c30ccef2e98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18c6b4229971b30f2c6079df151f0720405eac3c5f793efabe6754259b5e859a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be3669f6d3b78ce0c600a4843e55fdb507720c75055e43b87ca9bf62080bf7a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54b57512ff43abfec6ba4cc8c198c6eb610fde843b4b9657bc85782a27b6d84b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f11068aabc8a0bf8626dc0cc89d076c71c39a8453694062c454ef41f2fed39b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54c0da6f7910546e10b291b9046e0ba471e8c64d4668c21f2d43908ba85419fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cf33f5841e02f3774bbc586f547159b801913fe41a03258cd18db3e07c9c4b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `beefe9d4185235a583a5f1666cc7b61d882005a37f8dbe0e69b5f8f9cac8b57a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `866f38da33920d5f44e6628b265aecd145603184bb252b1f24aa0b884dca6270`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fd4b27aa4c80fddf920e6895ce382e4c30ca8482e6d2a2bf1547e709ae76938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3e2ba769665d881e751a8b5f370a1d9dfcfb8fa559447d9c3b2dda97ba33779`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c38423e7fb72fa299e672ae56db37f8bc5de6a12d8f719863391e1fcf8b252e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1a102ee64ff14fc3a6f5f21f22fa57fcb5474d7454789ff93060647fd9e0b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e4f1c9fb01b4d25f5cec3b9198f8a734c9dfe9d7fead9548479d01a110ccb3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52a8194f234a92f7a9502f270da94fa59ec09f5c32a2045044a0eb62f92e1107`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0af3c37a200f805e68ea96bd6b652c9f7fa788da98ec8caac0c189734609b04a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b36594036fc6056279e1cdd3d441fdfa2038a95c427faebff298303505209bbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a5cd267d66503d0e774258d4516d66ee8d2a3f8bb74dce1ff26120df4a5ce40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3ebe927bb018f36352ccbf57f6ec3144f29a7be7149938d09655a8d3c0c8e75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fe71bd6177212e208ec6b501ab57573b1671ab92aa18ffa140f2c7f7aa0da67`.

I traced Go 1.27.0 `src/encoding/binary/varint.go`. The writer stores one encoded byte at a time. A short destination raises the index-bounds panic after the writes that fit, while prefix and suffix sentinels stay unchanged. The model's payload and write prefix preserve these observations. The signed wrapper folds the sign before entering the same unsigned writer.

The author passed 1,070 boundaries and 60,000 seeded inputs using 17, 2718 and 65537. Nine independent pinned darwin/arm64 and Lean fixtures passed, covering zero writable length, positive 63/64, negative -64/-65, machine extrema, capacity beyond the visible slice, and two completed writes before a panic. A length check before the first write would fail 5 fixtures for this method. Omitting the signed complement failed four cases, including the negative boundary values.

The comparison observes the index-bounds panic class and exact modified bytes. Exact error text, instruction layout and other unexecuted platforms are outside this review.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
