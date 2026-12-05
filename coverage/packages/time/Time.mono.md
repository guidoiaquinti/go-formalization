# Independent review of `time.Time.mono`

**Verdict: FAITHFUL**

The source returns ext only when the monotonic marker is present. The theorem proves zero for every unmarked word and controls exercise negative readings on a marked word and large ext on an unmarked word.

The review covers raw wall and ext words in the pinned Go 1.27.0 declarations, including strictly synthetic words and fixed native locations. It exercises 18,769 fixed rows, 60,000 sampled rows at seeds 17, 2718 and 65537, and 9 independent literal controls on darwin/arm64. Private methods run through a test-only bridge with nonnil receivers. The scoped Lean axiom audit found only permitted dependencies.

The shared reviewer control distinguishes four mutations. Decoding zero by instant coordinates disagrees on 1 row. Unsigned monotonic comparisons disagree on 1 row. Always comparing wall coordinates for marked pairs disagrees on 2 rows, and choosing ext when either operand is marked disagrees on 2 rows.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/time-compare/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimeCompare.lean) · [Comparison](../../../difftest/time/time-compare/check.go)

Evidence SHA-256: `e7bdc177d14e960ac2a12ec62a0ecc74d24340c7c0419b2a6bdfd5f6612445ca`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d52f0946875cac4b342ef10cbf51dd1bbf0de5c689fb55da0bc136eab60cfc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f97f6b19e696f43e8b98077af404b051ccbfd906a0cd96c0b25ebb515416fb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5689792f20b7c7ba53763d0867aa7eadd56c83851e0ed9ee0adb22c323ed1bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cfc480c93a796fc72b2eca39293b2d237ac18ff7559ab157937afcc05a9a90e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9942a59c9404d5d1edf85a1acfa4cd2d2b9d2fea42139be6ea8854e3ddefabc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0198dad78db4164b30912f7a6cf49dd6ab7540848a43c90a7d6484700875a6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d018a999f56e21fa7185e954170badaf5c525b6aec2bcd5f09ad64f5bcae643`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d88bb9c69e7be8db6692c62c7f6d305ecf039b2c6edb9c75940db7a00800909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18b08a67c282883fab695105e03a2da6918296a7355b1a56d8f243455d98b64a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa8067967f4052afa40241b6a20e52c4583c99ff1ab2d4e079e6c5bcde2006c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41d2ad53f6c6159b2dad1d7f941c11aaa21b1188367d852daa4215936c31bc28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51bd12ae41efcfedbec670686af45ab0ab9cc95f7f3887ee7a883de6e72bbe04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a01c592aef20f6ad6126a53b729229a041662e077cc14a35e3a7c7f65ef17308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5489f541688acf08b335ca5128c4116de1afdef8aa875571ca76ca7ca5c8d072`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15d87ea5aa5f03183eac8ecae120ddf7efb6b4d4a1df878f2dcf76196c6983a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0bea730c5fb0e22bcb08549dd618f8c59681f826d1aee8ba092ff340a121182`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96ba3979cc673ad50d222a577b1056c8dab2d558c44dd74dae019e1415dd898d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c909616a9100115c4ae783e4f7843ce34dd9cdb2b7fc9e64a1a3ee80081c520a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50773e979068b47436a53fa949f6c23e06fda597099ba44af42bb95752355838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed9631422caab0c89dad7e04116dd256509740b6913a6f69799a2ff40b68993b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `306c447f8bd2ffb1b75e1bbd0d4e05158b1f788cbe497a8cde9b92ff3cecddce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bafb0be6ed12714da10fd79a9e7ad10222407025576c608ba9b8132da3f8107`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `915a9955aaca3ab8e9636d88a43cd6048e00a892403152a83cd7502e20337246`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d8cf3df9ca14b9d9600eae10045dd1c6ccc0135f766c6bc130ea0c31f6188f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b029b1d888af8431ee6d5d3019ef491cf0ecb458fd6e4a81a543c8493013e6f`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The result is signed ext only when the marker exists. The independent fixtures retain negative marked reads and show zero for unmarked times. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 18,769 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `512d39247d36e82eac8c22a500f4b2831b6bedf6c7bd5a570c81861fbcc87709`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
