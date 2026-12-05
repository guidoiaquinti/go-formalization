# Independent review of `time.Time.Minute`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocalFields.lean) · [Comparison](../../../difftest/time/local-fields/check.go)

Evidence SHA-256: `2b221a8923f59918bb32650b6e638759486eef8aef2bace0f41da6eb958271b1`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71fe277a073c3dc173154f0c653fac6f7ea48618a0c3709149eeeabb2fa1270a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db718684edb2df2be5935ee034e3c3620fb887222018abbc1dbdd2f23dca943f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86592c9cf4312b15ced8620e9bc39c1408a986100b063dd72db6906820f65e6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8e287b9510dc0716235583ecb1b431eb4dfc8def33af263481dbb8e15810f45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edc52258b3c5ab3c4b562e366d658c988234fb972c238bd3f616e3790d229fd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14b2d190bf928fd5817709d84a91c5d3fba807051e9957406b4506da8edf5ba2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1312f8da1e89f84e75b75b016c4de1d9a7576093731ecb5e60174e13a7e702a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a24b2100daeeef56b19db1087014e09d7661342fb5115ac46bfdd4a8cefeccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e61689c0d9eed79d80f1c8f55ea9f1dcd2b87ab1795aa50aac1d20622398dd2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff615c539ce5ec4d137b766c7bce29aa6c19256c65c5129403746acd6c354fb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de5d29cc6f0c53ca5e796638cf394da1f0faca24d8a70a59687ecd6fd228922e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae05c6d9bddfc873b62ec180a90424181bdb3715e6692543593808e64fe3b1cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8853df42702a99189631a6147c36496223a0a230b0ae7117555584eac94d40e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `988c90174d4315815857840348ecfa1f89e970fdf28aa6ea6e499ca850039937`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5edb9b33735761e4277eb3c7094dd5e4988b437724b30dc26817e2c3776886f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25744f83a462433886af9d69b53d4dbc32cf68c406cf441e24dc324bb4656d09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `573174fbfd6df80be6f4db90f21513b5127cb98e8fc9716f54c15954d3fe5986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42cd280f3bf2a821acd79c0d1de020a4b4476e5cf6549067162e6e3bf6452aed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f16b14c3f3781c08b20411cc254a51db9e32e83b00bf96e729d4be4e991a6d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa26cd4eb76bcd505ac33e27f56b30491a4eccfb186153b67c4057ba71c97f98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b73f3a227eb1ef5545228b9a1de83c0b9ec74dc4e96be0d1a5c4060526907c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18765411ce1b67c3d3a2726d0ee34607925613ecd049166b8731b6ddfd3414e9`.

Returns the local minute within the hour. The pinned source selects UTC or the cached/resolved offset before unsigned March-epoch conversion. The calendar and clock fields use the resulting local day and second. I checked the half-open cache bounds, native integer conversion, and the correspondence of this field to the registered model and theorem.

Pinned Go 1.27.0 and compiled Lean agree on 3,672 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise UTC, the epoch and a zone transition, offset crossing of a day boundary, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/local-fields/review
```

Previous evidence digest: `819ba78b972c86a006c40ab36443a0ea16d84a159a526b1a0d3bf9d2f272885f`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model reduces local absolute seconds within an hour before dividing by 60. The independent control checks a nonzero offset-adjusted minute. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,672 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `96f506a0a5a1fc45d71d37dea0a09c5a5ba6a09caf314000a8c66c5fe5657c94`.
