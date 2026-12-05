# Independent review of `go/constant.boolVal.ExactString`

**Verdict: FAITHFUL**

Reviewed author commit `c483761` against Go 1.27.0 `src/go/constant/value.go`. Delegates to the ordinary Boolean rendering. Both Boolean values retain the lowercase spelling.

Author evidence matched 150 fixed and 60,000 seeded rows at seeds 17, 2718 and 65537. Nine independent literal fixtures matched pinned Go and compiled Lean. The control rejected returning the uppercase TRUE literal on 9 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/scalars/review` from the repository root after building `godiff-go-constant-scalars`. The replay used native 64-bit int codes.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Scalars.lean) · [Comparison](../../../../difftest/go/constant/scalars/check.go)

Evidence SHA-256: `5585b923961687666c8bb233408548a39c9bd36d9d6ba1bdcf0027ad7bd83f04`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `bb6adf201dc8486464a750856dce92de3fd97443bd7f526a44cd248ecf7eb7a3`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `226ddd2e794c1e161b32bd42f5429ba126f169f9132c6fe61c338279896862b2`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `54bcb846198cea1de59763a6393da289da9259d63218af3cf72466606645b802`.

The exact method delegates to the ordinary boolean rendering. Lean proves the equality for either value, and the Go overlay calls both methods.

The current replay passed 150 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Returning an uppercase true literal changed all nine controls.

Previous fingerprint `a9f070ac666778bb9ca0c1e526e489774ebdb47cc6e3c7ae5d92d35a25dd01da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2d1b78149d016d7fea7ffd764c601f7178fc74fc0171d435baacf8b75e982ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ae7f476ff4b9bf1c691ad8c03bef773c4d78848453852abeb310f7f054aa853`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8509b3030529d00dfa476af132fbb33228093fbd1bf1cba3aa138d2df1abb8aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f5c12d5f65de4311842cff42ee1eabb2bcbc8a20496481e5af7309a84e81c84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82763abb4b1bfb166b917ca8b4eec1390f5712bbc9d61c1661d62b4696b4c6f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b9778887d02a906f0cfc6767d5708e8affec5eb808dc00289cdf148364f7ae9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `477dea9b393c1af0bf36298b4041d93a481fef7dc2d57215fd36a9810577a48c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88c78137d7c5b1700642af5ea1823903c012390f6500bdc9c650c349d370334e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92e6c39e350f80a30013a18d9867f0c5b7b7754ff49561abe9b8bc15e9bda5e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdfc376c583a1ff2986b879d517b0fbf41cc07b5b2b01f8034e810c4a0f113cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbf5ef556349259793922c9fd6aa20be8cfb5d5b0ac95000483ece57cd8e93c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b44134efc2eb617adb63b254c53a5cae4214838a2d7d7cc8f4c8bd95d7972330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5f1d4ca641ea6eb717837661ed84f4577b25305643d684b01543d10bfb03827`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d100de49eb2c53c6968780e15346b05de4921ba79feb18a66a8f84ee85101dd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee3fe86ef45b84b0f275ca10f4aeeee7389001c23f82cc6d32e72f8e4b3df1cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1558516d1abbb11bf6c623bae3cf6d7cecc30bddac3d4b1ba06305f9e1e1fad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b45637445201ca9785fd6c1996262e422457cc3b2418499bc80b80e4215fc7dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e28a98f0bbdb9735bba36398bb3471689a81d822aaf05f6acea8f189dd55ccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61e22a01e10ba22c642034d4e60b1b802ba3a847f2f6703faad6ab8433d66617`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3771acf55fdd619e5f5c031a1ccb688dd3c0cb6b80294766034ac021442d7fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31df60e986ff1acca0d2aaf930ecd4e38106d0d0d6037668c24bd916d7477718`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7894be59bf8921da483ea9ecfddf7d3eda38d3b41bb0eedbb6937a37f5b069a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e28a85d4e04ef50815a5ed9170cc8688592000694eeda4ebf8a664033d8dcc5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `673245b476a63ab435ae0117f93d2fbda832dcf367738f21ca1f9e4f6877ab65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `349c33fa755d30c4883a7db6a2cf18869f02d18e2e0d022a8e7117d5283e94f3`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
