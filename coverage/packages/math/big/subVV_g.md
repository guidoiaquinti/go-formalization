# Independent review of `math/big.subVV_g`

**Verdict: FAITHFUL**

The replay calls the generic Go body directly. Its low-to-high bits.Add or bits.Sub loop agrees with the modeled recurrence, with a zero carry or borrow on an empty input.

Pinned Go 1.27.0 and compiled Lean agreed across 61,625 rows, including 1,625 fixed cases and seeds 17, 2718 and 65537. The reviewer also checked five literal rows and 1,024 byte-column oracle cases from seed 373. Those expected results use base-256 arithmetic and use big.Int only for serialization. The control rejected eight altered observations and checks exact output aliases, preserved guard words and unchanged disjoint inputs through the native bridge. Scope is matching lengths of up to 64 words and disjoint storage or the registered exact aliases. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/vector-arith/review/main.go)

Run the control with `go run ./difftest/math/big/vector-arith/review`.

Evidence SHA-256: `c23d643405f58657a72226a9ab4b6bfe56704dcc3d359ea8f212801c303a78fe`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d40f05d835c76bae4db56ceff9e81b1b676512675b9c0294017150264ec94f6e`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a32da7d40a654621a8dbb6d94cb43266f6a926906ac5f234ac2520a59bd1cfd1`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3167a574522a3f7a233e5223095f5bc7c7c721720bf75d657b3d174eea5ef21e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d6a786b2462fe69789239aab5abf66e0f16ec790c198c8005aba05a4ae4929d9`.

I independently replayed 1,625 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `f6e3122744e3a523b46f0774e121f41f0433b3b8aace801a8913c1f21f59e0ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56eca76eb7a40531ac30ea64076b06aedfeeea569f8549979d828f74065b477f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e2cfa0bdd98bb1518292035c4c67fda0d16089d42e0aafff3a3ff091d732227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85dc0a01ad5e854b9e2b069b6968b460429f6e08ff728214f017636a940d75e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed6a9eab479378d71845cc0437741970c208fd8b672ff7b8d51ca4f37d639302`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d352f33c5b5d67c21cb31dbffbba99e1708630f5e1b7dced9e7f09b0cef54daa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad24b4935e2c0f4afb0342f46856b8786f1cd8d8d36338e57be11513c4353e68`.
