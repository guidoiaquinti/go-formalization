# Independent review of `go/constant.MakeBool`

**Verdict: FAITHFUL**

Reviewed author commit `c483761` against Go 1.27.0 `src/go/constant/value.go`. Converts false and true directly to boolVal. The round-trip theorem preserves the argument, and the native overlay checks the concrete type.

Author evidence matched 150 fixed and 60,000 seeded rows at seeds 17, 2718 and 65537. Nine independent literal fixtures matched pinned Go and compiled Lean. The control rejected always storing false on 4 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/scalars/review` from the repository root after building `godiff-go-constant-scalars`. The replay used native 64-bit int codes.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Scalars.lean) · [Comparison](../../../../difftest/go/constant/scalars/check.go)

Evidence SHA-256: `5abd13505d8070060b156d450d5caf6726d7d25e0272e2299369f4275bee9d79`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `91bac475b4410b69909058b5653a7c08fa196a482f905e85c7d17fb963d79f13`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `4e930cd73c720792298a1d91bc7aded4913eb75c66c715275ad6cf13e27d5c4d`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `6083b80ef64044745d4295cb262ae6c31408edf2d509542d33532ba623fce027`.

The constructor converts either boolean directly into boolVal. Lean proves the BoolVal round trip, and the Go overlay verifies the concrete constructor result and the payload.

The current replay passed 150 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Always constructing false changed four controls.

Previous fingerprint `8174f65ea88bbbc277c270473b150ad8c497a32d387a4bee73468e6a249f01b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf69f58634c7f24296e687a66c516da4ee0416c72fdbce9c4f69921a03d2c8a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `179e0c1f8005ea53f3e2eea52aea3b8e2aef298c7707c277f26a74c63034c0b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4191ea677c4077f24f163172af498f320cdeb9f2c46ba239725df2369b5ca11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86f4cc7362af8faae7bf790ebbe5e7f8cd2ef24e1cfea7c9122e24f11a48c575`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f6ba12e8c1dc8a518929479b79d7f48b53506a29fdfcb90dff8e553121ae81a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4dd1da8eef6852d3068d65149b940e26bd8946fee1e510a02a01856203dbe88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cea2f562e233770606012af8c0e4e32fcc46699dbc8337983c8c003935613c7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9a9fae73058da0d09ad54ce1f11beec2e146d5713aaf67bc9bcbe967193270c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1690f4bc7a6ac0d020f55f33126363663a1cb66b5eb23a5c326216ad946e5c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1d7e8167e53a2e3867611ec73a5bd24e459b393316692664b2192b4e6257274`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `402d89857e221a6d974fdf48f0513b46da574058d7fccb54f004e736adf1de41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7587f2a51c7cf766e496f25d24de68227e1eb7cbfa3b0492d46d9b08da400c77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0691ba7ae9a215cfa26c356ccd122ec0bd69e48b85b72691c1b93fdf4a3012a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49da6c85ba9361be64a56497713454b4df8f555702ff9979838e4505d36695b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4140e8da452db68836322c58033ef10db19e503397132226302ae084e6aeac05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `882b13cc992256b781f61dbbbbbf7ab005422c7b5404ed866e7067e386798811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42903618b0bb2796fcaadd08a402711dbd89f61032fdce0b14d770f70082dfb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67d08a04c7e01a1b9926443ae1a549aca5bc30d0e72e466d9cded3d30e72fafd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1369967706bcc8918a8bd94eccff168a591d867c40a3c55d1d4ecdfbe3e49ab0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4187f0871c67b4194a7a172ecabd17c1f4a39a188108169b6cc7c7f81714bda2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a6555c6e9aa325380c3d691e6abc4b150a2f261d297b722e81ce309f2ece161`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fae1079cab0a88719459cf52a1b03e252ac6c0857babca412579fed6e1cad8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1910b7c368d2a8a2815a5e7ad8f6cde01946890e60b4eb2fd050b171777bc1dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27a6bbcb2937a5939e13b24dc3557c3e550aa40895c9378c3370035b1dea0edd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `131be0fe224cdc7eedc792d87cbe0b62866455eed687e866db57aea3d0deba7f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
