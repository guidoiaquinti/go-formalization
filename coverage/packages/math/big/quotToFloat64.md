# Independent review of `math/big.quotToFloat64`

**Verdict: FAITHFUL**

Reviewed author commit `e57e69d` against pinned Go 1.27.0. Direct calls cover the half-subnormal tie, the smallest subnormal and tinier positive inputs returning zero with the pinned exactness behavior. The scoped Lean theorem passed the axiom audit.

Pinned Go and compiled Lean agree on 1,960 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Eight independent literal fixtures reject eleven incorrect observations. The direct public controls confirm the two underflow exactness documentation mismatches recorded in FINDINGS.md.

Run the [reviewer control](../../../../difftest/math/big/rat-ieee/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-ieee/review`.
Evidence SHA-256: `c22e29e24eafd7861856a64a071c2807c60cdcbc48dd68804a0649b55d77164a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b8e0f6c54968843e65b8527fbb4f386d1ded53f07f30009c583d1ba8d3a376a7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7d4d67bee95c7fba1f8ebcad363180eb59e200477bfb9edd7fa0069f0531020a`.

I independently replayed 1,960 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `2b635b45efa2407456a100008332986a06ef5aa8b6de9f842c55c794c9c60180`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d740206567335f259e10cb14aab9ec02ab9143a55a7287c312b80b153134444`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `801515863ad2a716426ff2c1d28a8609752337e6332d03854fbe7738bffd896b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a8a7726b37faa1e416d538637aede1d3bc7f5709e1b03f4398ac5e4bbbf2ee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac448da7b1b17fa88ea640180db73d3d11898a14b7e3b44351e76de3775a78d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25b057c65d7c4b30b6f57c6680bc8d78d4a8129e5596493a7bf9127cd90df17f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85861a2971ea1c02e507c059574b0f2ffe19005dc961a2a87ce8a4d805b57fda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78323a91195296a8ebd92652498aecf6f9adb44a5f294c84ecf402cb19556b87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96112d461630b73ef16bdb566184650be88c073ef9926f626ee785afdc5941a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4873a183853eb5ae8fdb19e0e9355d98de2e9536716e178feaee1fd040c5248`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7f6b11fc2bb9925ccd93f9c4c44ad3361302682abffb4f963010d9d4bc1de5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dec3e152730a4ad120fec1f2cac27ce4471ea7bbd26060cb19733682b0cb9b02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c11d287b76d6fcadff9b977382cc3b892339f879f7e792d7505b0ec47c48ca35`.
