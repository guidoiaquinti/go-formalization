# Independent review of `math/big.addVV`

**Verdict: FAITHFUL**

The darwin/arm64 replay calls the native assembler symbol and checks the complete output words and final carry or borrow. The Lean model walks little-endian words and uses the arithmetic recurrence for that operation.

Pinned Go 1.27.0 and compiled Lean agreed across 61,625 rows, including 1,625 fixed cases and seeds 17, 2718 and 65537. The reviewer also checked five literal rows and 1,024 byte-column oracle cases from seed 373. Those expected results use base-256 arithmetic and use big.Int only for serialization. The control rejected eight altered observations and checks exact output aliases, preserved guard words and unchanged disjoint inputs through the native bridge. Scope is matching lengths of up to 64 words and disjoint storage or the registered exact aliases. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/vector-arith/review/main.go)

Run the control with `go run ./difftest/math/big/vector-arith/review`.

Evidence SHA-256: `53fb80a52a4e4422afec3cb05de77555e02d867ffe382bb4cede77a7a9d84e83`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ac58dd74ff39316e40d3af887296bcb2e42b3e9de76edfd65593d3f513532895`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fd8229f4ec8933197730a02cf7cd712c69c4256eeb9818a2028eed0908046539`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `46ad9ff1c05869b2f2575ac6e6093c41d85329f3f6a27f1404e2511acb24775b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `516ed1c079a90d7b25e22f939a347ad08908e4ff9f134fdc592ee24c87dd3725`.

I independently replayed 1,625 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `12c9471bcebb7c81a8ce04d0b8eae8dbe60b6b6be823bbecd1434eed0da2ac70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `119377ea802821f12185df26a2f8d56f7fa8febadde87288ff5fa21908623681`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9db0dec7f87e77572656cb592d56e230225580fb8686d4dc81091a33fd7e77e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a286a72bed282d1723d7b9a133483102d043bf919fa654c3e19ac7315d1aa3e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c84f1f4ce7d84182d9838b3b7de6a2f90c9cc708acab561f1a50e998568dd5de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cc95832cd5a4031162b51cd9da06d0ab35be8ee463f051f0e21d0818e68d9a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b756ec19ab81a7908f66dd376e6ef9639132ac54963327f15e6f4a6d8fda8421`.
