# Independent review of `compress/flate.dictDecoder.writeCopy`

**Verdict: FAITHFUL**

The initial Go copy reads the ring suffix when the source wraps. The later copies can use newly written bytes, and the endpoint is limited by the visible window. Lean expresses the same sequence as forward byte copies at a circular distance. The theorem proves the clipped count. A full-ring fixture also checks that copying a window to itself advances the writer with unchanged bytes.

The scope is nonnil decoder state with legal ordered cursors and positive distances within available history. Counts are nonnegative and feasible without native int overflow. The pinned Go overlay and Lean observe counts, cursors, full flags, and complete backing including bytes beyond the visible window. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 7,644 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal controls passed. Reading only the initial backing during overlap disagrees on 3 cases. Letting a wrapped request perform the ordinary copy in the fast method disagrees on 3, and letting a nonfitting request truncate in the fast method disagrees on 1.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/dictionary-copy/review
```

Evidence SHA-256: `3787d22934a08a0ca617cb498a9374b348e6045120238f49dd050e7e6bd65b5d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7ece297e5622bcded916b595d3da4e7d81b21b90644da696e5c2ac0381f66012`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f0df4d548db850fb19c7f62fcee350d3138b2a506bab58b81cd598136474f9df`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `55c53447e87c5f0440a6732ce468031709d2fb34ad25e1cde6d00b48fc101c98`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d452a952f6614addb8f08e705ed8de0a30ec6969f4fe3b0b3e965c5276a99326`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `65acececa546292648abbdc791e737901368a26642ff30082cc2052f50056b97`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `84772f9a14bae45ff0b7f6fbbc465b2c9396e320e9b17b36733fc39284980e31`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d7be77d6b5a4eb98f3cc4368087b72a6a8c5fa595f6764dbfa7748565c09fee9`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ef9ce9043eb25b1c427edbec795c3eb2edcea24f97cf67076d260463f9c01684`.

I checked the pinned source, Lean model and registered control against the previously reviewed scoped evidence. The isolated Go 1.27.0 darwin/arm64 comparison and the registered reviewer control passed. Sampled runs used seeds 17, 2718 and 65537, with case counts and distinguishing observations recorded below. Previous digest `f0a5e3a9abe663e33d2afc3802d4817e2da4a633d12934c758027e340470e572`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6aa4ca235805ced4dcdffad05830ae6aa2bd0b8f0cf871eb8155503aa95e2c4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d2e87c85ab3e8adb3b3944ce6930a066ac05c6e76acc580bc89b3cae4bb6673`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76b17a901184d18535bcec5f38d5a6a1e7b188257a958c2b2568108a35c66d59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2707767594f785cb276ecfb99f4b86537245b158ec3c5d97185d4c4f9ede79d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `745f43ebe84f9f34a3d3b66e3a3eb5f8d356ff3f94e237c804f2f3c162349472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f974b9d0d5198ad2004aed3001e745b117324957c8967458b37dbec254ac80a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1f85c055e4336612fc9c9a69493dfacacdc3b493f933f06cfe6c052c9d03daf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eb0053fe9b5bcc965daedd9737cccec822bb50af08e51267d0920fefde7ed06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1b01b4921fcedee839ac30647f36b4f8ba8654de8688642d4c5410e98364b96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5e2da44e604bf0cd31ae40dd2678f6e1d6b75517e6b1339848e644e6024dbd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b0834a7d2dc029cdf629bd332c971c9fdd3a12c5f40621ddf6dcb39344a4ebd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ccdc35184320a06fb38143f16e50c5146d78438b0fcb10976ab66e3b95d1774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a35e348c7c84c5c0acb4b9d04dfa49d56ad29ea77dc33ab3a9b926db8477ec71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0224f9c61fa8b747338fc810bd6cf4650a96df508e28af39404a464d7a478b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `364520fb4709409088109746be0575f25ea0d3b7e96dc409f2101162cfe045c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a24875996ee6824519152087806356ed0245f8e2d96d8bd4afd3c43ea31db6ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c9fc0abb6c629c0b8d01a5c437e3571eff83ad51dce7e615e96e3fd1d5835fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `052707e49923bf69dc8f4482e32ba5c6adb954851a707be046a08c4caf09b867`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d38ebc6bd24960f35b9e8f8539deb7296019f5bc33b90cb42412d79f3b639c6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca99860c1bc1a3c1595d0ea00c881dda084fef80568e6e63745c9d2ed2ab899b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2709635320a8c1ccdc9ab2c54e7abac3aec3c34731dd724837131954f6864c0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db80c8a27c107c4b043582935282ae72fab398857eac88f3a4e280a29aaa0485`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cc21ccea0a558edc4a834010178b8729b37e9ef9421d1d020fee8bfebab8559`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cb15fcfff54485212863e3c2d957e46e9a84ee81c8724d1dd78a785c7041370`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cc7e42f1ad6cdb208ed5f2b58a217dedcf4bf02b59ce33d290d14fe814f0437`.
