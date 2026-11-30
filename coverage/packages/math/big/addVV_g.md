# Independent review of `math/big.addVV_g`

**Verdict: FAITHFUL**

The replay calls the generic Go body directly. Its low-to-high bits.Add or bits.Sub loop agrees with the modeled recurrence, with a zero carry or borrow on an empty input.

Pinned Go 1.27.0 and compiled Lean agreed across 61,625 rows, including 1,625 fixed cases and seeds 17, 2718 and 65537. The reviewer also checked five literal rows and 1,024 byte-column oracle cases from seed 373. Those expected results use base-256 arithmetic and use big.Int only for serialization. The control rejected eight altered observations and checks exact output aliases, preserved guard words and unchanged disjoint inputs through the native bridge. Scope is matching lengths of up to 64 words and disjoint storage or the registered exact aliases. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/vector-arith/review/main.go)

Run the control with `go run ./difftest/math/big/vector-arith/review`.

Evidence SHA-256: `725d45bbbb3a68dfa54b752d69a967bc13ad0c5a0932205c09b75c8156ecf884`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3188560a3a74cb39c89f07933eacd95967d2b05d6b30d725d9f6f0879a58a8b2`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `15abf55a7f068a11ea5b5b1a995a103fa8cb4b9a11c45327be83bd208c0e1da3`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4a8d5a4f8923b8c11411b3c31412f6a92d90f9d4d21db52e83f2fcaabad8ff86`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4a18e940e3182dd5be11d673146b8b85bf707734ff74e95874d69998a547d83e`.

I independently replayed 1,625 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `b6882179b122f565461ea05ceff9f4c72c32e57a348491ff505f5542c5d37c94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42443bde4444b30150545ffca4d73571043f1953a7f8acf9010a9fc5173a0d3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c01cd9faa05f02a865791be698e11cc354a067a568cb147eaa6887d432a964db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55642ed2246ffda6c38f9cadbbf46fff21d2aa01322f8f0e436540e864d6637b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d35e68d4ac5247cfb384bdd6c69ae149f324a77144135725ce7cf7c8b656e43a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8bbef7bf9a9dc1f9967c015e545e7c83f08a5892e47a7ca39812906b1af8d15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36cbb1ce74e907821498da7ce787e71b6552ffad18de643d4954be14b33ba25b`.
