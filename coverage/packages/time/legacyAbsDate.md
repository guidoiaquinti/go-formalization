# Independent review of `time.legacyAbsDate`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneFields.lean) · [Comparison](../../../difftest/time/zone-fields/check.go)

Evidence SHA-256: `359c10bd62962448b5621e8eb9c5262bd21c3517d75242af4437158850e2fa66`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d63c1dbf8ce5379cc7e9c11d2b5c64e38ece72788074bdc8a92f48185789e7e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b39832882a4b4ce071626f8559fc593311d7df48b8473e4f4bdd7149fe78d236`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00f6b1a65296c96264a533d301a80136aec68d7917d9265b9d4f71a4e4efb1cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `610fca44e8ef9e7d5b2ad72aeeea23e0155af3cf2cd2dca2bf17cc57cba1c0fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0c08863f1726209d93ea3a4e687b5f4aea684d94182235ad104e516a4801f6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b82a2ca0e603c759453c51f011d75056ee73b69cf6791cd567e5f5b778c29419`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50ac79d1dc1f7a01078954bd5e478390e3961a2706944aae4961806ab004fe53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c51d409f6490ad1d16e0b20e5b64d4ee7647656933ccfffd55f24d833f274f45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdff3c61a01f5daf68200f7c77302db7355bf8b2660289a8d7bf536c49b3eae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f1b0f849f2ed4b41940aba527ddd635143aa6b30c7f503dc7338d2ca4ec60f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a78b09e9199c4796a8d0fae3d418644117f78ffec40d3b89a9291bd94225ddad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `616f209e9339e61c848571e1745eeeeac2e482396f466c0079108b60de9259c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d928da7a6e9c6a3d21fe1e46c2ff11d8e835d1cf7cb7dbcbbcd3d9ce286fca5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0532a92ff59ac44b59e232237331dd2a1a8d3ab2f13fd89428db0329ac817bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb87dfca141f4e0a4e5970fc5762ac6164c494791483d374f2fc060f993283e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba067b76ad4cac3029c8575d52cae0b0aaecdba2bbe9cd71d9b90268dc461fd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1086fd89553d98b7df1568b7486f825bd92de303e0333d5ec1f6535b00cf1f9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `475609c576beb34fe301ee38a4cff360eea31cd2f355c56a704ac92a0f6e95f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `954a7185f7356f24cf5986c3d87efe8914737bd5baca8bbe8d72057ecd2c8117`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `370b0ee33fcb631cce4f64bc38939e44210aee9656122b2dd35f4e88a2b8be81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fc6b1148de1aa78f03c55495d5be012e173f556afc0439f4b582ce4eb73f7ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `121f71d824fd66a16f54032fcd067a286bcff02766b556cc915a553872c3c2f4`.

Adds the March-epoch shift and returns local civil date and zero-based day of year for either full flag. The pinned source uses the resolved location fields for zone queries. A missing bound produces zero Time and a finite bound retains the location. The legacy functions convert between January and March epochs modulo the unsigned word width, use a zero-based day of year, and ignore the full-date flag.

Pinned Go 1.27.0 and compiled Lean agree on 1,452 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise UTC, the epoch and a zone transition, finite cached bounds, sentinel bounds, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/zone-fields/review
```

Previous evidence digest: `863b9a9c2d1c1ddb7fe50ad3df4046ebae9ee63674aa7551841c4b59fc75e195`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper adds the legacy shift, ignores the historical full flag, and returns civil date plus a zero-based year day. The literal controls distinguish the zero-based ordinal. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,452 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `834d6b4c2eeb51a7d7226fa2d1be1e91573feaa8e547ad4b28e80bb044955646`.
