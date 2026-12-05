# Independent review of `sort.reverse.Less`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The native evidence checks reflection or reversed dispatch, exact callback order, and propagated panic values within the registered scope.

Evidence SHA-256: `d6dff181f4d4dadcd8d2352b94473a749c98c6042588ec417789ff975a35b57b`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/ComparisonEntrypoints.lean) · [Comparison](../../../difftest/sort/comparison-entrypoints/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8d03150ea38ee4ebb31d82ae8c62d7e3049bc5c1d66b0401c5ff6e506718b5a0`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6de76d0e9749e6ec0f24ccd48f0b190568165ac53c9f465e4d9f9faebf5219db`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d7dc09738b17ba514977032bd2c66b86b696c0688b42b09bda456b1b2b7f32d8`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `50c357abc2977ff70d7f3c9f9ef9efbf086fbc8c50e7805a7966c95a1d3a07b9`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3c98cc7ba1d4e140a3b5ac3d733795d6d30bd05445ca0e905898cfce0e138635`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3fff8bc8e8382fa11ed7ad95c7d5afd7362ef28fabe9dfba9e05777769f0df0f`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7bd7079340dfe7292d7fffcab381b0047ebd4db4de5f420438297d7333023b6d`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `e41dceadb6746bc861a99f52b13a97ca304a91d0e6a68481cc40601226081afb`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `1ed2a9659c0a0b39a09e522a677dc6dc84c58dd6217b45c0089a80da85005905`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c1eeebcdedbcff886b327df043f17b74760f71ce32335d569cb2462da888ec22`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `e1182903a77cbc54cf252c3a036b5d730dba88229d58d9ae5ec03f8d659c4eb1`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `eca494864910732df20380f2f1bbe8777eb78b591579b25c2415b33569c4d38c`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `986680315faeee143d662e275ba222b7252299e7216f6ff00e94244b1e11e128`.

Go reverses the arguments and dispatches once through the embedded interface. The model preserves the result or panic, with the nil-interface failure before a call.

Pinned Go 1.27.0 and Lean matched on 20 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. The shared control matched ten independent observations and rejected three mutant outcomes.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0cb4c4c7279dd6dd8f708aa018664e3dda1c13b015339b419a4c18a787f16a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4c8eef5e60a9320e6fee39771043b2d87109601b5b99cb6ed3cc3277e766df9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `285a492be75d7a265c9618db856eb582164c2200bff5587fde5104a1248c6bb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dae01f1d1dbd9eaca8e3c93c12bd0925daed9cf2e5b9554b26c82062b7a9811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01986e57847dd9c58800cdea01b3f85d8773ecda4ac907f4f850382dbecc5995`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4df345b8cb8e961d4a19fa0cc7f4a2c3ccfdc5227d6cb86b4dccea5c34184242`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c61714451c80e470378787206e89675d6286003460571296c210d7eaec889250`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8b68a7abfe17189089565c5ce82a2037b91f25fb93095ac60caef070f064320`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60c4452a63a46c08a1f87fb4ea673bb23393a2ad81428d347d1157ea7b5a85d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d11111125ab11eb554bacc99da7e09f1646b6dd7a6d73a7ef2846a5c0291676`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8de3b4f1b80fd378632466d44db29529a23542b225b658d43588453dc9b54860`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `730cd50f69ee720756b2c45fb75cf9ec165a1c0a0572ef1937e186f24833621d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52ac36bdbd902f3d886df6e357b412c357d920d40f54fcd9f63ebe6d3dd94075`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8b70d00e5c4e5331420155fe57d06ae22c2b471bd4fa4231d8dd88e2c1ba0ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c5369d8fd21b81cdef3cce9cc225b72362c503cfc03eda5b6865181980fb79a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e0da51afb11025cd3583d08243f1a71d407a59a26505436bc405dc4cd25216d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a2a60ed34ca7a899d6610edae19abd2f5045876c36286e2399dfd6715e011bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a51de0aaa5cafd12d158bca11d4e0cc71e9fdbcef56aaa8d4af14f37a33e968b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1400728db0d69964fba520c5fbbd0c2463912587928d74e4a1353605a550da0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41246dcbf00fbbf1959305a9934881cbd2a514436724f65f8a8b56921fa9f54b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5567638ea03a3f1bdb2487cdb20708d6f787a89fc531d6c9c98c7e799c3a3f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `738f6c0b24eebac1280cc92a094d4b76fb599b5e57cb7b5e2d7d0ffd9cf25eac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40d7ec75da21b0f6b3f9622eec57ef0e5462fe61e255cd939b4a5139ad772611`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ad4334287a58316f19ab464851c977303cc3ba291d88c5f740a51cf0d2d5bab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33847ef7a7fe69761701868a55796d2a9c2d482874aee89e8e8df533602b8de3`.

I checked the pinned Go 1.27.0 declaration against the named Lean model and same-package native comparison. The wrapper calls the embedded Less exactly once with the arguments exchanged and returns the callback result. A callback panic preserves its payload, and a nil embedded interface panics without invoking a callback.

I ran `go run ./difftest/sort/comparison-entrypoints/review` on darwin/arm64. Ten independent exact traces matched compiled Lean and pinned Go. The witnesses rejected scanning forward, excluding arrays, and calling the original comparator in forward operand order. The author comparison passed 20 fixed cases and 60,000 seeded cases (17, 2718 and 65537) for this declaration. [Reviewer control](../../../difftest/sort/comparison-entrypoints/review/main.go)

The domain covers the modeled reflected lengths and indexed comparator outcomes. Concurrent collection changes are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 20 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/ComparisonEntrypoints.lean) · [Comparison](../../../difftest/sort/comparison-entrypoints/check.go) · [Control](../../../difftest/sort/comparison-entrypoints/review/main.go)

The theorem records the reversed call and nil-dispatch case. Lean records panic as a category and the Go comparison checks payload identity.

Previous evidence SHA-256 `b4b990d2d3a27e4e546fc657ed57ef208e6a446d8f4f9266b3a3727929d95bbe`.

Previous evidence digest `987dac634cd0b3ff25dac28cfdd0170690ecd4ddde46e80a4827fa741e27a6c4`.
