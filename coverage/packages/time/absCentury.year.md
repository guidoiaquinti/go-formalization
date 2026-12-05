# Independent review of `time.absCentury.year`

**Verdict: FAITHFUL**

The source converts the century offset to native signed int and adds the within-century year and January/February rollover. The model applies the equivalent width reduction after additions. Native controls include maximum uint64 century and a January rollover from year 99.

The author scope covers the full unsigned day and century words, with regular calendar subfields for the standalone conversions. Native civil-year conversion is parameterized by int width. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 6,954 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent literal controls passed. Omitting day-word wrap or applying the leap correction before January rollover would disagree with the corresponding controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/calendar-conversion/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/CalendarConversion.lean) · [Comparison](../../../difftest/time/calendar-conversion/check.go)

Evidence SHA-256: `fde05e4edd99dc4e4b27c686722cfc31d01739abc1ee9a7913aa5ed848548981`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `953a8ccfcf6489254d8639bd49db1ef3942806c90dfa00d37c70473820e59120`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ea6d0fb5073e0b3819b28d4b2a5e7835e7c8fcced7718598ca1f1d78918aac2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac4ac69b40d160420a6e892d0bc70e778e2454df416d7ee91c5a6af60feddc44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43c3881a0bd54b4e55cd0d53fca9470fd9ee09975b7a0105267472fff29aefbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `064ae7712775e5c96898df7d679b603a860de06e4d5f8a28558e76861672b227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28a47c6278557cf366b7a56553dad4a9d7f39e7aa760532162c4c81338ae2cf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e2158336a69290670ee3462bbba3c320a982df12ed0a57a0f84b5b5200ef840`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9782196b08d5933b8e9416812b78cde0924ec050181c38ca5ac044b6ebbc8624`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `825edb637cf730c013fea9c18422276de8b2bc44381f0ec70efa99a830c9af3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c429b0b0f6df2bdff51f460da73ccea4c24a4eaabf943758e62cc29ead614a9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b53a651cbf2e054d4c79c7c85fb7e483aeed9e9fbb2179330a41973885c5eb64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fb6cfad06914553e43d68c58fd5226c71617eb5d3d1432133a3e7d6922ad617`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab22b64d011662a217c22b832a8eabc11dd34fed6d961aacca1cd26eb81d2278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `610821801a057699b393edbee50d753c779d1d8457d4ef5a7d7b5e507702685b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cebba708b41ddbcaab0dd0792dec437cc8ce233f750c07b8cebd6ef56fa2216`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdb59043c5f238df6b41944e450b3db023c2e9027019d977f2a0ca4f75a60818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11fc4701f850c40213818ffe879a0473e37a79467040312b86683a616154088b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf7aa21f1cb28cdfc3aaaff2e1a0f8cead15ffe14697972d1b20b3c599c4df17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f35a9e296307d0cbf039ac4050e5909bec8b1d7aa30267531b8084d2cf7ebc3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `331fcc641a275d5306be7637c6d0d85a009dc048c41d6349c3244b3c4a650c04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c92052c3557104e4b615ae4b2bdcf74c945fd96e4567bb7d5f08ee8e27c793d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87efb0a363677e6aa902dc6fe19b7f79a9acf1c9bd421619dee5b52b62222c05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `386b5445c2d9daf2ff6bdc1113313df4129e2e2b615332932b78a527f3ed2c77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db6901a7221a218d9f5c7c2e99a76c65dfbaaa6d10bb64f883ec74882d4a106a`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model adds the January and February rollover then converts to native signed width. The independent fixtures include uint64 century wrap and rejected a temporary wrapper omitting the January year increment. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 6,954 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `dae3151fd644e7ededac342eba41b6bb3065b1ad78af0026e9c4be11fab86936`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
