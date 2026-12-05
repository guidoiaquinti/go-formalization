# Independent review of `sort.partialInsertionSort`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/PartialInsertion.lean) · [Comparison](../../../difftest/sort/partial-insertion-sort/check.go)

Evidence SHA-256: `c6d8e4f85a86ce8b5ff8b71ebaa981a23dc794a6b7fa1f6b442bd3e087c8d337`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ae5a05ca9498ef53e5e1b3d516e393af2ef255cda6a526cbdc54aaf7b70acaf1`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `65a7031d3a8c619c5440d8049d0cabf1378b6248904e77889169096f9232cdda`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2948ff393976dc57b546f49c76a99030b918979c63dfbbdf749360b76f857fcf`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c04efca35446af028a24d7dc12120989059bdf20d6b889f217699d73fa15b680`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ce72d6dc7d3cf49d8d1b014fcb4cbdcaa7f11b0331535581231995662ba6e9a2`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `73450ae757423907f97ac650183c61e8678f4acebfb12536e6630d17723139e3`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `bd1c854d469bd432019c29fa0e7d9d70c2bf7a1b87145a07e81896fe37efdea4`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `17ba23a5ab2ad797c37babba58a6c3541778c519d7de433e0fbc3fb103036db8`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `acc07be366f0b0ff658cab49e7b7bad05eee92019ed08536e58d25d5ecc25b5a`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ea2adb5c83428c8fb551d31e82c06e3b33900cf9b503bccfdc53214d7ec327b8`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `d7e8e8ce07d001be6eac1794e1dbbb577edc91998744b83d2368302e0178e145`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `f9a3b1937609f94bf0f94f8f6de1a3eccee30141acd7bc3340b5601ed06787e2`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `46466c65b4653d600bc3737b456db8750324c240d203e92486e60124fc91af95`.

The source scans adjacent pairs, allows at most five repairs and returns before moving short ranges. The left shift may pass the synthetic nonzero range start, which is captured by the model and exercised by the control.

Pinned Go 1.27.0 and Lean matched on 6,813 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. Eight reviewer traces passed, with four variant-specific mutation witnesses.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e42270399cb2b2493dafeb490f358e7f4d12d99f2844b3c73f7065e87569fa63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffdd734d389fa3817020a7ab441e3be83a1871911b267e1de746c1e631793ccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aee84d4df86b3551d16ec2b268b15ce4ce9d60b087d4fc9bfe1fd97084626f13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6048bfaa6a4cc46d8ee47738b3a4cd61806bf14da5bbf6498e2b7c29c15230b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2169e185c3727ed6cbf39bb57f64afa4db84900fec0718175a8f128866485d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abe969949972908478f086cb459ffd08a6399d74614ce31832e36c35b5b062e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad24680a0148d569e9ee7f3aceea5fe5c04972ae0b9c891eeb1132675cfc14b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0fb18b7e64c9b719368431914c35e7543baacb4dcb514890169c18097cec21a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c5128637469a350846e6387e1f98a10ff3e1086e7aecfb2b06c8d101fbf8a0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebb5cffc2ff18256e133a98032abab2ca98a27cd09aac29bc2e70e218a369e5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87ed63fadc42ae5e58081e8c04e6540c9fb704b2b1b73fa8d32bca0e5f3026d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ce21b5511d4466953c3abc52e52921f7bb08101b608045512507f3f0e30354e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef64830b393e46a5bbe3863cc5dc6ade7749dfbfdf3a5faca395701431abe3e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87ee7fba14dc8d5e8bec10c734523f06bf0d71aa278823d7e5878e1775546104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f149ef99d39af41bd3041bb02aa1387ff3a7f14fa38b7354de1c19be56149982`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b0e42c8da99b49aad5099ccbb485117dd157e9e95d40a4bd9081f841560f44a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83e67ef7bb65e050157961a433cd242124318b4ae78b6c2bea02cf260c8efe29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5761a9c1998875de633b9e3c6b0f7f3883347b0ac4ea2f120ae7ea36eb430c42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40c8ffd9a4e067ccb0fa4e074fd58d218d518a746dbe04e68dd4ca15271c76e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d08b1384c76a00c42a07eb13894b9342c9fcc02e5133345d4b8dec5b1ff6c1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8c2b6c2c11e2e14eade141e26a4bb65e71358c57df6d9951ba9858eb4880d3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b0a84dad9534bc9a400be161e5d862b695b296a41261623ed350f0006e38dbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d98c8a4c81a4120e0eb1089a46e6aa948b5ee85e2f3f4889a46b7ec93a1cbd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9020f7fa69b0fa532a998997e30aad6f069d56931d45b11feda68241dee637fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `050bb9bd034aa12deb190bfd7d8aebdb238ebcfcacba0331c2bea0d7599a36fe`.

I checked the pinned Go 1.27.0 loop, the Lean state transition and the exact private native entry point. An empty selected range returns false. A short unsorted range returns false without swapping. For longer ranges, the loop can repair up to five inversions and follows the source bounds for each shift.

I ran `go run ./difftest/sort/partial-insertion-sort/review` on darwin/arm64. Eight independent exact traces matched native Go and compiled Lean. The checks distinguish a generic empty-range sortedness result and a left shift limited to the selected range. In a length-54 input with prefix `[100,101,0,1,-1]` and range `[2,52)`, both helpers return true and change the prefix to `[-1,100,101,0,1]`. The trace includes swaps at indices 2 and 1, then 1 and 0. The author replay covered 6,813 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 per declaration. [Reviewer control](../../../difftest/sort/partial-insertion-sort/review/main.go)

The tested domain covers in-bounds signed integer array ranges and ordinary indexed Less and Swap callbacks. The offset fixture describes the private helper. Public caller reachability remains unverified.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
