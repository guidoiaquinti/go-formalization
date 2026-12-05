# Independent review of `time.leadingFraction`

**Verdict: FAITHFUL**

Reviewed author commit `734e225` against Go 1.27.0 `src/time/format.go`. Consumes the whole decimal prefix while freezing both numeric accumulator and binary64 scale at overflow. A long zero run can instead grow the scale to infinity. Independent literal controls detect continued scale updates after freezing and clamping infinity to the largest finite value.

Pinned Go and Lean matched 7,920 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal cases passed and six mutations were rejected. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/fraction-components/review` after building `godiff-time-fraction-components`.

Native format words use machine width. Fraction scale is compared by its raw binary64 bits. Generic fraction parser scope includes raw byte slices with capacity equal to length, with native sentinel identity and no bounds-panic payload comparison.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FractionComponents.lean) · [Comparison](../../../difftest/time/fraction-components/check.go)

Evidence SHA-256: `2121b9d7466a173e04ee8d4455034a646cb1ef10f3b87a4e8f69fc899af17839`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ea092ac1a34c4ffee5d5674014b9f373da340f073c6c82e810304203cae929f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14d147c7971ba2e7ba897d1b060a9a30d6995950ecd06c526c98437bc0c4f46a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f73c2dc7fcd418f95c0117007e793d953706d1c641130b83f8c48d383a9d539`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffc3c27568a144052564c5039abf36d5e14cf77225cb1976001dca7c352bdaae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40570802b0bc9de843a3631a40810789dc5c507e2dd7f1a01520967bfa4d9104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36af9d05456425d7c110a3b0e202863cc9b577db0ab17872771f3a75777ce4cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bfda3196041fa34169c64a9f621b42185953b8972173e64f9bfe6856d07c51c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cbc08d484524f5b2055f4047b4c435a53e98a1e4eed3830acc307d85352111a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a55d455ddc8aeb9f24d3ffc0431fea6185690c7ee24e8d4e49111ccf42d5955`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a77df58d90210a93d8e6cda1caecda7ec5ed43e9e776ea172e4fe75eafa3044`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e28bc4918c5d2b0059b38d7cb95857f48826dfbff813a114c04d6ac8188fbc75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57edd71060cd92076cc7d91c82c39fe0a36dbd206dfa1a418d56b309b6dc03df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `370ac342547afa6a4ab016c202ede235120bd47ab385752e82334016d458ea98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cabd9c9c410d27b2f196263c38e5e4d78766535c8941672ee90ac906af5097c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cde7becd94ff5c27da6836f3f4a4b6f9777e4ab62d3561a0310da83099ac9539`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `962cfc13d306d3da6848a5927f6a400de6e522e925eb3bc671eaa1ad9e6d6c81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a4b31d9e69d34c56175159131e8fd96c07598ff95f2a335fb80012cd63b0e64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eeea505eb42fff05b7d505b803fed0fdca2175bbae9588055228b700d1203602`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9416ecbae1227ad690692899101e9f3084294b9dad6c59f2722075bd82aac112`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e300965c16c1c958451f0ac1f29cb06bf5b0cb7a20186a641b51d868613252f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `697c57b83a1f02b19cc0bdb0f9013261ec96b2772d635653891f8511c4f81f34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `722096546342efe83e7a524f16eb4bfa2cdb4e6f61cef7f63a446520510988f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a210b33c880850b80cd2e81a6ae29f9cbec6c8bdbcee2a24daeb29da61b59271`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model keeps scanning overflowed decimal input to preserve the suffix, while stopping magnitude and binary64 scale accumulation. The fixed controls also detect replacing overflowing scale with the largest finite float. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 7,920 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `fbc9540b45182a5bbc43867218522c71f47ffb2ef4cb2a43f6f4a21285349d2c`.
