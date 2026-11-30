# Independent review of `math/big.decimal.roundDown`

**Verdict: FAITHFUL**

The source cuts the visible length first and trims retained trailing zeros without changing backing bytes.

Pinned Go 1.27.0 and compiled Lean passed 61,232 rows on darwin/arm64, including 1,232 fixed cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed four literal rows and rejected eight mutated field expectations. The scoped kernel audit passed the registered property. The replay stays within the registered decimal windows and output sizes. [Independent control](../../../../difftest/math/big/decimal-round/review/main.go)

Run the control with `go run ./difftest/math/big/decimal-round/review`.

Evidence SHA-256: `4554e591888e8bff1016518b9dfad8111a6504371c9ada573592437e86b01b19`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `886051e08f4858a169759e5e693aedb7609acb293feb53cf12b5c94fef585cda`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ac929576e1a786240d361622f65b26d69ab6c6c81361b4f4d9dc4c302888d45e`.

I independently replayed 1,232 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `a7d38c977cda977970018fe7de3b8b2cd59428cfa8fe970d360ba293df9fb6e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bde318a32d30209489c34ea13e832997ac9d25c3ba1c37db6b8036c749a8b64e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf3fb48b04df0aadaef3681795fdff5f06c2d1f5fadb0e9f3bc66050be1c5922`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cdce1f46aabb5bcfe5548ba9cfe1f1072d503a70bca2dabb2cf488a152c39d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbfaf1fddcacaa2d1d9d2c5102b6ea31ed0b798de86cae05abd6328f34f5eb61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6362d202a02d059aab0fed8ff23ceb5e9e9634565a9229be80164c262e4190c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c486c95d3e3de912cc94aef4d8eab7a9c7459be62e5396fdd61d02c2c0473520`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50c978b909fbca1426bf742d91915a4910d6c0de6dae4e582e598e1d4fc5b663`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `173169a0d3c6ea75c95159bd3dc7cb40fec6e6a596fd5c45124c86da8525dedd`.
