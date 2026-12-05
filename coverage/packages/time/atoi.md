# Independent review of `time.atoi`

**Verdict: FAITHFUL**

Reviewed author tip `211ea0b` against Go 1.27.0 `src/time/format.go`. Consumes optional sign, rejects leftover bytes and oversized magnitude, and converts the result to the native signed word even at the accepted unsigned limit. A bare sign succeeds with zero.

Pinned Go and Lean matched 32,256 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal cases passed. The control detected rejecting a bare sign in 1 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/parse-components/review` after building `godiff-time-parse-components`.

Scope covers raw string and slice values for generic helpers and the native signed word for conversion. Native checks exact sentinels and result bytes, with panic payload and slice backing outside scope.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ParseComponents.lean) · [Comparison](../../../difftest/time/parse-components/check.go)

Evidence SHA-256: `8f8fcd50aaabbf2f8dc0050ff34ddee0b3de78c5e28717fd7109d074a6e56085`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b81cc3096e724138e2fe0fb988f3a7aa655eb0606379bd7dabdf065ff3fccf9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `791bbe632108d70cc7576f1cce44137e87d7deadbcc832179bfc36a0d22ff54a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6d9d4fdce1346d758624152fa509d939871f299bb61ac254e7115fcba7f0654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `154acab807475d2fd30d6f0211d0f48d0115cce7d182cace6acb2b08fb602d97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b17d8836df95009d771cb8f7cdf8688dc02d45766d09616bb092be544f9fcbf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7d7bd44cf71e0f812d738e917f3b01bd00f870e3a75a08a8fd52cdc755e9b62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bc141913e2a37c19f794a779884f9975143c80423105f43bf1a8561749da9c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aea56f39d542b10fa8544d4f0659f662f8fd86beefc38fa13a5072342044d57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `234de550950579210ce3aa5533a321e1e62059eb9100a38fda1ec8131405d8a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e3d98e0c7b6933d45691d311c8f38371a6ffd02507e417c17fc6225778f750e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3acec0930d98605d9026dc706ea98b561f5cbef0d244dd2e637ef2b0a6d23f58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d97f4d5dc1ceecd1af65f7ed8bab80d314d4c77bb5f80393c42fbbb7aefe8aa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55ca8c86646862990fbcac638128c18271982f6f505683cbc4da0741d51dedf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f38563fb24c6ab1b28ce7b0cb3c9a0950da906f8b23fcb388a2a6fe0a735452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e76cdecf215ec39245834c6c667c169a0331bad2b558d2abacfbbd2d6416f4b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70c5c7c04dedaed820f693c45b25bed684d1bd57708b1dfa5199de4ac6a50bf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8c5140fb77f8fae0eca1f5dadaaaec850735270e38fe854602506486c3cf33a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80c8ebba91b5e5e2428c2f02ac45612358a039e47aacd6104c6a23e381504726`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b98c6c511d1bf9b3ed90a42a2c9d2579c154ada5734989147db2adc70e00b0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c89b052381ab338dd64fefd5f58afcebb93008565560a18949f35356f54dc789`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `884c9cb3015b501f0c5aa848a2380542bfd46c73a84134f5898e9a019378a1d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83358050fc6129d0603fa873d9159794b6cf982c22810b71c7b0858c92bfa8e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7f4eca2fe9e9fa91993e2d77534a639681a9ebc500d6f2d6e37dee68675e2a3`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model accepts an optional sign, allows a bare sign and requires an empty suffix, converting the allowed magnitude at native int width. The control rejects treating a bare minus sign as an error. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 32,256 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `bb6187360707fd55a70b8eb146ca1848f5c22740b0046dfe996be3e4e3fac6ac`.
