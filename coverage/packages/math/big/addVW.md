# Independent review of `math/big.addVW`

**Verdict: FAITHFUL**

The native Go wrapper handles the first word using the full scalar and then propagates a one-bit carry or borrow. Once propagation stops, the remaining words survive in place or are copied to a disjoint destination. An empty output returns the original scalar.

Pinned Go 1.27.0 and compiled Lean agreed across 61,625 rows, including 1,625 fixed cases and seeds 17, 2718 and 65537. The reviewer also checked five literal rows and 1,024 byte-column oracle cases from seed 373. Those expected results use base-256 arithmetic and use big.Int only for serialization. The control rejected eight altered observations and checks exact output aliases, preserved guard words and unchanged disjoint inputs through the native bridge. Scope is matching lengths of up to 64 words and disjoint storage or the registered exact aliases. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/vector-arith/review/main.go)

Run the control with `go run ./difftest/math/big/vector-arith/review`.

Evidence SHA-256: `a8e10d1c9d91ecedf9203d17a88d90eefcf87563507c662c8503ab83e9e301e0`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `733cbc8e59df22daabbdb1b80e58ce79f2d740273a4d43921526d7c3c29a17d1`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `00fdc6acef1089a9f345b854df1cf83677f3db25575a751240246d0399e71097`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `da1e59ed2d3d97dd104742bb448ac2c56503172db4304b33b82d5f988ff048cd`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `484c9951c32c4feafcf48abaa8293048d66b90389c6627029dd1d5ef1c24fae6`.

I independently replayed 1,625 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `d27154f339e86688c031012beb74e989059b7b0bd2809b022c6b4778d593c7db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8baa13168bd3587f17990935b5c8581a65a52945fbc975469a29aae3e61189bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11720b1da793769434e3d3c49d58280075c690e3d630e14410d008f39060de49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d48d57f3439e2b9f2da3db92ebe61f96160ff74a4a3f73f8900a7aa271ac094`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `399da96f14d77093b91c7dea3906870330277b2b873a92d46a78b799a2b980aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba4ac44cc3f74add488f3fc7958d0192d76558c175f04d8978510b0d4b41a7f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db64cde04bd63fc397cd6389e08868e96aa83cb57913081fc08f95ba208988a3`.
