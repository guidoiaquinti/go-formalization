# Independent review of `time.Time.Year`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocalFields.lean) · [Comparison](../../../difftest/time/local-fields/check.go)

Evidence SHA-256: `65e456a350212975b35560d0a8831c2155c4f267cae840cb7ade26a7179bce85`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6337365659c7615d0e1f37b6cde6462d7455a5bd1051947c6eeb692c9dc1f1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68a851c8fdc01fc612c05d0a5b68cf3dc923fce853685dab7a4cf32b35c0df4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec66222d74219e0adaa63ebb226e22d7d2b836ad0e9f26b95e319dad799164dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6085ba21dbc69b5abe57ec9c86da237eed354dad69f53c061a6a2cff338fcaae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f9798e24ee39e38da2b9d948e81309dde3af3d7618fc4e7131eec76adc425d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39f009bfea6995168e213cfe39937fb090b0a14120dc244a23555de991c65240`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bbf40f888535f7ddb7c54db1eed2ac7673b0a6e0466d2c1d6bbe45aa8f39406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04df40d034bb9cddf7706a16ab4547039355a718a2860bde70c9a7c9fea24059`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c0d1c53d3e9055fa397a5c0fbf298ff88441a9c40384434c3afdbef61843187`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c357fe196e1586f0ade8c515f5e103aafbfa5943515d709c997f8a136073a9d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `462b048cc4d8f849d4f031ae7ad6e87ecf9c49306033941fb99f2162f1326a13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1f18d1e25fc67d4ad2adaaf63cd92dc55607bf137406d6865b4a2309a90a69a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deb555afad81238b30a0599e35ed88909a4632c3d0f6fee6be252f58a9e1afe3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71411be6f831312059474ab77798e5bb96e8d61991ca7762dd6629780ead4dbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfa7e144951b1b8fa5562d63de961ef476eee01aa225eae2a0408c2091aaeaaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb94b184baa6d969a90520a1d68c38dfac5897c7e22be28525155255bebac57c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0512ba832f18c6bb861f9ce9ad0bad90e6f804d35464b3306c53c513d2dee8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba2149f08b82fc35e0204a63fb7e94842f9faaa80bbadb73c49329e98b647907`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b9b3fcdd0f1ef96bb9e90ca03fcf677176e65f8797f528d0c3775b40327b956`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e92c4589627de4a38a6e7de4c2b91b1762435733d322c4c05684dbdf750b97b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cadadc72d8f16312d29595bd2dc96b49afcf17f96b2dae16882793d0b5ec681c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f275399b4bd8ab2903e1b2792fd7e4e64161cc2255bd4cd9021f1f219c55dc02`.

Returns the local civil year. The pinned source selects UTC or the cached/resolved offset before unsigned March-epoch conversion. The calendar and clock fields use the resulting local day and second. I checked the half-open cache bounds, native integer conversion, and the correspondence of this field to the registered model and theorem.

Pinned Go 1.27.0 and compiled Lean agree on 3,672 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise UTC, the epoch and a zone transition, offset crossing of a day boundary, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/local-fields/review
```

Previous evidence digest: `d5409d806b7baded0104a83204d9950516238452052025a3683d4935a6f9ffdd`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The year is based on the local absolute day, with the March-epoch adjustment for January and February. Independent outputs include offset and packed-time transitions. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,672 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `b760a4bfdf6c872248afc9c050aa40b9ce83249dcaa6c87b805eae90d0666142`.
