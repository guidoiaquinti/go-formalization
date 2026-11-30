# Independent review of `math/big.Float.Float32`

**Verdict: FAITHFUL**

Evidence SHA-256: `37c398d13517005d2a24b5779412a70e227559511287d5d4cdd532d06d076615`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0514725fb653a8058cd3c92875a7c20382d05a2b5bc13f8c49a1545af4b940b0`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5629779067885d9338a3f17972e66ab0f285ca3d657fc554980e894b30a4c62d`.

I independently replayed 4,320 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `a01404d41d8c9f62e2c7685be15861da0844c612a9eac549eb3708bc8d390ce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7baff29cdfb1372a36f4235f97388febc6bd0470362050c4e7612809c36e9bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85b815f79b7eaae8823883170bfec5729d5fda4a196b7eba782053d460795cd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5da7f1cc77dc608c9285e39a24327edb12fe9c3b0cfe92583363e94d8b40bd2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e82e8a7c37ed238e79335cb8d90681799c8deeaf92bde1726c800b5a84f1467d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a6ec9374e24a4af0b541eea7ddf296374d7c44cf1f00eb0631bd262e2031ef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2c57569498868cceaab3a9e3e7512e2749f0c1cebd854328affec06d8dd0058`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8627d42892fbe46b545687741baf29c1dcea59ad0af9b57a9146482eef6428e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40fed91c576503907ceb9ca3275e1ec302827408d38777f1ef32ac9936abc77e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b307f47f64964b60be1049dd59ff684aac93f1d7782d4cdbf7c464781d576fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecd9fe7f4545b85d7a9f4d4c0ec019a8b145dcaf969693fd867ccbc5e8fb62b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af9aa6346b7ba802affbd04885d3974df08600aa98e6058c08a8d71cf72e73dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1eadb0c159529946088337f98faa98f5d04bb364538049e0b59aa4e36e82802`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `649682be8d952ddb174d561c3eb8922b27fca7a648a1149df96ea6834e7f6e3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02c5da5729518ca520d85b73955137587028a36b11b0ea65f7d7a571788294f0`.

Returns IEEE nearest-even bits and signed relative accuracy for the corresponding binary format. Covers subnormal rounding, normalized carry, signed zero, overflow and input infinity. Both methods use a fresh nearest-even temporary for rounding. I checked subnormal quantization and the sign-relative Accuracy, rounding carry into the infinity field, exact signed zero and infinity, and independence from the source Float rounding mode. The native observer compares exact packed bits and checks that the source magnitude remains unchanged.

Pinned Go 1.27.0 and compiled Lean agree on 4,320 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Thirty-two independent literal fixtures exercise both even and odd subnormal ties for each width, the overflow midpoint for each width, and signed zero and infinity across four nondefault modes. The always-Exact accuracy mutation disagreed in 24 binary32 and 12 binary64 observations. The claim covers the registered valid finite dyadic and special-form input range. Extreme internal exponents remain outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/float-ieee/review
```

Evidence SHA-256: `Evidence SHA-256: `59e1593c7ce9add074feb3a7ef72fe739fd60b0249942d10d921026fa5ad56cc``
