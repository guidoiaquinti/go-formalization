# Independent review of `math/big.reciprocalWord`

**Verdict: FAITHFUL**

Divisors one and two both produce the maximum reciprocal word after normalization. Incrementing the reciprocal changes all four positive-divisor fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the binary long-division oracle on 60,864 rows, comprising 60,768 positive divisors and 96 nat.divW zero-divisor cases. Seeds were 17, 2718 and 65537. The scoped Lean kernel audit passed for all five registered properties. Five independently derived literal cases checked the Go and Lean results, and the restored driver passed after the injected faults.

Scope is valid normalized words and magnitudes, matching reciprocal, high word below divisor, and separate or exact same-start quotient storage. Partial overlaps and malformed states are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/word-div/review
```
Evidence SHA-256: `c685f8151bc13f0cb2ef673a448fb835e780939f94cf4dbe5fa0531a88b2290c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2edac61646b56c9a21a4cad37e29930b7018183d3b3bf529d0db6bf24bbba43a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `448c6f2f07cc0b38acb37efb48808d52f64bdeb7d562e6558a2350aff2608233`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5c0f15347017dc8fe3aa6c946f68d702d4417300157c34e0d96b00a440bf19e2`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `378b1f1ce0bb04d617b418c83a0377c0d8632287a0e9d7e867a73d5327a89fad`.

I independently replayed 864 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `81125f865452b89e9c36f3bd2da7c6f9b38c6e9120004b34e28b8a54c0dc873b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cd01508ca89560464b9c1aafeca2b5f9ac1e14cb88296ca57c1cab07f75f311`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82358de779a90db9e7fe3fe9c51f9558b6d509c3768a0a80e57aae4b54991e48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b869b688ae8dcc412caddd291080bdf351af20c958fd8482d43b9ead4a35c90`.
