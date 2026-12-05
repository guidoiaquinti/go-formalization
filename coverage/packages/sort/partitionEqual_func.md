# Independent review of `sort.partitionEqual_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Partition.lean) · [Comparison](../../../difftest/sort/partition/check.go)

Evidence SHA-256: `45604f950323cbc239ff5fb7203a0af5b8480245da1ff9d6557a4fcbd8521295`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e7bc8e7edf6cee7031521c78c187a0fdd5337f6d5a52c5294f7805cd2a5941cb`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `400d2f300539640e0a921125ab497d2d19b0e835fc12446c4b8c98d6ca1e2fd0`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ecd69b571dc2e48bcc8a0f005d060abf1877a034f96f57a425dc7606574680f4`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e50110f72fbc45635000c08bfb88c276621e16ec40ffccd7fc4956b6bfaa8276`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fea047a7a80d323f82c3b869c4a2480dc75d05bdad68c7091ff588c9b074c607`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1a5db2bf3cd59de3f0201b44ac526bfbe7f1b5477a958c9d4f25233c765461e2`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0d89899edabec8701b03761babbb334ee348e196e2894dfdd7b7653b228da5cd`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `07008d263a1293a540f3a75704f48a8410072857b158f3e96d3d9433d3deb40a`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `f875c887de6fc18db32a1118cd6b00ae59d493e9a5a8b5ccf69786d5353d8615`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `256bfe4cbf70bb979c0a546bd0c23b5d8dc0239313df85448728f1cd3b20aa8f`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `51af68cac8bd77c69acac669154258966d9d4a5264887a7a7a4679ecbace703b`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `18ca62a919748517e01d3ae3753af0fa440b0789cc403daf013a5efa3d2dfde4`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `87327f4a43c745b2b5c1c44fd7dbc528b5d2e0c71a1f340dd368b6671ef4575e`.

With no smaller inputs, the source scans through equal values at the front and larger values at the back. Lean follows the comparator and exchange sequence and stops after the equal prefix.

Pinned Go 1.27.0 and Lean matched on 6,272 fixed inputs and 60,000 sampled inputs across seeds 17, 2718, 65537 on darwin/arm64. Ten fixed native and Lean traces passed, with six mutation witnesses across both variants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c2c69a805e73a63114358bc7f4c045712c57dc6c0a41f5d958c6af98a49e40a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7595a00d56498e665cf193faf99b17fc08f2fb339fb3c8d1c6859fd0cc19fbf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1babc9612ca44debddddd7627a824d2752721336762eb9bc3796d83e677d45c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dade65e824ad0783962081be62ee6e5b9549495d6c9bd753d26435114e528fb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46829520ebaef476f64b7343bfb1d762319bac69d35db6f39df652baef2b4243`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `542e9b0e24c5e3a96a6d8c8cff7e1b35c098fa97178fbdcc6ae89e575a29e64d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5de9f9a8ad2d6cdff15bf3ef1989f1b64c16a12b2217a128ff6d4e530d180be8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b159d707f690b52a7464914ebac7933286b7be436d3594e22dfe5e8bf943fff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e924b2ebbd3390a89811b79f981d867990ae856fe4d768e804d2fd5874c2d19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9265e95cda09af6b12b0587395496764ccf1ba0567f6aef53c75ab30609647f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5331924f358a4503e82d561d6e205b0ffd9a1efa34893cbf5a30dd5c99e9c682`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c057e2e66864e1101341adb334a40834f2f67a2b5bd38c8a1b5335c278de71c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19bbdc6f829558d8b54e2ec4e7c2dc9468ad66b63fb6a3f2bc33e79a1f7d5f16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `864475c23c78447090665f8f7c55f371dd6aefff3663069a25fcd835d09f9b2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b522913e21ccab7e21b0fb6de95bf7b47e8975677826fe255f0c3ae8190825b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26fdf2a445ffba17b503823523624308230747a4ad8b7d4ecf5c846456d48eea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `308c3bbd34eb0cb48ceca5a8b8087562d87d13e0632bd65259c9e7fc4f61655b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dd833cb5980794128785eec24cab5353d156d17f90e7bc73f97b9fbd84fd6c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f21cc019386aa556252fd93816c8e57d164500ed455443bcbb58db13fb730ef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52f66f494c3a8296fb3fea8f00390ec72fa17bf92f0c9b2560ce98dd09dfe3c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b2a7e32d579e5bbeb3e33291b6d6a1b4403b0093df1746bbf99573a53997e36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5334a04d7fd57691eded6bc064c26c43717287ecf1d56669f9cc157a62d234fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `050c4c422cbeb60389488fbcbf995ffb7af05be28c4ee5d5e0abf8401cc3ce09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2747f5e785098174d982eb0ed83ee0b2dc1d5e8cc48964e4d42dc5e9b238a0ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c461ccdca0b5601bafeb5b4ba964102403f6a1d97bc8ba01bd26af2827e3675e`.

I traced the exact pinned Go 1.27.0 declaration alongside the Lean model and compared the test hypotheses with the source. The source expects a minimum-valued pivot. It moves equal elements ahead of greater elements via inward scans and returns the first greater index. An all-equal range returns the exclusive end while preserving the interior order.

I ran `go run ./difftest/sort/partition/review` on darwin/arm64. Ten independent literal traces matched native Go and compiled Lean. The witnesses reject an always-true partition flag, an omitted singleton self-swap, and an off-by-one equal boundary across both callback variants. The author compared 6,272 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 for this declaration. [Reviewer control](../../../difftest/sort/partition/review/main.go)

The tested domain is a nonempty in-bounds range and a valid pivot. Less and Swap operate on signed integer array elements and return normally. A minimum-valued pivot is required for partitionEqual.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
