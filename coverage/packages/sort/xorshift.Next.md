# Independent review of `sort.xorshift.Next`

**Verdict: FAITHFUL**

Evidence SHA-256: `ebf1c2e2c034c8e1ce6715705a277bf663eeeb7369c342d648408feaa8cbe127`

## Independent proof revalidation

The universal theorem proves that the stored and returned results both match the finite-word arithmetic recurrence. The independent reviewer replaced the logical shift with an arithmetic shift. The old zero and one examples still passed and the new proof failed. The native comparison passed 60,130 profiles with seeds `17`, `2718`, and `65537`.

## Prior review history

Previous verdict was HOLLOW.

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The registered theorems prove outcomes only for zero and one. They do not prove the claimed three-step transition for arbitrary 64-bit state, including equality of the returned and stored values. The native comparison exercises the general transition and passed; the missing universal theorem is the review gap.

Previous evidence digest `9edfd3de3a98ebb0cbed7670b53a9f7d6f690ab676da25d54faa10ca36f2e0c6`.

Previous verdict **FAITHFUL**.

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/BreakPatterns.lean) · [Comparison](../../../difftest/sort/break-patterns/check.go)

Previous evidence digest `d77f5d62ed4dbb3599a82d853098e07f96bcf7ab248970e961f93b916ed8cb16`.

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0dea054c44df09e18f6fd96ed16cc401db166cc30631a40e730237c69dbd0de0`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0ec049962a325594ef035f4bb8e76e9f6342240ae5066e94cfd168a9d9051425`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `93a6b14505942ec71f9b46a6fb8dbb915264c166d738037609d0a3b0b4114541`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3ee04db9637a0926a17cef2b338e76d8aa31c60e9ed5f728edc6cb20fd1b565a`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `234e9502989d81dbce9ca4ad19f9ee452f2bcee1b2a7ad36e4b270e92c3e90a6`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3c28f774926bd7e121966a695021e53502256978f29c4d952d376cf910de7521`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0a43dad3cc225b0b5938fbf7012f16faaf58975591c6454535ee16bf562cecfc`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3015c43574c5c3739fd4d75acd6c5b0fe4b3c52941c1fdf0d41915ab5a9f3ec9`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `963c9cd0a3c2008aa33e8f58cbeb8b56040739db1d936facb8b82c0211fa4087`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `b6de8a08415ef3d194224e4cd1c98caf326b71724bbb3bad539f10a598a6ac84`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `af29a8a4e69e406bfc692b63072d392ca24dc40777aa0afc255cbabe40fcaaf5`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `5eb28f00d1a8567514e557690fdae53037eadcf30e1381922c1f35cf55a776d3`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `be76d932a434679f54b09a908de99ef265ac080ee829b66997e601642b5159e6`.

Each source xor shift consumes the previous update. The Lean 64-bit word operations reproduce the left-13, right-7, left-17 sequence and the stored result.

Pinned Go 1.27.0 and Lean matched on 130 fixed inputs and 60,000 sampled inputs across seeds 17, 2718, 65537 on darwin/arm64. Thirteen reviewer cases passed and six mutation witnesses were rejected.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a528d97a6a484943d237aea95d0189cc288b46b9dd923a77f0100ce5a94cf48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7463897c97a236f0f8659a77d05a67330bf45605044ba9d8b164f096411bd3ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3be0e87cd70e793387219f491c86c89c1af96810a657a0caecf5f1770a1b5c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1ddb7c7d59849527ccbc9f0774a846d9e56b056c9272b14a3efb8ea0a8a95e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `717416aad920732dce12446d1117937a1638bc42bdc73f578b3c01ad7a695d39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afcc76eed0744549cdd197a3cbc6951a190bd8f226498c85341025820eb168dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86885454297f122759b3eb4d2abf6a5f6cc91b518fbc275083890b9984933af8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `244a679c57d01db17be3113d29ccd02f74a4ed467e4cbc89efc36b50ea742d57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06e3acc5a02d883f1c953215290802ec1027ca51158ea2af79afd9a062bb3abb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a71512fd9817c6de520d460fb78142bfe7cabd1d3269e3ee0fa8158e3cdcbab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49761c9d637f0137582ac248d8856e42e96e75feb0456d95fa449c66b4bbcf9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa995b21edf0eff9255604f2f4d8f66d642c553a6ae9790478b3b00ad429997a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `624c93c7ddb13c75a7dddf4b224fd9ff2a5cceb2bc47aad7dc9effc11782bf29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca2f17ee89f6efd8943c633b217db415b787087bd741b098e301add21ae8ef6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d63ebbc1439fb1f8abb0a89c15bf4f4e93ecb059e73e9862eaca224ca2f04876`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcc40a4c9d54a683af2eecc151384b8a9479e7d5160e239ef3c110042b8103ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `686577e600bfddba59868296a7ce15b902881e51b95ffd65cf992262a984fd7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa4a062002a91cf89c18630b8d0f9378c65f16483d7402ecc354afc4aae25fa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db0875651c381a3530e4f55300d4c2348070608bce06ac1a2294ee86b282a549`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e69bd030e4547c1dfd79f30713114034c4f4fb6929ed5529ffd9422a1ea7ff68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b51ed0f692b2fb9a102a35a9ac800e9d9d665591788b47db32a4535901453ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a6b9bf88bdd949f69d92035f2173f03bc08665f57995fdbbd1ad1887dc315a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6659eee861dd326b2565abae4eda0ce9622c01396685dc08a4ce95f8f1c1b5da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9063c3374bb78a7e90bf5b0f9b71e125ef62eaa08c763e41cb3376c6a8c8c7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2193d480da0fbe6063a4f689b270776a421637a751d24ceb10d3e1f0af2334bf`.

I inspected the pinned Go 1.27.0 implementation and checked the Lean model against its arithmetic and callback trace. The left, right and left xor shifts update the state in that order and return the final state. Starting at one, omitting the third shift produces 8257 in place of 1082269761.

I ran `go run ./difftest/sort/break-patterns/review` on darwin/arm64. Thirteen independent cases matched compiled Lean and the exact pinned Go declarations. Six mutation witnesses failed as expected. The author comparison matched 130 boundaries and 60,000 samples at seeds 17, 2718 and 65537 for this symbol. [Reviewer control](../../../difftest/sort/break-patterns/review/main.go)

The modeled ranges are ordered and nonnegative. Callback panics and a nil RNG receiver are outside scope. Native 32-bit execution remains unverified.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
