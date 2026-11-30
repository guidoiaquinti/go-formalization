# Independent review of `archive/zip.fileListEntry.ModTime`

**Verdict: FAITHFUL**

Evidence SHA-256: `df28facc469a0e1d107f6e39ff354026a19e8b1caab3d6db22eca21cc0d566bd`

The fixture distinguishes the absent-file zero time from Unix epoch and checks that an attached File supplies the same instant at UTC with nanoseconds preserved.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,888 rows using seeds 17, 2718 and 65537. The five fixed reviewer fixtures also passed.

Previous fingerprint `af99fac66c92bdd05521453ba0caa67379139c0b64b749c5985a128345501844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b66038af16e1bd95f12d08e23f2db2be9819717526e9118cb8733f02ade6b6e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68b8a63a931eb69ff2dfb4fb5dc88bf356d7314bfb3e198383777d4a91779b30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddae00a48ad190fb449e46562e104829a44301bead66b8b1a3f8d3eea4196022`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69084e02a85e9ee717893f1c243e1a3c6035ed0ab26a1e7f1e11a7c912740482`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b77d4ee355f2a451b414601ac020c0dccfb42b522fa9a9a76ea3a67b9afc33f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebff0ee96159ef9613a5721a0992a09351a4e5ee55e5dbc3da1c54dc2dfeed16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69a52743c3e194b817166cfb2c3594d6b4620fb3cf1bc6c58aa461fc947d5036`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `116ab0608f8b7e96d5caa074fbabaca778d003d580710184b1890d157f0d487e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4a2c428d3983935fa3ffefba31d3ba72b0edbd8ed06200b28d1f42369582063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cff232b5ffaa36186743021250c37f67b88d25a3d50f84c99a55acc194fc113`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `577878a3e3c46f6d146e10e482f562eef1511ea179f7533f7940af8665014c2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e89ab012ef10ba7f92404e1ac2fa450a46ec5674e893a658f296f2430618d179`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `946a1778b9c23263389d516c27e066f00d48534d7bb44c2cdcfce6c670e58291`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `153381ee41292591e702cd70664e93c65b791145ab621f764595235ecae6ce44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f1fd6c5ba4f8face2eebbb691d1839153975d319ad80a6bbedffc8b7e9ae13b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e66ad6c91c00375fddb63d55fb40d775d21ea4976bed66d3065c47f4975ae5e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `673275fd88d25625e1b7fbb16c7feb834c3b4b30632b336f859c2b519a8ae6bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f3fa7d471d606f20306e4f0f83615bb17bec409a9450117e383e6806a28b2bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b553c2639e8422f6672396ac13150ad1a3e84f49c85b19664cbe655db9b1a230`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26d1dc42236b14097ea29d50c660a61d5ccfb2c1dd330998bc163ca9028b6fc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfd9a440db8aca51edf837e2bfb01f7a06dc7c9d9c69e6b2845ed43f10717c9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61d44fbf7f3720098b28c2b03c920699b3aeec7bfd952dcda01972cf93e10927`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c9e4dee6a8275a0db77d68e583d323cc185d861f01d8784f879afb5ad501af0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56a7175e9be9fabcc381efdfb5ac585c79cdeca3254d7db09c50bff202a389be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41e7b9699010b516877dfcae328fbd34606c38b3736345110c2dcf5343aad872`.

I checked evidence commit `b3bf2c6` against Go 1.27.0 `src/archive/zip/reader.go`. An absent file yields Go's zero time. Otherwise the method reads the backing Modified instant and converts the location to UTC. Native replay checks the UTC location, while Lean tracks seconds and nanoseconds.

Pinned same-package Go and Lean agreed on 2,888 fixed inputs and 20,000 sampled inputs per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/archive/zip/file-list-entry`. Five independent rows passed with `go run ./difftest/archive/zip/file-list-entry/review` and rejected fourteen incorrect outcomes across the group. The scoped kernel audit passed. Scope covers byte-level names and nonnil entry metadata. ZIP parsing and monotonic clock state are outside scope. [Independent control](../../../../difftest/archive/zip/file-list-entry/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
