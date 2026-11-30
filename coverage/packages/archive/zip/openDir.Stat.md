# Independent review of `archive/zip.openDir.Stat`

**Verdict: FAITHFUL**

Reviewed author commit `669f20f` against Go 1.27.0 `src/archive/zip/reader.go`. Delegates to its stored entry, preserving the duplicate error, directory pointer, or live header view. A missing entry faults even when a separate file is present. The control rejects substituting a header on that row. Native checks that the read offset is unchanged.

Pinned Go and Lean matched 256 fixed rows and 60,000 samples at seeds 17, 2718 and 65537. Five independent literal rows matched both. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/entry-stat/review` after building `godiff-zip-entry-stat`.

The scope is metadata on nonnil outer receivers, including absent nested entry or file pointers. Lean abstracts pointer identities and the nil-dereference panic class. Native checks exact pointer identity and live views.

Evidence SHA-256: `77ac4eb14b979c2c76474523820d6c4604a01a9329b3a5a1b28d0e0a640b27e5`

Delegation preserves the directory or live header identity and duplicate error. The fixture without an entry rejects replacing delegation with a header result.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 60,256 rows using seeds 17, 2718 and 65537. The five fixed reviewer fixtures also passed.

Previous fingerprint `288fe76f86d30584a468f4e8af9d4d0338453b0588f6c5823c2cb61086d6baf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b37a091331f9392db71f431c79f99da3f6a434ac9cf322e9d55ca0e57fbda0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7f0e9937f0fc2cdea3bcf289d2c07d48c6134a0b0004598c6d57534ac1390d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `223f3ecb6d557b0335d85b32367fffd5a4d6e2d8565fcc02cbc54aaf59d38a4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23bfd82170e5657731edc0725bf30baff770f014ee376834208c8366826acba2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `077ee4e182b44e9fd01664954890aa879da956ea935d6065a1a209d37cacb006`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30017f7a91da8dcde92a162a225e289b656b9f1116f59a66ca5bd8a0609821b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82eb776aee2951f4432a4ffbb1594b84af4d810cc9751a64a351ff22806fa2fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ca11d5a2300fbb836bdd21def12e953976994f383649482e57eb8877d97570f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddc6e9c15e7dc39c7eba6b2689138006b049bbcbb86325c06c1d758e9b7e9351`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2a8b2d2e69674490fb011436401c76115a9b0e7dba3c1a929054ee9017f3cf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08ec08fec1d0860eaa132e3be1a76b8bac35221955f56683f424cc032a9dbc3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f50204e47a7e4f3128602e06727ccd3eb35adc11b9e93e46431f20ce737edd2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f0c27f35dd5699c578bd221b185a2fdea38a5824c1510739127e5b58628d7a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54aa98fc9b1cf57d9f368df7a2cb9c101e9975ae9bab6e340cba18cfa82e9c6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c017d7581abd1795e81f76edfad875d0275f8aa952c6ce22ee5fb5bf047204c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f30b8020ee79e3d3d34bc41fd2da3af6e0546dfb5ed8350258d2593e0d87a65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14b012490238f5501e9365a362752b6f699bfac60b1da013c3e0da677b1e4935`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2208d20adb47c9c9e769605fbfc3f9c3f42719126cc1e33a271f0c3c39444f4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a423cfc06794204229d0bd8c54cee2ce9f9968647583d23bd749a8105651648`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ba95f4d15deeca81ffffcca1304ada5eb5a39f436cb2a0a9d54042bcaffd661`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d550b44a5c68e82d37469207ae1dd19138f21996642b526435f478f2d2698d9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e87cea4d18e01b6a64f4a4478fd3773d2c43e36a1b088c29909c8a89ba958991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d246284e9050a7db74f77d019cb1fa27db1a0108cc1760809729ada1f6c89bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0927bf97f23bc117f4cba130a7574a404c251f054f76b895b8dece4cb15ff1b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c92e12c443d63300b11932f79d9f8c4825733042792cff84b02b916ec21822c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
