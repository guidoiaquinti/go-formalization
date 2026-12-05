# Independent review of `time.div`

**Verdict: FAITHFUL**

Positive divisors exercise the exact subsecond fast path, the whole-second path and long division. The latter uses the unsigned magnitude assembled from the two pinned words. The negative nonmultiple transformation inverts quotient parity and complements the remainder. Fixed controls include exact divisibility at signed minimum seconds, one nanosecond before the zero instant, and a long-division case outside both fast paths.

The scope follows the pinned packed clock words and preserves opaque location identity. The private division helper is exercised only for positive durations. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 2,916 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Eleven independent literal controls passed on both implementations, covering strict-half comparisons, positive and negative ties, parity and remainder, and monotonic stripping.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/clock-round/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockRound.lean) · [Comparison](../../../difftest/time/clock-round/check.go)

Evidence SHA-256: `f91a6d7e6dfbf9c4ac5fe2bcfde8c06cc69c1f2ed230b7020f0bd87127200e08`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b23a2fc0a16b6cabcd2020e80d01703a301cdda4d786d94504bec266a4584ad7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c9dbd056a1e6e906522a46f5d7f3c74daa87816835aeb0ec863c8a513321242`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17575abb5b8bb12922a223b6f4fa69efc17def82343ae05eb40a44a6bca488ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3613c9872dc46fb272dc62521cc597d774ee4d0ae6b84b08e85c4b3244317c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e841816364aa71cdf05fcb9cb3d405fbafe5fcb63d065ccaa76a80409bb8266d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ed720805434acfc20c75eea2a65c19202485490ee46e6c95addcd47446b7435`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81b9a084789846895e9e039139df6199390146be4213203ad4484d1a84a144c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9364d1dbc6eae5c20d07b087d4882e7979d98ad52f661174c7534b5c4763931c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c222e04dadb69461994784b43835973b1dcab5f701199ad8ebb83ad6bf9033be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4c0676c827249540c2b62d6ae7881dd5f0dc56a3969bd5947558cedc7478b81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `396b5a75bdf2e06e875dd2000a8dd2cf0b61d0bacaa6abbe3bc4db7a1536a566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a735ad78ca34c941693b3a05b1b71bfeae23930998b523400e3f0479c2545689`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7684b6bff241e5dea543f5ea35da0dfa7052c9092c5d47d4ac3ff705772e95e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4e12337e3354272e899c86a55c96e39835642e3f7118a72499543dae01d3103`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f404a7885bb8ce6092eef2837755cd2a9f6c63068a53d11bff3b0f131bdf20a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dfb9fb28c12951c28712f5baa3018cc848e3a027e4693419773b88f38b0e415`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f31d0a18bc5a48dbaed8ac92d1942d9a01472f0fc7f243a78c399779a6d9077f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `445aa3dbf5b725c024637ab8218e2390f618541fab95d8185d582d08d87398ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c4c8d5db86ec7e7b0289810377ac4bf0e4eb448c2da14954c813a36299714c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d663adaa5afe2149a24d8456f0648943eb0239f769945b7305a0e7219259712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89b52ff8041e33c76426beb9589f1255cbc686be2ab3fdb9fc63555235c357e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c67ecc08c1a2bc34400b0e5a9c132ed6c522c1fae0c97d3d1fbdd3f3e7a2690`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77254e8fafdef15dd3ef5632d23c967ed5ac322ea1866866c5fbc1763355927a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `400812c34f733ad6dd325e2428fdbb3851f4d64a65aeb0d5faa277f6aab05e17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `676368d0977ed76a611b84bfd1a2d38ac98fce5d2a2d9a610d066b566a7e4839`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model preserves the short-divisor and whole-second paths and uses exact quotient and remainder for the wide path. Literal witnesses exercise negative complement, parity and signed extrema. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,916 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `fd7415bf737027a8d7043bfae5fab7065065b8634975f0a1dee80ee439f76044`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
