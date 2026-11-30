# Independent review of `math/big.nat.modW`

**Verdict: FAITHFUL**

The remainder of eleven divided by two is one, and the empty magnitude has remainder zero. Forcing zero changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the binary long-division oracle on 60,864 rows, comprising 60,768 positive divisors and 96 nat.divW zero-divisor cases. Seeds were 17, 2718 and 65537. The scoped Lean kernel audit passed for all five registered properties. Five independently derived literal cases checked the Go and Lean results, and the restored driver passed after the injected faults.

Scope is valid normalized words and magnitudes, matching reciprocal, high word below divisor, and separate or exact same-start quotient storage. Partial overlaps and malformed states are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/word-div/review
```
Evidence SHA-256: `d067d306dbfa1197289132cdcdfef19832339f507f16832913e5cb373cbfba7c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7291ff17e9f749fb89ac3bfda1bd939097436500650c351d63eec08bdccf0464`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `72affedab539f6ab386095055e1c6736e23a5ee1be7e4ab83fefe937a3837d15`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `edda68ee5fbbae7d257898b1975caea1df5faf32d9a767359859574c59927400`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5c3fc22b19f87fda16e708a8dc008daa95ce973f140d1eedbe7b2489da00e2e6`.

I independently replayed 864 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `c2bda8632259e1f8169288133c4306c29a3c50d2c203eb6003e5907a6ecb5cd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `742c3cd43b934f19feb1850856baed412ec09c7d4dc2764f78c2fbec3cd6a442`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e27aa052990590f33b3b2e54edca32901b7994968fcc2fe4e27ff1aa412a3b72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c350d854bf1bdad71f4296dae0b82bb4db583a72e5413ca95b3f789d5732d3ae`.
