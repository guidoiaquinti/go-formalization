# Independent review of `sort.swapRange`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/RangeMoves.lean) · [Comparison](../../../difftest/sort/range-moves/check.go)

Evidence SHA-256: `73813e854f270dc4ab9975f92de9dc05e7fd27f6c3f8696433a40f8f85da885a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8d42cc9a98fd5f7a9f2926c9ea5cb23190904471ba6f0f102dc0014733854134`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `72f8ea3796fc1aa214e517e5a655bc57d562c6b9e41bec0470971637d02ba0d3`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `827df05100e37c2d333919571961830cf923bc6b5f7bbc4b751183f0fa67ea18`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7c6759ce237c799a73be4e671c8117aca7161fc1f893bde26d2023688f8562ef`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f942c35cbf132da21fcd1de3f02d8089b69cce8d72843a1b272001ad705380f2`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2884243e763b39556f0a0a6b4c44958166f1709981c68fa0032a948052c2db5b`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ec21853371a32a5004d7033acc2b1012ea1d7711f2ec3f383e7ad0918b323d83`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f62926c147f068c0379557564706f8d38afb1391899d42f6cdaf5a12a0f46658`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `87fd64991bd9e1fb4a72ea0fb470e9c31fb9f1f779a28f6b8465ba638bcee3ca`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `4e350747e2cc928967c42b08919e4ae526605159b91f587dab64d269af036905`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `9258e7f0847a8617868e3e9215a1d1db6ca3c85c574c1f386f1894cc1b980410`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `9e8e14bc07203018014d4994a5205c92ff1f2132881897131afd756bf43c5e80`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `190f80213ff7a7faed002a727d1b1d7ae50cc265010b843f021d217237c38a9b`.

The source swaps equal offsets in order. Lean preserves sequential overlap effects rather than treating the operation as a simultaneous exchange.

Pinned Go 1.27.0 and Lean matched on 3,185 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. Six mutations were rejected across 16 fixed trace observations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15b109dad267a0ca774414101dcc00b68f17cc6291b61741b574a070ad4f68f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7360ea063bc24e38510a2ef22bb56a667ba2d4808c9d3cca74288e6eb577783`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73956f7aeb529b559b9ade87472c928e4fe4d66303305932f78ba975892e8158`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e073e196490518395d620936d0a36d1e9ec6723df9210f45e361b6e196379a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9a079ee97ae595e62aeaef3ff74799e2e89ad9f869a23d7a918a1376f90c1af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `098d85e2847127011cb0523b5fdadaf249adf0fe38763737bccf8f4cbf61a1a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ddec5327ea567513861ce1c1ceaa8c9418bf4ecb5a7a3c3858f501646880b5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45c624bbbe219a1aa3e12fc5cb5b1e472f9b90fb3ca4c3fd91d923507b6b85ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e62f6d60de8b3711b68a1214d65eddc4b7a02c5c9f93503a3ef505d505fd5b41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `272e8836cfe4214d9e6c1346d6a10e100a5a45f65af8df8aa131951eb34c99d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79e0dd208d775cbd0e99d12b5e4e1c3819e03642e8c20e459a0fc9811ac0eb70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c6bb0f3ea5b2fc291bba8e5a84f4f045d81ad23068f99abb93ef20411908011`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c671c0bd49c6b183d35078f18068bc14a5bd100b6054148a375ff3d1147f8a56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de057ae57c25f909a5cd1e5bc022dd8ff0a05f73edee75d86f7e90ff1c5845f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a68bc384ddea67d4a0f99420cff702c2f5a5c91f274e159a30f9b3244f8dcb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `254ed608ce498b91a47801eefc181fc12804bde4887ffe891a07e31a636236db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `336d8b70dd7a0d67435f5e935f19f34c184d14678dc51e47e06dc8b06ab21567`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96202a28c76fcbc2b17ae103bf3dabd661eedb937a600a613794ffeb3a1009a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05444191560ef897ddb5c050ff4f9cbe6cb0cc4456d467e736a09d44b1b76299`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84df0bdba1e03dbe8cfd0dd553622ee565a56fb3df2a967924b1308124022084`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90b1ded135896f2922b69d780354fb90ea817c52c4abdcf7a9facf6dd48df28a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7851ac6522fe2e1fbb23af69b4c8e4425b2b40e01329302a5ff859987759c202`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56f5c3ccac1104a1e03c669e66c4e57dcadf033f1111e2a17949c25dd649c840`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b18f5fb917581a62e392d9daaf59b22583d2f8d9cb7a1dbad4a26a6ce0c220c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d88ec461468d9ccee5c9acd55bd2895066e53ec922d40810062c9670809426e5`.

I checked the Go 1.27.0 private implementation against the Lean trace model and the independent permutation oracle. The helper walks ascending offsets and invokes every swap including self-swaps. With overlapping windows it composes sequential transpositions. Reversing the order fails on the overlapping fixture. The native overlay calls the exact declaration, records every Swap, and panics if Len or Less is called.

The author replay passed 3,185 exhaustive geometries through width 12 and 60,000 seeded cases (17, 2718 and 65537) for this declaration. I ran `go run ./difftest/sort/range-moves/review` on darwin/arm64. Sixteen independent literal traces matched native Go and Lean. All six variant-specific mutants were rejected. [Reviewer control](../../../difftest/sort/range-moves/review/main.go)

Scope is valid index geometry with nonpanicking callbacks. Rotation requires two nonempty blocks or the all-empty case. Exactly one empty block is outside the pinned caller domain.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
