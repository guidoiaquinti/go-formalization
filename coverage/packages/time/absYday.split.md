# Independent review of `time.absYday.split`

**Verdict: FAITHFUL**

The source packs a linear day calculation into a uint32 word then splits high and low bits. The month is absolute, so January and February are 13 and 14. Controls include March 31 and April 1, December to January, and both final February days.

Within the author scope, absolute seconds, absolute days and century words are uint64, within-century years are 0–99, and March-based year days are 0–365. The scoped Lean audit found no axiom dependencies in the six registered theorems.

Pinned Go 1.27.0 and Lean passed 5,124 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed. Ignoring weekday wrap disagrees on 3, reporting standard month numbers for January and February disagrees on 4, and applying only the four-year leap rule disagrees on 2.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/clock-fields/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockFields.lean) · [Comparison](../../../difftest/time/clock-fields/check.go)

Evidence SHA-256: `3d273bc6eb1077d097beba2da40ee9e200c6691f7c50ac9f7183e8ea6b26516f`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fc95c2b81af5aa8d8a3bd3b6a79c823e2f1250f2bf4457cc0d87f4874af51e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c3d30f07be241c3fdb7d425feea122a608d7da0adbf0cf13a5a2d12035b10ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `844814f2d4f810b10074e53bddf8a400ea446e42cad45fdd5b0fe71433f14443`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03a01606bfbfe8f8a3795f1b4945a1d645d0e9fbc5921cad67bd66fdcfe82058`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8cedefbb572584849a79082a084634023fdab48a8e0f006a8d7fd23fae902ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c16f7d9b48b24ed30d60f69a8e3e23ebf8558c68db7882c9e6235f5da13dd2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6654f9ba1559deacb9f7a13baa69c0baf3dc01bd94e49261a4eb4ca93c9e5c65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2cae73df35b7441e750d78ae452ca1d05d6e78046aaf434e528a8b75e9bb2b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46239d079e8086f0556db8a679d62ffa88e602c529bf58231e8bce721236a87e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce8bcaf9ae06234acb611f37772d02ba5325354be5e270029f455696bb69d169`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10ea24db97a5325a2bba8efb219b8e0906a2cccc8bbe7799912b5e16e3daddff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b813b75f79c9d1ebb5de37a5c742b6bd0fa4d259925e54280b46e10501614a96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f559e859ef990a98415dcd37abfdfde418119131e7dd4425430c9ead712fde4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `553543c7eb01cec15206fa4670ddf90694b588f8dff0fce7e252ffb959a3c977`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08963da24ebfe33ed519892a86854669a44f8f636d57f81590ad1192a0e78437`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b8063b7d4b01fed02848cc6b1cc86b053ac03843249e1f36cef0a037c8b6121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3042afbd2df219bd502a1c0f8b763d390525522e779b61ba0cfae095e2b4eaae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ecef1ebb3baa58ee1ec98a9408b57281c98877db7d13adc05e2e2240cedee71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `272c63b52f557b734de7b736454956846c1312d7bbd500b96d915e070d0d7e5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af0fa255f8543d8151c004df034feae63c34b74c05a1c59d364f0c183aaf29b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c4585ca5e368a12c62e2c811437affc1449a9519ff9eb4a030c0ee4488da1f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3675170ae578800cd03a85b136a9f25cc682d114b444fd0c76c2fadedc67c660`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d7fce0dde9013d6e2d40bc5169511dd5aeb3aa6e9758d53eab4676ddfa2a17a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `305fac33ede3137c6a1db3904cbf3f6ec5fa17ec9d81e859da311a687e987f9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9d00a4bf0129652100412a37acd26c387b86cb72e1c8fbfc6bf34961efb6714`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The fixed-width multiplier yields an absolute month and a one-based day. Four control rows distinguish retaining month 13 or 14 from prematurely converting to a civil month. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,124 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `2855d53312878f07404e3df13d1481455f46cf6f0384a05c21be95fb830efc4d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
