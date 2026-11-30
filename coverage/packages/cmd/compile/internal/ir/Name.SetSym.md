# Independent review of `cmd/compile/internal/ir.Name.SetSym`

**Verdict: FAITHFUL**

Reviewed author commit `9a54fb9` against pinned Go 1.27.0. The replacement and removal preserve offset and storage class. The native control also changes the same Name repeatedly in another storage class. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the projection oracle agree on 65,536 exhaustive assignments of four symbol identities. Three independent literal fixtures reject ten incorrect observations across the batch. The separate native control exercises live shared metadata and exact pointer identities. Scope is ordinary initialized node metadata.

Run the [reviewer control](../../../../../../difftest/cmd/compile/ir-symbols/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/ir-symbols/review`.
Evidence SHA-256: `7ef56b1bf15244c8b94a95be74240580512a1dddc6edf3f1d5a000c5a73bdc07`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `294423b6fe3b627fc77de2bb56fa3d01f2c7aac41632518f0514e81c55a549c1`.

I independently replayed all 65,536 symbol assignments in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `28252d0b5287d59a88514cfa15ebab202ebccf3d7c3abddd83e6ffed272b1bb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `641735e98cd84bd6875df9976c3ce82c2aec290fa39857f1f9627a80a0409978`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c204077b7644e4d27b8eb5256e5eb01101d6330eb97f22fa2b2a6cfcefb9591d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4585a6dc4f85b7639f7d0351eebc34e5d8997a3ef3a82f79989ee2021c71bcb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93a37555ec25634c8a9b5c7ff69abbb2ee3492cc1604fe159b158534fd71fba4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49e704f515a15efd109d0b6f2738cdbdc687211c6e7a8a64c74af82542e0fec6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e459d2817690035377b0c132028bd0d64a66d324be52158e00832371baa6728b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c05f680ec4621a454fa8655e40a7bc7a6ff6a455194e73add33ed3e1d10b9872`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8909083c88a3cbf64b76bf2afb04a8c2b4aeb47dfff72c281a226513623ed02d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dc4c05a518e26cdf0635b5be2694cabb1d3a65a030c0348862838a097e211d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17d78e36f0e6412f1b7cbeac583f9ecd9e33512d1c3f425ade36e00a9c6f9d5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `341ba5b8b8eb62d8ddee58ae83f1e452f00ffb06b3b823cdb43121759934186b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `443f47c1b721dff976c74a19b6e25fc216aa7c0a1972f302bc078d21399602d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99ccf57e84b812593d62db61eb3c5d2a4148a0e2f70a0eddd9c0d90e676a4460`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94a4b153ee76d3190733c85f52c14a8b3feda6dfdeb05bfc5ed8883c9c0bcf41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fd81fa90350e1a2f378b0ddd4d06bdb790fb18f0349032546fa5cec5eb031da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ec5ae5b735cccb100bf397912af8b1b4da7431279676a3406018c24c10f296c`.
