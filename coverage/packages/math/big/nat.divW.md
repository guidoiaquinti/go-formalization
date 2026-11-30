# Independent review of `math/big.nat.divW`

**Verdict: FAITHFUL**

Exact same-start aliasing preserves the correct quotient and remainder. Empty input retains old backing and division by zero panics before modifying the destination. Suppressing the panic changes one fixture.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the binary long-division oracle on 60,864 rows, comprising 60,768 positive divisors and 96 nat.divW zero-divisor cases. Seeds were 17, 2718 and 65537. The scoped Lean kernel audit passed for all five registered properties. Five independently derived literal cases checked the Go and Lean results, and the restored driver passed after the injected faults.

Scope is valid normalized words and magnitudes, matching reciprocal, high word below divisor, and separate or exact same-start quotient storage. Partial overlaps and malformed states are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/word-div/review
```
Evidence SHA-256: `79d7bbb7c9beb56f0b2f58fecdd64b26a1750745f4369c19fa2366498593bbe3`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `92da344694ee0b55664242f694eaeeae978b41c71579fbeee358abe1a375886e`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9fa4dc2751b64b0d3de4b7a7a04595ffd8591bb1453517da83e5728d49da6f7a`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2c225065cd9eef7d30b9a839306cf7078e48fe45b635bf3662a0b1ff6dfc20e3`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1874ae8aca6b68d20287a517a0375a657c25553011255086284d1b906d298be7`.

I independently replayed 864 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `b6de55d5bc092f328e9074cb86acb044626e894128b38ab9b9a83e4e4e6dbc49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5052135e65a51edd008c814719990b08eed00273a12db594f475af40a9caaa5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4736bfc28ab25f6765ce2da8c3593e3a06ca07b1480095fbf7a9e4b58208d0fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e91cf2da021256a35297a44761a869e48c7507e8c1b17f907b1f3bb45333c83`.
