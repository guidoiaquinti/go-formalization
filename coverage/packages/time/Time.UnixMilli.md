# Independent review of `time.Time.UnixMilli`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/EpochUnits.lean) · [Comparison](../../../difftest/time/epoch-units/check.go)

Evidence SHA-256: `f39f991703b9a6a66b2b90572654dbf10601b3e070e6fc67e1527e381bd62d96`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `360dd145f1a27e0e873f6908d3aa057205960b4b9fe2013843da0eaa571c8054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c23899efdb6ef08e954fbc393acbca7b39b5763f887002cc29bc01f161371b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf94cdc9ec861b55fd17c5dfc6a5507a51a2d0b401c7c619748cf03a903535a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33a2a4f8052007602fd226de93e1298573e733d05eb42b7ecf699420c63a879d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9de1c58fefae1d9a14de3df52ce84663df4ec910a5814275ac097587fddc01c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `154fc5b0d9a74689fcc5a1636807d58ccf4db24be74a65ea3ee1ab9f894a61bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1757ad86d69628f95c111d88a4493c3b4c178067712f59c400d8355822e9b741`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38bc339763cb1576e25340d7528dc5103b73a13f1ee3d306381c41909495edb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6cb79780dfea3ee9046432a4dd521de0f0d0fc55819005811b409e9536eaf58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad870381b99fa292571154d2c8eb7f63dac9c147b4c5bbbdce015da4cd402343`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7f93914ebcc79efe847ca0638db70e4c49e262e9f98fe32b95a8e2a661b24f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aa923c4cfbafb3dfc2d7cd83a0c3912be704a8c35ebb13a1467ec6f63f37e7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b2af0cbbfce592c3143fcd4963f996ce1833f1fdf9cce7ed66fb24d69463021`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f1bba6c21fe6c64e4fc857d8f0f2045e0cc6dc24315f4a4880f96d77dcb8406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cfaff092eda1f49069df2858f4f2deddeb5a39db982abcb0d5f1c379aab9103`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f25aeb187bc5564676aee58712c3c10ea6149bfebb648b679f29d28fae0179c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6362cd58a6ce63accac64478531435a5fb31fe5f61a955ebcf9df236eabf8476`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90af733c9cab6d94ec9e825926a21fcc4ad0fb093c5ffd05c7be68c8ace1dd39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `899ddb2023807aadbc74f8dbf3bfd2ba8f024bc38207a0bd58a970a74e708dda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f249c23a7d917931b738ab4d627afebc2c15c3f9e788d7aa128f9a5002e85e98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e9d36b45fc070afd06198532fc0450b0309524064948cddcd6eb3b7e2e8563f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f69b4e9e84777215ee447db2f447f2536c99c03c4e456d6962d9cb8cdf33f154`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc35cd2f05fb7f3bbafe9b6c392f053aa7405267437ed2137b7dc1a9adb24ce7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b090d5f370c85140a8b234495fa3bb54760aea0121e291c88f2e1528d76980fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `148bcd2762715c5e49281dfc79601324332da5930c584f53e56ea54f0a05317a`.

I reviewed evidence commit `ff84bc7` against pinned Go 1.27.0 `src/time/time.go`. Pinned Go decodes the second and nanosecond words, multiplies seconds by 1,000 and truncates the fractional contribution. The pre-epoch fixture distinguishes truncating the nonnegative fraction from truncating the combined negative instant. A raw high-second fixture checks signed wrap.

Pinned Go and Lean agreed on 2,560 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/time/epoch-units`. Five independent native and Lean rows passed with `go run ./difftest/time/epoch-units/review` and detected eleven wrong outcomes across the group. The scoped kernel audit passed. Raw words outside public representable ranges describe the pinned implementation. Lean tracks time words and native comparison observes the exact Local location pointer. [Independent control](../../../difftest/time/epoch-units/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method scales wrapped Unix seconds and truncates the nanosecond field separately. The control distinguishes the exact pre-epoch value from truncating the combined negative timestamp. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,560 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `e519e25dfa1dbb9e9443c41663fb1bf9944ed2c581074c9e5c7a5e8dbd313aee`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
