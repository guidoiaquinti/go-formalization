# Independent review of `math/big.addVW_ref`

**Verdict: FAITHFUL**

The pinned Go reference initializes its carry or borrow from the complete scalar word. A zero-length output returns that scalar unchanged; a nonempty output reduces propagation to one bit after its first word.

Pinned Go 1.27.0 and compiled Lean agreed across 61,625 rows, including 1,625 fixed cases and seeds 17, 2718 and 65537. The reviewer also checked five literal rows and 1,024 byte-column oracle cases from seed 373. Those expected results use base-256 arithmetic and use big.Int only for serialization. The control rejected eight altered observations and checks exact output aliases, preserved guard words and unchanged disjoint inputs through the native bridge. Scope is matching lengths of up to 64 words and disjoint storage or the registered exact aliases. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/vector-arith/review/main.go)

Run the control with `go run ./difftest/math/big/vector-arith/review`.

Evidence SHA-256: `3be4b1403dfeeb27d53997b26558f7ad30d10a07884096306b2d1e4f022fb840`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `55f27f45143c395bd3ae367acb9a79ac33d688d07da0a6fb50fa123719b6e7c1`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `91fb1b199e0fcf250e714ed3e8dbb7a7ff05fab6b2d6d615581153c2768f5451`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bf68bb0a77f72f83ebdc7c189729a857da6e32f43d8ed518d750d63317e03e6f`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7462fab462c8260c6111c6efbd321d0b37fe95b10d8ad19258b1268952beb9e6`.

I independently replayed 1,625 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `f9b804871c6949738e18b48782b8022e3bdf8e1649cd129e2c47ac70aeb6f466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c964ea9cd74e3bd2ec8d7fe8cda1a240010b8fcef92ef69104d968a3e92460b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a31cc44230b8c3babbe349cc1803df2aa9888d6623e2c25c21c6f427bc06657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ea24d5e37852a25ec6d12bcfe8499bd3253b2b36fc2065105fa3a929fa38545`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdc94fa53cc9d06d16b5fa4fcf0c14e8d2dc2a6b38fb78f8c264e55d5cfbe3e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0292c8e66dad9070bb95e716f8ce8ed0446d8bbd4875ccb471dded7b255e52e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `091b536eec9a020c863313ee0b42445646d2c081d9f27bfed9e3580e3861a154`.
