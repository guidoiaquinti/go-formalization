# Independent review of `archive/zip.fileListEntry.Name`

**Verdict: FAITHFUL**

Evidence SHA-256: `4814fae1063c2bb3b44ac45b552d9a3c807c9265387a800e95459f36b77387a3`

The accessor uses the element returned by the low-level split. An empty element remains empty on the double-slash fixture.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,888 rows using seeds 17, 2718 and 65537. The five fixed reviewer fixtures also passed.

Previous fingerprint `8ae1bd020bae6152f48eec7926b919df93480eea734214a700566adbdb69f196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7cf3c2d1cc29ad380f61d23bbfb836ae37467a9beac1d692d21bb2021e94ffb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `376b3292de076ff53b53cb64b198dfbe9113fcdff8ce3e1986bab92eea5958c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d52c888dbc47c10af600d13bffd65017318c707e705f8cf49246b7a8e236af44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97b189d2745aa0ee0c01c84121ebf304a52de7199c168ca99e45078ed928afa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d59dcc14397ac7712677e29017efbb4b66ed734e0c7edd94b2380e64a43c9c64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77a1dabdf58ab5512b27e5bfaeb58542256dba35e9de5527d8f5eb504e5db653`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f9e559274465a6803d5140ee2acb30f44b8426f1369ff42e03f5ece1c27b335`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd202863dd0a80975120dcf72b5ac5c951881da95d3a4c11007ec2c697464a29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ba73a9fa24e04ce9a2ca906a9202db49f67142a1530ad39d0ed3a90549f68ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab08b188f4fae3c22b4f731f6114c456a4a2868facdf1283de12c3b009322f23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e214a8399b7fef35a9912b745fa60f558ab74d527a8fbda04a14fdbb84c80bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9018e05f258ae41f80beed24e9bfe243725d9ae745eb3c35d1fe781d7321562b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `192fb4ff5fd9e856f80613d674396c7fb8bd6a87763ad4cbf91c7888a33b383d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74cedebed6a6edd483f27a90755a41e17d7c188e18cafe72893472ce42f6561a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7dd693e8655f2237363bca135e3171ec6f7ab4398dad088fc99637a921d0c22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8acef6b53d1d4643ffbc8db46124d7b0646ab1f21fddacb43fe439599fe9c03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2e9ce32ee1f6fa4d260f68450671bd8253574a84898c6a343330f3eb8e777f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c84dc0cefaf030b47df16e5c2c7a8610d49c899158d9ea61ef895a521a6b5fac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `063e4c23f84c065f99efa332a2566e758cd6d7baa349c134a62ad892d7142a5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86ceb89d45f43fdf50ebaee2713900c800cbb70c60966b460cb731552c71550c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c404ee188d9744be99e8b03f2dc44fdac47acfa78c99987c6a0e6cbdc17e6d92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ec4cd94e2691ca4d3b8cbc82eb633556a2d7ba82e7dc40208012de69fe3ebb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a60d3e5c7f79a2fea3449ecd1a370ec6f311653f8f0ae8b16f8b096ff53cc00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99e66bd24020687b5f7f232c0f6280eb95579547d1fd01e8fa12fe8495e32a99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aa789addd3a138adc2232b8717f1f4e3c21fa5c3a10479d7e7d2a90a07af025`.

I checked evidence commit `b3bf2c6` against Go 1.27.0 `src/archive/zip/reader.go`. Pinned source returns the split element verbatim. The controls distinguish empty elements, malformed UTF-8 and an embedded NUL from a cleaned basename.

Pinned same-package Go and Lean agreed on 2,888 fixed inputs and 20,000 sampled inputs per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/archive/zip/file-list-entry`. Five independent rows passed with `go run ./difftest/archive/zip/file-list-entry/review` and rejected fourteen incorrect outcomes across the group. The scoped kernel audit passed. Scope covers byte-level names and nonnil entry metadata. ZIP parsing and monotonic clock state are outside scope. [Independent control](../../../../difftest/archive/zip/file-list-entry/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
