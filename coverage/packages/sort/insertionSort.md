# Independent review of `sort.insertionSort`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/LocalSorts.lean) · [Comparison](../../../difftest/sort/local-sorts/check.go)

Evidence SHA-256: `1906414f134b0837901e4cc6369feb81304683628d3b7c8e1778bc29fd65c145`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b2b6a4d9af38031ade3db58a34627247e975e78b5a4657ee501b6b3be8a13a97`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6b5965b18051ab317f483e091f5e92137c6c1f9aff700fd5f35d4544b06b73e7`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5470580f45fe3f15d461f5e5289d5b729e3383c7080793066813cc6c1ed3baa2`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `42a6cee107a422f74d01d97dc11791019a1a4582acdb01838295bd386eac8a85`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `845baead67a760c6d441b672470c70fff48a6cd4e0acba97a6dcb76c6f4cd9be`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `42352d52ffe4f289463f3dc71367c3cab07484e21a140e96c7ce4174c5329e38`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0a9799338092f0a335f2c683f404cbb8a4c3e8e29d2ca2a19d6a49eb3c60e4e2`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f1229a8d9e475f6d8fb9521f707fd3a78845f3ba58cf65708706d94d9b05396d`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `989eaae2ed76216479b6e879bfb80f09a1294377ce0d4d76a39f99024a6e81b9`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `d4ee1f3b85f5c4490800ee3731ec43de95503544ba4fc6d96cf2dab6effeb056`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `55930a1abf8aa71c4d4bed4ee13a219718918e1b17a0559f7d104afa17926e34`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `87f72db3136efbe1383a7fcb271184ba30c863ff1083688440533f118827a451`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `d3ce0174355307ba5e21fa29ea86613a21b2770219ad782fe0cad93c464a192c`.

The source advances the outer insertion index and swaps adjacent inversions to the left until reaching the start or an ordered pair. Lean records both the final range and the exact ordered Less and Swap calls. The shared control passed 12 fixed traces and rejected six variant-specific mutants.

Pinned Go 1.27.0 and Lean agreed on 6,653 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c323ce28b9f1c5f2a81c17482647cd8e488a2e228fa289fe337952f98510d392`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e38f3ca218b6753bff9b9be1e8c73c027d9302363b4c0a157814d5217d3923b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d4bbd09447af838d3a2877c4165da22fde7a150fb6a42feccbfe80dc61641e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7763a816fb9787cd79289ae7d8510bddef031932328616f002278835c92911f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da71ccdf896c95d45fab5962cb12b890ddebf01be99d3f1604a9b3cb64431c35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1b2ea6557afe13e2805c46ac1a20d15f0a727e73140e542af4804a147bd46e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6743d408a857a4113462d15eab3b5b7a37447d321af1ab74eab0bbe7ee053920`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8c54d44d32fdbcc10da95d245d95c32e4525ae56a24774e08c54ebb2c3482c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `023bd73d426a6808d64846de715819086a083374081a8835a6f328077cfa1ad6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91f345992c7e60b783491c3ef0649e3ece7d9a1ccf765b283e050ffd4f02e218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10f19eb1cfeab7ae2280fab430f1242bc018f87c082244e001124964727a3bd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c15455fcf7aad89cc56d3ab5255fbcb66f7dd55d3fca02404054da1eebda410a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f16393a04c553001fed12894a1392c42233f34fb3da9cd5bb71e90a0ac78372`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfce523ae7d9b515e5e03b60232955da218d021f653fec53fe0a68f9035cce40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba4fa94662d5139e29631d837f4f0d7434e41b2d20465819ba7dc29b8a9ad893`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25f5b64e199cea4d2b0116b476e30641c6c36693a3b0bd28e69c7355cabf4157`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba6a18745408ceaa4a979fa7d08f7d54353d682d0aedda428cda997de5609b9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db689352e24622857706703157b16f3737657852858518449ccda258c0bda884`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ba10d2abdfcde4966d6a9e9a852bef2df132a0801005aecab1f4d36f065ace4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb24b8e06d1bd883550d9d6cf3710d0ab4d3f261a878a2e2b58ff21b832b9afd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5620a8a881d3a38dff3746397c0ac12e89e6569cc12bafbe08df2c6795efcbe7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54438d995493c54ea9d83bd15839857f75c7c0300d4b68c2761d0754bd3de2f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6c8cccfd07c0dabeced9d34c86cbf72ab83e902749575ee85738c92b67584a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a71ee9226fe640f7f3e9da9bc45345d2ea744f540ed2b6b264b3a590317d8eef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae7ffd9160e6c42cab07328dafd9841399545d3e5d2ed24a78d936cb43af13d6`.

I checked the exact pinned Go 1.27.0 declaration, the Lean state model and the private native overlay. The loop compares adjacent values strictly and swaps backwards only while Less is true. Equal values leave the order and callback trace undisturbed. The sentinel fixture confines all swaps to the requested subrange. The overlay records every Less and Swap callback and checks the final array against its independent oracle.

I ran `go run ./difftest/sort/local-sorts/review` on darwin/arm64. Twelve independent literal traces matched native Go and compiled Lean and rejected six variant-specific mutant traces. The author comparison passed 6,653 boundary cases and 60,000 samples with seeds 17, 2718 and 65537 for this declaration. [Reviewer control](../../../difftest/sort/local-sorts/review/main.go)

The scope covers valid half-open ranges, representable index arithmetic and indexed callbacks that return normally.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
