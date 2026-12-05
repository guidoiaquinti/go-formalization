# Independent review of `sort.partitionEqual`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Partition.lean) · [Comparison](../../../difftest/sort/partition/check.go)

Evidence SHA-256: `37cffb9ac372cf48a8b255a175dd6ad3c4e26bc51271ea901d3adf9ff88a8749`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `98ac94330d9cbd26c8d4a2c9706c50e0ce30d077dcba36f556bbbbbc1f320e22`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `24a4bc63a5f2da6fa0609f5787ad478182ca45bcfa87ba77b13e231739cdb89b`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5addf1dd7208897c8a02a4e8685708df9cc450951b5024cac2446ad16991d23e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `57fd33e95280a3902aa9bd68458f1c132e966bb204ae8bade95eaf3de94cfd5b`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2aede69b43cf4f7896ba269f2e2e43f10980f0f72fcd3564e85357ff15c15fb8`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `851f4351611b955c0e5cc18d41d824a3124b11bddcd9682a6f299a9d3ea4d62d`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `6741797eaa85ce09a3136e050383f1688ef334f9fd0d3a35261328318f1903d4`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a6d4ad00c549b23640b36b7f6030b139130ab26be35e8d5375476a464c3cfa14`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `eddf39a431db686ebad06c43879e386dda3cbb20f34a8731b2ee54072a3ea6d3`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `adfd926be6ab05a4d7fd1b42808d30627f175cab8e99586e5fd172ec0f3b6699`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `35a6162d0d4086d1da10d3511953f9dfe8540ca4f6add57ff33ab1c120d5ebc7`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `6b14df6b8bbd0d4df6837d150d517cd3d162e6d48633d755e7de76111b201583`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `9d7185518fa6cd1da232a4535059c13c8ca14859f3700ff063fbfe0d77fcee7d`.

With no smaller inputs, the source scans through equal values at the front and larger values at the back. Lean follows the comparator and exchange sequence and stops after the equal prefix.

Pinned Go 1.27.0 and Lean matched on 6,272 fixed inputs and 60,000 sampled inputs across seeds 17, 2718, 65537 on darwin/arm64. Ten fixed native and Lean traces passed, with six mutation witnesses across both variants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `971a51e8a64242853dd16baa4e5d29f4ab7d0b4a08d600da5038b4b17e26048b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bfc91e0b2be1dfbc0c6eb34d69c1fd958804974f1e6b264753dfaa983c51a80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6137b95aedd8ca91f3e12cb4a0aeec4025318471c18d8eb541bdb53e41d0bda5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06fc6599748fb647edc8fb5c022c1f94ce380b16197649a9b82bb5cdadefc38b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26da238164da95d94b76f2331657c806a26b2f6b61c3f4f70ef4d577ec2714f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a8131f22d24fc0c10b90907b0d92e65fc09a7df2f3b27db4623af7cbe6959a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2575800ff25b848a424dde68fe7740c936eb867b466ffdb5f39583b9f0ac4571`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db028442ea7a90401e4f75e27587156be1da5b027181db2b37ea5feca321132c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38e7f9d4df51fe1b5c7f4bca7e3d3c1a7e3b013a8b755e952e4bc8c414593eb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55348f8449abd0de28e7c753afeddaa914ab0fc48bb1323d4c70f2e9543b8472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b3ca2e90d4b778cf0ce91884859ee87eca43ce4e806983079aa505e1fa1e32f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e8e6516e97852341a38f5a615b940fc26dd7abbd8f3ff72fbe8c04c4ed69fc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ea23d3ef6b08b7d72cf7b4ac20bac8ba0a378d78e2230ae41752d0107606b4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b95d3c3938648a8b4d0cb28d34ae5fbe56ca0bb8e9f6d96b2a99094824a0b901`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `482de21512e263316accd5e60f66258dd70ef01fd25750a31e81a38c80ab0578`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eee3b2594ef74454f245309b68059aba2ec2f68e4f6223530c1a347cdd403fdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0352e801d555194e61d2b01b41e4264dce81f3511bbe50d7cb472a336bfbda8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce8c5056fb7f6872fc6ec91c7551e420782b1854a71de0a62dea4bebb8232418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bb952fd9a751e23b37d7b0c98b4ac52927be85ce24ae703eb90a9913f5bed91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d5cac875f16fa7bb942dafa134fec4b9f1b64df66e02e16d1a6851ba194bc25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0db48e269dd5014097e05f37cd40ed38fa87542358b8638369ece5048b9c1329`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ec96934993fc84a893ba638e5c6bc502ee54858143bde01992a43d788281468`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17441dd1ded7017e345f32045985cebdaad822d1c33a1db5b27931e06350ecc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `298be84f0aab17f55db13087cda5183083c986fa9e15049d7467efb5e42ab1f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8e8e6dce32f8543869628b2b130074dcf390d45ebb411e4f9578b6c9173e63c`.

I traced the exact pinned Go 1.27.0 declaration alongside the Lean model and compared the test hypotheses with the source. The source expects a minimum-valued pivot. It moves equal elements ahead of greater elements via inward scans and returns the first greater index. An all-equal range returns the exclusive end while preserving the interior order.

I ran `go run ./difftest/sort/partition/review` on darwin/arm64. Ten independent literal traces matched native Go and compiled Lean. The witnesses reject an always-true partition flag, an omitted singleton self-swap, and an off-by-one equal boundary across both callback variants. The author compared 6,272 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 for this declaration. [Reviewer control](../../../difftest/sort/partition/review/main.go)

The tested domain is a nonempty in-bounds range and a valid pivot. Less and Swap operate on signed integer array elements and return normally. A minimum-valued pivot is required for partitionEqual.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
