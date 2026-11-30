# Independent review of `math/big.subVW_ref`

**Verdict: FAITHFUL**

The pinned Go reference initializes its carry or borrow from the complete scalar word. A zero-length output returns that scalar unchanged; a nonempty output reduces propagation to one bit after its first word.

Pinned Go 1.27.0 and compiled Lean agreed across 61,625 rows, including 1,625 fixed cases and seeds 17, 2718 and 65537. The reviewer also checked five literal rows and 1,024 byte-column oracle cases from seed 373. Those expected results use base-256 arithmetic and use big.Int only for serialization. The control rejected eight altered observations and checks exact output aliases, preserved guard words and unchanged disjoint inputs through the native bridge. Scope is matching lengths of up to 64 words and disjoint storage or the registered exact aliases. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/vector-arith/review/main.go)

Run the control with `go run ./difftest/math/big/vector-arith/review`.

Evidence SHA-256: `20d1d24e894cf7ed98ca8d30fa953f8a9533574b86a77368348e710628b09d9c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fc581c1cd760af55ee2d9ff8de0e7d3d4d31e18a4b1b69e5cbc04f479b447a10`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `659dfcef6f3b06921e28dfa07f96d7f6a475841b399b788de2697e594f06d546`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `204e579d07788cac5f4712f82939d37434003d97ed78512abb08ea36698ef745`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a74d92ef0416ac4989abd070d1caef9ea8790afe2cc7423cf201f0390133225b`.

I independently replayed 1,625 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `99726672ef1802a3562989f8a1ea2ff5e98fc4961235e9c1158e96502bffe9cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84e6c58a1e81c5f57bf09d8874b4b240753bb0f64c40f7a03f329078c6a6067b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae9a4bd4dd0440f0f4f804c5ab08452eaf0caea02d335bf84f70373d7d3d7294`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0a6402861106437105b84af1c88967729a9ea833a5278f2cb9e6a254b571160`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55ab89d8aff2eab02a29c4dcc8a9b1de45041a0cc085411715c98c66b978f44a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95839853ccd2022eae53ae43977d2b29ee96efc820fb91a7171d0ffa10ef27d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `487eb4ced9b5005e8cee5640f192d014f438c83571761a7f77f38d0e84a9ad64`.
