# Independent review of `math/big.subVV`

**Verdict: FAITHFUL**

The darwin/arm64 replay calls the native assembler symbol and checks the complete output words and final carry or borrow. The Lean model walks little-endian words and uses the arithmetic recurrence for that operation.

Pinned Go 1.27.0 and compiled Lean agreed across 61,625 rows, including 1,625 fixed cases and seeds 17, 2718 and 65537. The reviewer also checked five literal rows and 1,024 byte-column oracle cases from seed 373. Those expected results use base-256 arithmetic and use big.Int only for serialization. The control rejected eight altered observations and checks exact output aliases, preserved guard words and unchanged disjoint inputs through the native bridge. Scope is matching lengths of up to 64 words and disjoint storage or the registered exact aliases. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/vector-arith/review/main.go)

Run the control with `go run ./difftest/math/big/vector-arith/review`.

Evidence SHA-256: `f5deba78312afbc3f6ce72b4c040008b758bc9a1e0d83f1719303415f22ff163`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b7d73da65b65e223937acf883c79fb943efbb7f7e4984d5e490c1c059aad8b83`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8585eb8e1554144b38c9969e0f14e5fa175a22b4e56bb91c69297c74d658289e`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `13fbf88e5930d0e274f1563c30d569b46e83ad7d249dfdc14fd10f01cea0061a`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e2614da05e7cd4600236b08b8dc50c33f978cddb16a4b42e5c4d578073d77988`.

I independently replayed 1,625 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `20b340d8f3a4a877172c58bbc52b3d3685f19ad75d937acd020ceb9bc72c808d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f7a609fa0907cc6f4aa8d82a87cdee2b0ed22ab1b555065db98a4cfdfd7bcc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cc42244a2c83605ce75c2a35ebc64f1960b03444299953da1f55eaa0889e348`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38be61a27b622bc57c6dc4129e705c8d2df32e2d27ab1469592b50b7956dfb3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0397d96ff60cbb43d3c394906b63cdbf80b16a3b3bb667eb02d6ea2661337aca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92da63bb06b5459ac229811b275e74507ca4879c630fca7729e0a7556abd7e07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ba4b5b4cc1499c82a7af349af954ef9ad5a15d84a904352d03bda7b01463ff2`.
