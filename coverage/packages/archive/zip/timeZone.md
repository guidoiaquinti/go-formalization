# Independent review of `archive/zip.timeZone`

**Verdict: FAITHFUL**

Pinned Go rounds the signed duration to a quarter hour before testing the inclusive -12-hour and +14-hour limits. Rounding uses ties away from zero and saturates at the signed duration endpoints. An out-of-range rounded result becomes zero before constructing an unnamed fixed zone. The pinned `time.FixedZone` implementation caches each unnamed whole-hour location in the resulting range.

The model observes offset seconds and cache reuse for all signed duration words. The native overlay checks the unnamed fixed offset, absence of daylight saving and open-ended bounds at four dates. The two theorems check the upper round-before-limit transition and the negative half-quarter tie. The scoped Lean axiom audit passed.

Pinned Go 1.27.0 and Lean passed 1,129 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Fourteen independent controls passed. A clamp-before-rounding mutation disagrees just outside both limits, on 2 rows. Additional native identity checks verify that distinct input durations rounding to the same whole hour share the standard-library cache, out-of-range durations share the unnamed zero cache distinct from UTC, and identical fractional-hour results use distinct pointers.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/time-zone/review
```

Evidence SHA-256: `986dc6d51e5d8692880b07c5906ce819ffaa0f1b23f3fdd5b1bfec2407235a9c`

Duration rounding precedes the offset bounds check, with ties away from zero. Controls reject clamping before rounding and observe native FixedZone cache identity.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 61,129 rows using seeds 17, 2718 and 65537. Fourteen fixed controls passed and rejected clamping before rounding on two rows.

Previous fingerprint `a8278f546dd415e322be5956e7eb18811ebd63663a6a6deee6b2d2b4884951a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d04f6fb03d301c26a30f8bd2c2bf948f3fa324441bac62fc47c84126d4e4d57b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `118f43d92e833ac159e2de88b457bc0e5f21c1a75b5b4481fb20949b1d4b4f62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7888ec6846ef713b51209a22914ffa2dcd060953719bf029055a0a9db2ded4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b8e06822916fc0dcc9d3099da7bbd394139415a6b52fe49925832f02f939fdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `110a36e524bac297850347ae8bce10ad72c5ac3e3934f0a9fac4083123065c65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04345b53a79266f11643187cc2f69d4b897771e28aed31d86776edf5882bd9ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a8d0476462de3cbfe45f8ee847dfd56f21e06f72da4f25b3137d5e4c2f46663`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f7a8077152a3735eaeda090787d4f5f084a6eeef983121f2a31e97782c5f892`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f8af2ec3bd11f97f2096f4f55425119587b2c0e11c0b1164d61fcfd2399822e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58dd55788670ad69bc7752d8ff505b3ee0371f633439353d9de8ef44732965c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aee901f38d56a51e3878ed7501e5fccd0e517591fb7bb05dddac8b7d2959d571`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96d5ad64c227a39acece1a117acf2008f5a5ae5eb69c587499d79510660aea14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48cc367a5fb0097ef01beff7130c107816cdc7858270c4c959373305e934d51e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d7b33c17bb7b2adf97852fb83b16e0a6e717d2802dcf989ccbf51d052524999`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e726d87d133110cb6fd43960f1fc0f65edb7866e7b865251b507265dcf5a76e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34ae88167ae6d9f2bff27fa476f3b134e23f3c56b539293515e0ba4c5ad39b3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49b4f8ecd1ae9244136761df9f30fd55133ff1bd33793c92288bca234fb94d9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b728b3dae07e7307e8d9e1121038ed103817206401e7b3b5d01b2785c0f16a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e82ef0d1b6633fb5f449da68302a6f1bb1f156bae7e25ba4f193e06227dcb60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `923236213cccc64ffed2c07c2ad62a5834df4c371b37d34545e73a4a95fe545d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f861307c7f9cf398befdacd930a9d9c29ec32e8f9808ce3f62032c3c7247520b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b2e12dd81a892e4f558abfa955d12739f13fce8816520b89013be12c8a1b1b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `976e15db42b758822b4c563fa4b54dbce93a8794a30ffcaffd7309c698df7935`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9257171a015301e9b2aba96865b8be06d8b3b4c908df3cf7895041d32c1e0b6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c147659a4c76bacf231c9b0ab1fc4ae15ef3bf50663079dde8c5353bbb9aaa9`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
