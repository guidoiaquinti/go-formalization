# Independent review of `cmd/compile/internal/logopt.newRange`

**Verdict: FAITHFUL**

Reviewed author commit `802f1d9` against pinned Go 1.27.0. A saturated line projects a column of zero. The independent fixture retains the order of the two endpoints. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the independent oracle agree on 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject ten incorrect observations. The native source positions use two known files with no inlining.

Run the [reviewer control](../../../../../../difftest/cmd/compile/logopt-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/logopt-metadata/review`.
Evidence SHA-256: `6e102de496680045fdeeac5c63de419c925d2a6e87f9d7dde2519918352369ec`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4bbe3572b2704c71225fbf01a818b7b3bcfe8c5ecdf8ca4a60df462788b6bb40`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8d35e151f8c1add7547d7c4a64b3277fe1e282bae1bd7a879ece61b5b785f0b8`.

I independently replayed 4,096 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `be1cb5a99955aba03c47b574592bccbbe56df3b2048b76e097b877c0e56369a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cc51ec43d41ee71d921035c038caa3918190e8dd1ebb85b0f6dac22dba8a294`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e13cdb83b82faa48c0efd04ba133674a5e693945164b83645ca8f4ce31802d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4dcb8b8c77dc272948e0bcbaad49bdc9ce8d415430e86af2b4a9b13ea97d3b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c10918390df477da2cb932b57a5e4b57074cfc45f10a429ae0da66a048ea34c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b2a7443dba4e8361441aad46924cf8316d590450a335885547c37354b81097b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aac3f3ae85d82af1f629423a3a7f73e809bafcda65badfaf57797e7cf63473bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c29d675d1e02795b19feb674cba9af945b7bb9341436142064db58282862b1cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7400e986de91a0e494e509c6d8ccb7f7c509c0dc6728b1377fc9a5c0d092b672`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `576efd895a493a6b07a2ff5ff6d7214933b8e2647623b028d7853e7f964c4b4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c78e8cfc1fe633b0d55ff86504517393c8c19e45a523b3685e83bb9dba738881`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01ee086eb608f326f2d0313d53a9a806ee14564e321869e65cf09fe941664dee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d913ef967dbac49673328e3d9da8687a29a912b6518c3c7668544f22a491b94c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a5e5abdc18f2f69d1bb03c63664d13b742b149960684471e4408016890fb549`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b85c68276ab663077458e808e10d9057c4f2805d6eba6231475638d88dddc6bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4c27d60434c4fcbeaf73cc9e705327162f9e636dc677efebb6b3a4f49d4cbb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ce07e6c7146dceee5604ecb5d06d501e27b89d5c18925b7bad9c13db0a4f8e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e01b0bf3dceb07739bc7aa890e487b08704298a2192b7895069a6427c4efc23c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb2987d93740417415694b1f8c1a818cdb02306e7c481b19a321b61ae02df57d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f157208c7bc79da9bbf2f18ae858ee72533edc806c2b362630483d9a98e81cd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e4e80af60af1f8af5f945360f5eded11fee0731721daa8bedb3b794c678b0bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `055f4a0458b816bfbb39b71c1a0895dad53ead9d3a0819e8fbb89f1f0d1de0eb`.
