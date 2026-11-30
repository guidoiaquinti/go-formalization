# Independent review of `cmd/compile/internal/ir.Name.Sym`

**Verdict: FAITHFUL**

Reviewed author commit `9a54fb9` against pinned Go 1.27.0. The initial pointer and replacement are distinct, even for equal-spelling symbols. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the projection oracle agree on 65,536 exhaustive assignments of four symbol identities. Three independent literal fixtures reject ten incorrect observations across the batch. The separate native control exercises live shared metadata and exact pointer identities. Scope is ordinary initialized node metadata.

Run the [reviewer control](../../../../../../difftest/cmd/compile/ir-symbols/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/ir-symbols/review`.
Evidence SHA-256: `af7d173aacf57d6c479704fd483b502333587673bad5b8b7307b4f00d0a38278`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `396c789fbbecaa91536c08d7ee6901ae951df7621cc7b0fd754e1442b9fd56bb`.

I independently replayed all 65,536 symbol assignments in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `92ccf7340ef0a947c1ad66a94fa75bdc848b7623b01d759e7d7791cf10e2086f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `856915a397b2951b59230c70fb6d772c138571e45e8d5cb03594dd9123bccd9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fbca96310668123756ddff63bf4e65a2a2f1265d3cb0fcbef4ff0c002fe1509`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02c3d1f31d6ae5fd046d42e4cf2394fdb3fd8d0baa38f0b1a2f6f891db9c88f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87b1c327370dabec91f8226cc9a918a01ef13450c295883659e6bbb8d1376b3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4202928f1025816284cf7931a3f36ab72e4a736397c0cdc707bc775cebddd3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68d0bd480a58171517289982efaf0446dea53a4618935d5a24f7b0a41183f4b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6026e4f11cfbe18ec94a9bd04fff4fd17bae6c771702fbf2b0334439d59318b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffdd6a4377bafe6edbc22fc76698cb419cef9011e17f8e24028353f060dede3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a56cbff59f949c993c960b3995192afd7d1c04f24794d24edb7f7820bd840922`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4beb84bf8861f9e38ae92ebf1b36624e8e1fb13857d4e8ea131a04041b37b406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8903df5072ed501039663fec7f236034607469443ea7af7a7a045ce8d47b23c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a22865ffe74a4a2215e3d257321eae172586a636fb18734d789a04b463d4ad2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29636a5268662ea488cb0746e926d2f559bb0a1a299c0bb06b093925e32d627d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `854131da4bc5e91fb659581361d96b5b0730fb3e9a9ba1c8be404dd65e695804`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b657e382366faf41276da20c6e3c4d29e8fdabf2ce2d17a3e92b4d6cf409e71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a30af9c9afc2ba0e1da01ba43a0650fbbc2c9dd1269cff9316c3c69068eeaa26`.
