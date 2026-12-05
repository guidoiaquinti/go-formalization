# Independent review of `time.parseSignedOffset`

**Verdict: FAITHFUL**

Reviewed author commit `53c6eaf` against pinned Go 1.27.0. An accepted signed zero consumes three bytes before a UTF-8 suffix. Empty input triggers the pinned bounds panic. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 1,324 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Eleven independent literal fixtures reject twelve incorrect observations across the six declarations. The comparison uses raw bytes and the host integer width. The direct bounds observations track panic occurrence.

Run the [reviewer control](../../../difftest/time/zone-lexical/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/zone-lexical/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneLexical.lean) · [Comparison](../../../difftest/time/zone-lexical/check.go)

Evidence SHA-256: `5909c507019287c9fa0dcbef905038907e4c67ba80c2bc3f23144287e4252335`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69661d382b260eb3d5b05f88722a7cc5f8a07be74651c8269f5171064b2ffeb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6a6cbb7714a2b8e48ea02c71a2232e4cdb1137d5ebe388281e24b2660c860fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b45983aa4e1a39d9b78bc16320195aa9170adb9e7931b003dbad366e208606fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `263433d496c005cec48208a49caed65134f416b00ab7ff077b71905a562b2043`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2da2217ab5e24695329496dcb4715f923de3a9ae1bdfa8fa3e0df5fb833261e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7ba930b8a56d0165133bd36665af1867c1027e228101441829e80dbf3c7340d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `251af471537604ab551a52915ca8b51b1fe2616e2e5d08acb9a47e7e610cb11e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8207e167d8d704aa6d40cd82a83f29d79f61da411a3820bb1e52668abed7d1c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d22883711bf4b954f3e1e27c971b69d5e67fc76a312b50668e61a56a2c520a4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `168a8f8501db65c6893591b0849095f53894b75daef763e14a406f2f1a01c998`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a019c403a7f342202fd4ea6b157e6edda09554e335a6df4fe4535dd0c755570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef678e5575afd677fe203e079461f009cfbe703762c559d2fc8246bd7be3e3bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d5d9de72f3c13670fdd7ff9adad10db4106f68609a735e94a2423e526b44292`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b882e0e2d01f1b9285628eb9a70628b672525ee3ad47ec0eff7665b14a3c8956`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77aa6a252f7df201ee14de5aad49acc8a780ec16423950e6fa62bc5da0c66458`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f431555ef871e5cd8ca98ad6abef052c66fd2f0f218bc87f9462f77155ce1900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7980c47b8df6502cf980fdc0d1fa986fc143e827e1d02bd6fbf407e4dabfdc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40a5fd6afee786bfea425eb566f23f30dab4a6c019521292298f8fe6093498be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4943a37d3ed3553f3020a800318ebc034a753c7bb842fdf510d4c9c51a9a486`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96da51b6282fad90c56b58b75a19e8ac4be5313818bd0fc21547813c5a6c5203`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43adb7e7400ef8c347eae0b41cfb9a5d8d154ac61e38cd7696eb81282340066e`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The sign is read before scanning a decimal prefix. The helper accepts zero, rejects magnitudes above 23 and reports exact bytes consumed. Literal controls distinguish sign, zero and bounds behavior. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,324 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `d37c83292c18b87eae500c0276c51570386d530d46e55770009491c3dd2bb8f2`.
