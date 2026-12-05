# Independent review of `time.Time.Hour`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocalFields.lean) · [Comparison](../../../difftest/time/local-fields/check.go)

Evidence SHA-256: `00a81938126a94e33f9837ae163737e739e24010ac1134dbc20c458eccb40b96`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1297333dd78791103315688699ae30d3c1270c731b08e49d181921a5106036b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0b08144a265a00ba0cc8c190ed871c8bfa454b357d39564e089db25fae73791`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `228a097a9afc03ce45c97733d1d9532771633b98b3453cdd36fc89e64d8af334`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3004dc83a0d540afc5556d6efc8b6aaff2928ef78c3a0a0e2c4130eddd2eea2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be4dc14302f0aced3bbf83db44e1a467f9233a4ff0e07119d2adf19f38671ffd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1737b4765992f28a0c7683a522c6552fcc6dfe2c5251d306c70cf0bae4ec2ec0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03b78805a7f4bcc94a773a4d3a7f79ab9b07e2b60a76890b61869f09205b5a7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79c90ab5cde7dd2599cebfb1cbb941af00783a3c4ef116b99a7b06d95c709519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9aa26e3eacee9f164c2ef4636825d1bc46852749ab16146b274c00624be537ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd0bcaa1ed2a9c04c6555b887d6ca9c6b8430f50de4899dbc9826c150bf19d3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `635f560421489a689d092ad95529dcd24aa817e3ff71eca0fea4c32bfa25550e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c990f47b98d306c819f03a6836ddfdd61ec6af3c1f77e62d8cc42de9f0c81deb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `000cce8c141d19ce307a3a400d35de5548ca7f31c714fc36e4120b01bc7cc278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9e069f62ced1010bc46cb3d35e0f502a467b80b2ea68ce09dbcb3d54c094e75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `884ffc7f0c0c0835d1b54d69e0b427f02edf2eb4f3857234741cb5fc62f9a080`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17fc770e36b382fd1d92eb983954e5aa8a17deec02447d01269a2d7c8cb50198`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `987175476d0ee10a35af28211b64b281cdf39bcbcabbe7dcb867e769d2a48eb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `898eadf6ad7486686b5427c0f1cd44574a69dd8151bfdb0e80df1e76c3479b4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08eedebf1e4fdccb21bae72fa15a2a1ec9f8eace59f657999ba741655069437e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b074c7050a9418a41f80f6638c886da03d4b3a948c0fc7342a8bd3c118219193`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8476dff999feea446a068e51e88567ce379661241bf96f865ba29b4a70ced48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3830e226758ec5dfa132dfcf886c248b564d34a99cacd4bd2410346db8d86ec4`.

Returns the local hour within the day. The pinned source selects UTC or the cached/resolved offset before unsigned March-epoch conversion. The calendar and clock fields use the resulting local day and second. I checked the half-open cache bounds, native integer conversion, and the correspondence of this field to the registered model and theorem.

Pinned Go 1.27.0 and compiled Lean agree on 3,672 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise UTC, the epoch and a zone transition, offset crossing of a day boundary, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/local-fields/review
```

Previous evidence digest: `82823af91d971a47a6e879cd7761d1c9c8df18f799002eda2a2a7baf211547d6`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model reduces local absolute seconds within a day before dividing by 3,600. Literal outputs distinguish unsigned and offset-adjusted coordinates. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,672 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `a6a06b661471fc17b5d215a5058ba245091fae3ce4a78ad5007c31cde1824954`.
