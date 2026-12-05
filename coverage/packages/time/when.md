# Independent review of `time.when`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockRuntime.lean) · [Comparison](../../../difftest/time/clock-runtime/check.go)

Evidence SHA-256: `317f6811189fb7b64c74ecc6f96530a447993e694efb1ae09db0f75fb99f0745`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ee10ecf2e0573370321681abd4c845f5a0f1e85c26baffc4807cd5a399fe447`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f6fe8707abc18cd9c0f55690c1cfb8d59e34156f3691d315ae1da5b177d96a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c43b009cf2bf097dd1c9978fa1fb0b79baed4566fe49f15d4b3c92ec051903f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f64b7e57a609a9f2c80997f2d91fb029d3da03f0d034a455d0d39ba433134f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d771cc947708bce9694ea9c605d3264dce126605a712db96cdaae405f80f58e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `363e4d9e228f76ddb4b221108eab86fb8e295c91da3f49777a298a3576c0eba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `028748e4dc523e2b60e994ef3745db8a1db07a5bfac86c60101e8755e8c5cf24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d0289713715a730b0db567d545d28de825a767c02a9312d47297551aefd3266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04279e26768e830d589f73d69fdff1fc89f2f070b34b2fd377c5c7afbd92650f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb56e36c5bd926c863df22ba4d9eab5486ea22ad284598cecc9b8bc2b9308946`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28284c9327d193d249551e9d343982a8f0eb28150137c9e6da405b34da43f0bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d26b921c60a618cad7ceff85664ac1dd195f2b523120bf8c1ac79afe3b4b6473`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7984c09fac620cb7ed7363dd0823cbe089598c2eba62aec508494f5dd6032cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51f35d7439d7b541b9a989a09945a24290ea575d64524138ac3efb613ea9a5e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c460915557663a9d0930556dbb2930429dacad9ca05a4910a0b7ed3c3f20a32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4a22ea5cd8bbf1414129fc032ff7768323f5c42ad2a3ae570531de898479245`.

The deterministic positive nanosecond clock is returned for zero or negative durations. Positive delay adds to that sample, with overflowing positive deadlines saturating at MaxInt64.

I inspected Go 1.27.0's pinned `src/time/time.go` and `sleep.go` and replayed `go run ./difftest/time/clock-runtime` on darwin/arm64. Native Go and Lean agreed on 588 fixed and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/clock-runtime/review` checks five literal observations and rejects seven mutants across the batch. The native observations use serial fake-clock advances inside synctest, including nil, empty and prefilled channels. Platform clock sampling, asynchronous scheduling and runtime timer integration are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. A nonpositive duration reads the clock unchanged, while a positive duration adds it with positive overflow saturation. Independent controls distinguish truncation to zero and wrapped overflow. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 588 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `af616f7a2521a2c4439c5c3eaef4735aecc18c2dd0a60cd03ea46a899282ba1b`.
