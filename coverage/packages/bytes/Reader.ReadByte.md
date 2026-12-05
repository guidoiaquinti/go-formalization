# Independent review of `bytes.Reader.ReadByte`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/ReaderByte.lean) · [Comparison](../../../difftest/bytes/reader-byte/check.go)

Evidence SHA-256: `dda769b4769163cceca98a23699d2153cb68dd46aedaf56e92ec89a288548f08`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0ef54b6f8789b9e5e955930d8a9fd7c4d87b0f5a6f4fa6974f250b92dffe08e3`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b3cf4083680768ae34a3d8df9dff5f7aee07aa6cd12575f9200116357e42fd9d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6aa9bf0c97d10c159af37222a80543d944e2696d78252f83f9b7c1860018319b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `10b743d742a6f0d3804b53ce8fddf631bc76c28a1094314039902b4e80852eca`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b52d5a9a1e709fe7f3f5aa255f9497a4178e0af4aaeca685e30dfaeecb6e61dc`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c5559f9db0792e95624719911284f5972657f49abf274b8e71cf06fc2bfbd9f8`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `be14c6abe55291fef44835b0b4c7ef5d5a4a523d495c05b63f8109cb68e73582`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `669a8e68f356e1780ff90c3a025edc9cc55e527049d53191d62b9c3ea15d083a`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `bad1b0fff16fe09bf28f26ec56b78d12be92ceaa43f463043229ad24b2c1f17e`.

I independently replayed 3,859 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. The source, model and registered control matched the integrated evidence. Pinned Go 1.27.0 darwin/arm64 and Lean agreed, and the reviewer control passed. Previous digest `407237df3f1c33f31de147a31498e50f1134844023f6ca33c144e2b1e5e85813`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c604e65f0c49c9a36e6a21a949af2d5b98fd4d51d2826574e0d04dcff3a522e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a3349e0a2304ac3fa97590c8d9c4181159b10875c614271c63b2a6a8b1e418b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `120fb9f1fd3ca88b30f7de746e78aa9a8a7557f2d1fe59eb8422d3a942f107c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07c08a33634aa9442b593da05743864795ba4c91bdd2291269e13e49975ab3cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8df28a143ba1ccedf9e7c55ad83994f3a9189f3c71628e26639f883e581c6dfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e64446bcc4f1ccb38841940644b054bd245abeb90f490f7e990645067799281`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7074d4e4a1be1073493b093e97d485dd7c13056957783f312f742a953596c6f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `266fcbef675b37090efe5080e368de6d1817cc0cb1a1f0e794c28ceb7c787494`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24f8eb22256f8e2bc2927bd5af85a856b95d98ff207d0663daccd3ca159d07e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fba8bd57c3363f0ebad8331800b8964d420f97af4b8de89c75d8c8be522e7a90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09edbcfcffd47d2cdbc64f7e7c0fc60678fc2007e93c5541f695c94679a769b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d3867f50194e948e9812d23f66bba0d31f8d94aa4ef52fd858f7822d5a01229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bccb901e8a8f37fe9f7f88b29e9c69f3592593d8823041e0482ea5c6177c265e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97ea1596e96a499d98c6ea4da3156dcd51acbdfcbb64f21f10dcd0faf12188de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e116144afeed538aabaadc8d5fa88d4e67b16e549175cc5a9e8da25f09de734d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18564f3356a33fddede0c5b32755ce6718e26c81bbff6a1c80d8e7d890a9b87e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4f8102d852b5e72b676755534301732a025df787213da7858f2e1a99e87cd96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebed0285f15f8f2f0bda9f323a6453781d4e604b31c4a1f77cb988079e364c1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73ca2143d9d223ba73c9362c205844052665fb05320339ad551f14fa95a6d9d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `599ff1a9e5102022a7cd3495fe40772ae0ccd918900add8cae6ad697173253cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25df59e39a8fc399c6e107c1f51cd2397a9481c2cf168ebae26f905c64a01a9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f191e6e73491e728ab9ef5e26e0a0a5b8f4e4756ea1616f8c75395d42ee6cfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cefd878ceb6092a652696c24940c83309805c682b29d3094aec9099646a98859`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6c0a95c2b641fcaab69cc2894f6d3b67e28d7c5e16fab83284a5bfc794ba560`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d47efbfaa527ed1d8b8a62f66ac5bc898b7958303dee2f45c0e877d9f7b7863e`.

Go 1.27.0 clears the previous-rune marker before checking the cursor. At and beyond end it returns zero and io.EOF without moving the cursor. Before end it returns the raw byte and advances by one. A nil receiver panics. The model preserves the original storage and its spare bytes. The direct overlay matched all 63,859 fixtures, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Bytes/ReaderByte.lean) · [Comparison](../../../difftest/bytes/reader-byte/check.go)

Nine independent paired native and Lean fixtures passed. Retaining the rune marker on EOF failed five fixtures. The public control read a multibyte rune, then a failed ReadByte, and checked that UnreadRune rejected the stale marker while UnreadByte still rewound one raw byte. Synthetic negative cursors are outside scope. [Reviewer control](../../../difftest/bytes/reader-byte/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
