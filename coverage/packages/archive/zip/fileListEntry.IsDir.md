# Independent review of `archive/zip.fileListEntry.IsDir`

**Verdict: FAITHFUL**

Evidence SHA-256: `7e4474f48ccdcd97d1d9ea4f1fdefd93af6e39089c3e02395b4c5e75c8f3217f`

The method reports true regardless of the file-list entry flag. The direct control uses an entry with the flag unset.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,888 rows using seeds 17, 2718 and 65537. The five fixed reviewer fixtures also passed.

Previous fingerprint `a503a9c3da57a5c5a56d0c3d31156c963c4814f6718f62f9301d7233d9677b83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2718f31c4891d48320275a3a5a7017f510c6492be184d7029fd6c0a5da6c12a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a2e69cc73aa47abe89f4c0e28498978ba9904e36a214d91e2af229dd555cf30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf9cabbcc68dd09a120e2b0da53fd99fa5574d1f10d96b526ba0a1b4776d98e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c10ca13c3501e22d64956930a5fd1a97617bcb42388ecf4ea3245ffbbdc5c891`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6e99d66e5c20b3a581cabe62682f6365296fed0616cdf3cfefa0431fb3d4e06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e64a24be0f31cac14521b2d45b8e5c65150f0575f5ffaeba4f819a7848b3e0c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4b3433dc89992187462b93230d2903957d5cd5509dcb67b0c7e85fca7adb6fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06009609ca707d835775c2ff8d5233a8783540ca76b16574dcd9929652d8386b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95f093ef02565140a41edfae8da8197a8407d0185ddc53d12b361da6958747dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad97d26ac64d15d26881d08e277d7d7bd51af17d50a4db368207deb7b97f937d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c03a88fabe450510c04134a48766f6abbfefa6d09f33aed8326c7287b258680`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4a70f83f40be9ab20eb68801a421d163ba85171b34c329b0c2fa3815b731014`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e49c84d286c66edd79a48b9b3048035c03ba192df1e3fa3eb1e6e7947b17af62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `850282bbdf7d8215a8bd43611ee05b99d7137ed1760b504ab4961ee919a7247e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9752222c5fae4cb13c2df3607b481163413e2b028c807bf381070c87ab5809b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d345f6bae71f19f9218869751247722a9a66209367f7fc2ae2edb9fa875c00f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adb0ae19840b942081c19852fee83ff0ae4a9ed2cd55e7d16d296b5cfe757e84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66de85ba403b239922ce71b0c484cc58aed9febd40b19b0d1318bcf94ecca06f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63bfa0f11a0bea3ea665607233a269f4b38c5df0ff5d54fe57ab7ff25d9162fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87a9bd4b81b5600d9006df6cb7d04f15e7898843ea02b0bf46174e7e57504ce7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32c373da989a94500a5738c7978e9f37a6d483a4c7bdee76ceabe00e8dbbe957`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `890276a90e80ae549e159418abb993a9b6d3fdbbf498547adea8003a1d7bc4c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `041e98ac818d2ff9c4116c99c82c5925a363b615c07055f03368f20efa2d3a7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e70363fb5b05adb1a4662a2346b93412daff40f0a9a260deb40a946ae9c6e91f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f7a2537f20f4ad02d2d9e87fc45b5a986ff47416d4aa90f2d80ae4c6ed677af`.

I checked evidence commit `b3bf2c6` against Go 1.27.0 `src/archive/zip/reader.go`. The method always returns true. The fixed fixture with a false internal directory flag confirms that it is ignored.

Pinned same-package Go and Lean agreed on 2,888 fixed inputs and 20,000 sampled inputs per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/archive/zip/file-list-entry`. Five independent rows passed with `go run ./difftest/archive/zip/file-list-entry/review` and rejected fourteen incorrect outcomes across the group. The scoped kernel audit passed. Scope covers byte-level names and nonnil entry metadata. ZIP parsing and monotonic clock state are outside scope. [Independent control](../../../../difftest/archive/zip/file-list-entry/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
