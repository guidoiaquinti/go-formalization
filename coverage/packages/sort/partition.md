# Independent review of `sort.partition`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Partition.lean) · [Comparison](../../../difftest/sort/partition/check.go)

Evidence SHA-256: `aa5d47bbc30d720ee4bfd59abaae46834716e689710f7bd9ad69ff89ec92f15a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5236c0bf4dfadb88bb06b09d5a1687b8360a8eeb3e3eb3274d3d202040b7d2d3`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bbe144132f5c316194e9bd7b194c35960db127db7e2ceb49949613e583c42499`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ba25b482c75184d718b3a909d462e8a694a1b41414ff29649897fe16a640b4a8`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a160afaf33cd9e9bfb257a8fac4c9924a42fe7c33de3e69a77e2f286743dbe35`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `955878f48f4de23dea3dbc0192ca95637e5ae1d958c45c934e3017b3879feb6a`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `39b5df6346b3ae76ee407c2e00b16fc45e7bc463243f877f948cf435bfd84feb`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `fed8127a02f1d1dd64819fb2b29d6d748efc9b4066ea618f2ac64cfa1ed51229`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `10f456a369350710afb1980ba384bc04e2f704a90324fd7e220325574977bef5`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `6dd199549f5802d4e8a98dce2f74948a2493089808dc20a631910bedf98f1a15`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `e9c650fe1eccc8caf69a77087fdaa3a8587fe58695d76701282f0a7a4b84bbe6`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `89b14997d6cf9721d55219d093f87ab5a14081b5bad7c328ef7be16f52f3642a`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `95be3a42efb2c531caed5077038b13b535ca0b2e5608a6d6c0ec78f75330d94a`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `00914145669a7313e78bb90b23a17588dce55a0bf1beae3e132b36a1618a0d4c`.

The pivot is initially moved to the front. The left and right scans compare against it in source order before their interior exchange and final pivot placement. The reported flag records whether the first scans avoided an interior exchange.

Pinned Go 1.27.0 and Lean matched on 10,435 fixed inputs and 60,000 sampled inputs across seeds 17, 2718, 65537 on darwin/arm64. Ten fixed native and Lean traces passed, with six mutation witnesses across both variants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14270f1c7b6537e082e798234d9484ae42419b531f6742b538365befec093bf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84555b27cf964d86bc1d73193c97193fea9b585c8e0e85a73112e2c1dc6c400e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0515ea6256297803189265f1fc6d421c881277b1db835eed569433d552cd61f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d164d9ab00270a859c5a77020c9d00d5b1f57120a99b194c84a9bf4438507850`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70931f788642c7a2f107d27584ae56a2a55f75d587110babdd2183baa56e632a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f9bf674ceb27869e84d1415a0465227c42c89e2ab3eeaf6dc99080f4e3064c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eec85b9d86750f5b64130e29c817a5916ebd94839a31abe401fb263e4a1dfab4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e7b82ff054d958949bea7450df33a73f6d4665f81097c0b6fd8e19cf68b1a36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03431c42b9776d1d14565071213a059145c3772c3b17e357207fbcd8d5290c30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bc2f0c730911d76bfa3de11883ebe26e432a9b766a041846d0443478ac691e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96b8c0dd8f505440fc614d90b60358833dfdffdd239ece073bd9400f64addfbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d60f7529aa1288cb9d1d1bd1e190e4a3911e821ab1e7b462cfc60c997f216cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d51f461527fe8b2f628f7107b9050229cdfc45e66dbf5d740885472907ba822c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2d9c1bc5e5d8a69e78594c095232c869dd4bae40e67551990237d98fce75e06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `676bcff4fc94b23c0445a29decbf550ed13393769810530baabb9f600ec85c95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55c1468caefd4eb3b0c11a2a96a22ec6059e99050ce75b847a5cc17632cfb127`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d096bd63534ee7eca3e3057fd1af9f1c977c735d91b790613ba3b75510e16a27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82531897bcec54f590eb3aab7c196e37ae3c8cb3360759e1e0bf1db9dd7cffaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `812d508e2c883bbec99c85f6bf58405efeee129c7728661ab59c6b4f77241e8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9725d1586248783127a5a7186491dc1009b9bda178217d327aeb058101b4cc37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52691c156811c0669acc4e1d15600c8e4f2eb782751d91a8eca7c32cf438f403`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deef94b930a1a39bff7754dd33e694f250fe838a518c0ab8d6a0415bd9be7ff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa024fff0a2480460b6e749ee7f3519ed01a3fa8c1bc3861d94df67d950537eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30894dc4cd6df4aa3d0428d84f388a2909b3c99d0d4278c2ed4de25cb5bdd2d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42a3666638dcfb38716dd6b142463df6baf70f64d304b55b3b746749787167a0`.

I traced the exact pinned Go 1.27.0 declaration alongside the Lean model and compared the test hypotheses with the source. The pinned declaration installs the selected pivot at the start, scans inward under a strict less-than comparison, and moves the pivot into its final slot. A crossing before any interior swap produces the already-partitioned flag. The singleton case still issues two self-swaps.

I ran `go run ./difftest/sort/partition/review` on darwin/arm64. Ten independent literal traces matched native Go and compiled Lean. The witnesses reject an always-true partition flag, an omitted singleton self-swap, and an off-by-one equal boundary across both callback variants. The author compared 10,435 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 for this declaration. [Reviewer control](../../../difftest/sort/partition/review/main.go)

The tested domain is a nonempty in-bounds range and a valid pivot. Less and Swap operate on signed integer array elements and return normally. A minimum-valued pivot is required for partitionEqual.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
