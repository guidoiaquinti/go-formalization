# Independent review of `sort.partition_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Partition.lean) · [Comparison](../../../difftest/sort/partition/check.go)

Evidence SHA-256: `6b5faecc97b8d96b300e9112ecfbf3ea9787553ce53ebb1f5dde5ba1b7e39eb3`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7373f8416abb4d26b3d3589ff707846139f0a2d1a5e5dac739404eb76c526a58`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0a4ac0af4dd7c069e9a60c42eb2a1a2e87a1a8b4e8e4a4d9e191d00d06a416ee`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d4e7c6a2c8fead91331b9cfb7cc2b80b3dc9b40cc33fd58910de53bcd40d19f8`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4673e7c36ecc4b377e3a063a448c6471ec50dcd52c1375ef48ca683430535076`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1876fa6cc6a30bac6d5b3ad120c0451c836f8b5723409a2c78c0e370d07bf196`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `11c6e93bfa0b9ffc75d2f2ce24a1e06fa86861e9ca45577af4d75d4463f61be3`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8f7a182b9dc1cccce796a8de86b3a8624781aaa5a4af46a7bd375d2722acd5cb`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ba49c756f37708ef33779a376f71bef923b24e5e47729b07ee9b5944c62b2704`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `702806c15dc0e05a7eeef8deab19390aeedaa7141cb4e5c2e61321ad524b5319`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `1b13eb2e62c5f182d11f8a9951a4cba19b0478d941ec93d06f865d9f9f0663c2`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `71183d7ab29bc65dc7da751c55676260e4abc4dc2d093c2f5ad93f213e58f712`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `f356e3bdaea5d896f1c2512f336b58a8b0bfe711b2ea237bbc0016c2c7ccac7c`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `f727c9875604ca7ef9d30a817838941a1fe250c8c29e494cc35aa28a822e9cc1`.

The pivot is initially moved to the front. The left and right scans compare against it in source order before their interior exchange and final pivot placement. The reported flag records whether the first scans avoided an interior exchange.

Pinned Go 1.27.0 and Lean matched on 10,435 fixed inputs and 60,000 sampled inputs across seeds 17, 2718, 65537 on darwin/arm64. Ten fixed native and Lean traces passed, with six mutation witnesses across both variants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8015c160a00f048f183166eb920170154c0660f92c1d9c29a8c7f3e7904fc271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82d667dab1410d2571a94b56d95f0aa27be519c79cf3bce1f429fef316c1ff9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e62d5d76920757ff3c08394e8fd0f7bbcf11f410c1b2286a78be44e8246b853`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d70c1258231188ccb7779f94ab93eec7974fd812c997a9fa95cf8fc68a1722e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55bc3d7b82834a5068915aa1b1065dcd1c8747c51e2002d6e19c8d9cf74990fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3233bca36e2f6fd39106c3bd9426681dfc9c7ae83a9b77d1e73e4487f6c41999`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57fd3a0f7f4d36ef3cea34987a06a651a40a6894c616362bbc3e1aaae0968049`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `183426cfeb21bf1b0a2890b1c88ca4e59816235dce0fe7e058e52443071ccad9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e19873eddfa4e5b586d90cc5b8fa6bc65dc67d30503dfb68c4066d9cf2197a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abe9f440f217bc71cbc3e6d41b0f9d5e751d254f020cc2377a3dc2d545da8c8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70c28b6b7d888e1a227bde80d16a685a6424a17990d1195806701045af7b9999`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65f6bf37169964524702fb63875529257529da4dbb460c7bb2c0e06446b5851e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `636620d79db721dbcb10d9158e2c9480a475768209216203aeb6cd4c72b0af7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddf899a318f4a649c7b437edc4d0d010d12fee6e54e28026004a57b43abf76e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4236fffa59b4037a62b5e77c7593d6cd49647ea9b22a01ca637f770390fdf2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b002e195b2f9ecb1ca7eb4028ab388c674842437813b2ee1228a553151fc08c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bf9826e6096648e8f0b6d7b504be23cc7fa47e0960fe2c244716482bf876ec5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db29494ac7620fb2f58dc78251d52c736bb1d90b6a52168ac30f426a7f00d1c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `558d06fc50fcd3730b9be96b5654a68ed11327c78dae603e9a04703bee2a0cf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed12e1068e84c8419b68a1184c1cdeb9be0c7b714082643968c86afaaf52f836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e61957c6c7da638546f9f5067c161f624d309fa296eb639e5080e2bd71113003`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2a0a683a9628745530144a9930a41f279466ff7fe2defa313a8d82df8219a89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0427ff0c4c21dbdc35a12d53ebd932310ed8aa7cca2b5c0c74d4a713240e93d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45951e367c21023c4ee0a3e1b4bbbeab9db6b73c2d7af9ab72827168682f6557`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3696aa9e502516091fa43aefbbbbf585983a820aeefc19ccf688b1395695df8c`.

I traced the exact pinned Go 1.27.0 declaration alongside the Lean model and compared the test hypotheses with the source. The pinned declaration installs the selected pivot at the start, scans inward under a strict less-than comparison, and moves the pivot into its final slot. A crossing before any interior swap produces the already-partitioned flag. The singleton case still issues two self-swaps.

I ran `go run ./difftest/sort/partition/review` on darwin/arm64. Ten independent literal traces matched native Go and compiled Lean. The witnesses reject an always-true partition flag, an omitted singleton self-swap, and an off-by-one equal boundary across both callback variants. The author compared 10,435 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 for this declaration. [Reviewer control](../../../difftest/sort/partition/review/main.go)

The tested domain is a nonempty in-bounds range and a valid pivot. Less and Swap operate on signed integer array elements and return normally. A minimum-valued pivot is required for partitionEqual.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
