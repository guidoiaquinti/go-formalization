# Independent review of `time.subMono`

**Verdict: FAITHFUL**

The source subtracts signed int64 readings, using the sign of the wrapped difference and the original ordering to detect overflow. Exact endpoints and saturated endpoints share the returned values. The theorem fixes both saturated directions, and native controls exercise exact MinInt64 and positive and negative overflow.

The author scope follows raw signed and packed Go fields, including synthetic words, and represents locations by opaque tags. Pinned native Go checks location identity where applicable. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 5,184 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Twelve independent literal fixtures and a separate native boundary transcript passed. The controls distinguish unconditional wall subtraction, unchecked arithmetic on the monotonic word, and skipping the wall round trip.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/clock-arithmetic/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockArithmetic.lean) · [Comparison](../../../difftest/time/clock-arithmetic/check.go)

Evidence SHA-256: `fc78948069d252c2588e379f35ad0c6f027e613ba5eef6e4adaaf0edd3312094`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0fde0313f97f558e1c24efc19519138462bd739d29a2b9df34c88e47254e266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d954f273ff9cd7be6944949ea433d778ccc28b746cc6ce6fbbbad26a4e62467f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc3344de92a821dd8b99e7126c34ab7a5069b005b4782add560fec8fec543962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96c1e735fc3f18a948425cf9dfb14d4c70c11b5e82871a600d693f33a7b101b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24768185705e73eb8860ef2484bf70a6437994305e2ba5945b35b0041104fcd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9fe7b73ff33dea983105499a881c0a3a9493b6907db4c74b17dd9671d3ddfcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1c8c7f195d9bda5fbaffbbac9f10122e480eb823ecb5059698704fef417ef69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `634beb022b170b94768d022c8ae69dafb121d57ab28bf7df7b706d84ea47d4b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75f5fc33c7e218a38e322ea1f1c8e3e528f8b57ec331e441d74e4a007f91e721`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a62f7fc97658236b3bc4c95e040e4e2c7808bab88889f9ba61484c1eb69d1e6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8abb5b17749954a356ec50f4aa4bf9b5f6994e3901551ddaae6ce0dd063d3a21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `771ddb2e003dc856eecee4a5dba955243cd05c052025755fa473a2a730142164`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0371371b6b04aa93fc8e210cb8ee37afb6c5c3fc8206d048696dac4589a0c42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b01b25b8a6e4d4bcebcd6a81de6d74b64bafddb0145ac54c669c4367959dbcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6198cc1669df930eadbfb4a599145bbc7569765d69ade77630c199f44aef96a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `866f08e10d8d9ceb728f1842f03ba2a4729ae642d6c3a769e4d819433cbb9794`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33df495a904d109fc9a669f9090f525e40ca3937ef2ebceca54a70a4a9040990`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f444cde4152303a321d97a7dc11891f84b22067ed68510bfc4c6ac2d42bf1e6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9efe00aacf1e736d8a380952162f4aa896f78c4f46776b5a53b7c8bdf1e97e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dfe7deca068471f9c7cb1497a291585e468a59f8a288ec948b614c329fc1b4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cbfc1f153cd48a738b64e79c3f79d5464bbe947d129dd7fb6a53d581de9fce1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e96e610bdb37ef1f7fe1ea2dd71fc96eda4e04e839c764b88486f17e442ae556`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb66e48a9f443cfb5c1c67dc483f39d093fc29b52bd68b48e95f3b60dfe65568`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb3911d09237bf98b6c96bf61594a0ec8dfb20b6c873dd0354e35b79f3cd9dcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `371e78ea3aa774964605454aa3887c9f706fefa9bfac0045417c4c29f512e200`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model clamps differences to signed duration bounds. Native literal controls cover the two saturation directions and a finite signed difference. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,184 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `f71551544e4707c4e50dfd8141a0d5b7f4445956d526a1960f21b4ca739c74d3`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
