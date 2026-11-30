# Independent review of `math/big.subVW`

**Verdict: FAITHFUL**

The native Go wrapper handles the first word using the full scalar and then propagates a one-bit carry or borrow. Once propagation stops, the remaining words survive in place or are copied to a disjoint destination. An empty output returns the original scalar.

Pinned Go 1.27.0 and compiled Lean agreed across 61,625 rows, including 1,625 fixed cases and seeds 17, 2718 and 65537. The reviewer also checked five literal rows and 1,024 byte-column oracle cases from seed 373. Those expected results use base-256 arithmetic and use big.Int only for serialization. The control rejected eight altered observations and checks exact output aliases, preserved guard words and unchanged disjoint inputs through the native bridge. Scope is matching lengths of up to 64 words and disjoint storage or the registered exact aliases. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/vector-arith/review/main.go)

Run the control with `go run ./difftest/math/big/vector-arith/review`.

Evidence SHA-256: `d8a6e2fb16d23d5baacaad73933c31abd0c7628fbfc9a5c85a22f8126ee1c53e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7363b7db602c984c5b69bd6ca02e4d6c119b864c4a9be7f3195a7951962cc419`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c16d6369bc706f3a2655a8f057307c869377bba711883818ed8e476d747b12b8`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `91acb1cfc9c79942c90a4c387543f4cadd6f25a0bf7c80374f2460a596c55c45`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bdc701f57aeca7fbf6a47732a887baa3524b9a45675f5e6876c63fff5ea32b59`.

I independently replayed 1,625 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `105f6290354c779f670d6c59a5cf949d7d4b720b7a3f42c5713aef4633d3c815`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1c44d089e8bdf4e083d5126b404bc4b52cc17845fcb5ff84ac19f216aaf0a8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc535bd7c1619dc2e3e4a7e8332877f1a73779bd4542f3978ddc2672c5116888`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b83447c2f979de6d366716f8bc641733a1bcbb523e8a9273c25ced0b45d1777e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3287bbf29e8fa8b2cfb82b262a06b5aadeb7f273377390b36fd9bc8a9da05e6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9b14760ba217e0e338d99caa2409d10546e7fef7ee92e7cc229e4c0138a1fee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01d5542468a7e484ffddb13e790cfd8eafa0573c2650675d6a8f7eebf03b7e7b`.
