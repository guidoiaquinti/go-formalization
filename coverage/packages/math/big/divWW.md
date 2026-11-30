# Independent review of `math/big.divWW`

**Verdict: FAITHFUL**

A fixed normalized 64-bit case requires both estimate corrections and returns quotient 16318831295431484882 with remainder 511266737020081051. Returning the uncorrected estimate changes that fixture.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the binary long-division oracle on 60,864 rows, comprising 60,768 positive divisors and 96 nat.divW zero-divisor cases. Seeds were 17, 2718 and 65537. The scoped Lean kernel audit passed for all five registered properties. Five independently derived literal cases checked the Go and Lean results, and the restored driver passed after the injected faults.

Scope is valid normalized words and magnitudes, matching reciprocal, high word below divisor, and separate or exact same-start quotient storage. Partial overlaps and malformed states are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/word-div/review
```
Evidence SHA-256: `d4ecb97caea35ba3c16fb2775abd86de22aa8d1cab03af4d9d6eb64a18c55402`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `575666532363e4d4b5d1b63cfdebda472092f4f9da633d2bff5fe506020347a1`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `726c361c5871c3c7e9b9565eb8c652307bcf86e7d3afb0e4777bf633eb358248`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `89d28e8ab5cda56fdd5e1120e38a411534e149b1154a69894ba058a7b617a979`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a870ac0537150da84e0cc92f92f4dd723e1f714f552f91efc08fc5932974318f`.

I independently replayed 864 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `a2311bda1addd84facba26906dc61c137ecd3576e59a0438c52ed4771bfcdb25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdb2d052850223f46824ed64cda5fb087587f19026e33ef500efbc33a8d09391`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e79052d562b4f4d207048880f4943362367b2718bd1640886f8427e06859156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40aa559373d545a7a94bccfddc9302292e5013df3922beed16e5129aa6527a77`.
