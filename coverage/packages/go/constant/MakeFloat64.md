# Independent review of `go/constant.MakeFloat64`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/MakeFloat64.lean) · [Comparison](../../../../difftest/go/constant/make-float64/check.go)

Evidence SHA-256: `456613d3cb33869fc080eafdf514210947dcd3f7c19e8ab92515dcc37c52a744`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `7c63cf6f51fc7d378a2a116fd55fdad25dde84db618a7859808a7cf08e007d55`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `f026233b1cf6fd4f0732170f5f718371051c7d829eb827c96cc17f52afd040c9`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `ce0a4c40559bbfe871c6ae45d9ef81c655b4449cc7d6b11e26aab267e28c5aad`.

The finite binary64 exponent range lies between the source thresholds of minus 4,096 and 4,096, so each finite input is handled by the rational branch. Lean reconstructs and reduces the dyadic significand and tests signed zero and nonfinite cases.

The current replay passed 24,576 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 12 fixed reviewer fixtures passed against Go and Lean. The control rejects eight changes, including accepting nonfinite inputs and mishandling the subnormal fraction.

Previous fingerprint `72dbdf3059268076616ab3283c4823b532525e670e089ac3f661ecceffff3e9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b803aaba99b5a11311672346f6ebe8de310fc82d24e6e64aa1ab287a4813665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81bbb3c2730786b278f51301aa6b88596510916f56f35ad46ae82af61a152a17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `091a019046c19883559bfdc2c8d8c51e1492104fe77832688a9276ab2a9a053c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5b19a878f017d2b4aca819797f08041e42c55c0a13b4b33137931bb47aecdbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c328041000f0c9c77e26febc6ff8b9167c5aacd3190b3bcd57a546a043e4c70d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `391399411b48a534467331e775ecbb7b31f9221c5a76dea00ba9f9ff84c6e428`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d542096ed1ff2702973b91343c88e7f4d9b7536b4959c4334358caada5ff4308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5379f508a810ded9413bf84d00bc13596cce59dbdcb904ff86a7fab0194c4a2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21d2758dda9f96c08a6d06be2f341132c53b1af46297b104b3f961ef31c76188`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2ef8c3c5ad35f694a64a27d152561c00870b04ef62d1dd392d961d84386ada3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3253835413ddaaea5d805b7d83fa4e5d50e7d744e8ccb160851589fc10dbdf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `359621562da2ee71e09b39bb854d767801ee11f64ac5fc0e3ad3d397c37aa1f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abda4c297798ff4d38248afc29d966965cb79cd60cf2df23314d00439613e22f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d037d005dc364322090207b7250766d0e415b1ad0f7e74a0eed41f465788f28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0438111a595a973fa523f93a0479c687cf18345960b2ba3c9341659bba5dec49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e7144087dc3fc1d7c3822a17672d03d8f456d5a9e66c3b26171d8dff3ba5eaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd27e688421bb4b66194858be28775918aefe5c0bb58c22b35225b8523c9936b`.

I inspected Go 1.27.0's pinned `src/go/constant/value.go` and replayed the direct comparison. Finite nonzero binary64 Frexp exponents range from -1073 to 1024, so the source always takes its rational path for finite values. The model forms the exact dyadic fraction, reduces it and restores the input sign. Both signed zeros become 0/1. NaNs and infinities return Unknown.

The pinned Go, Lean and independent big.Float-to-rational replay agreed on 24,576 fixed words across all exponent fields and both signs, and 60,000 sampled words at seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/constant/make-float64/review` checks 12 independently specified Go and Lean cases and rejects eight output mutants. The cases include both signed zeros, smallest and largest subnormals, the first normal value, a negative subnormal with a reducible fraction, both infinities and NaNs with distinct payload patterns. The native check confirms the concrete rational or Unknown representation. Pointer ownership is outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
