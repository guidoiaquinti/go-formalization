# Independent review of `math/big.rshVU`

**Verdict: FAITHFUL**

The native darwin/arm64 assembly is invoked only for documented nonzero shifts. The right carry comes from the bottom word and is aligned to the most significant bits of the returned word.

Pinned Go 1.27.0 and compiled Lean agreed across 62,304 shared rows on darwin/arm64, including 2,304 boundary cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control checks five literal rows and 512 cases from seed 379 with an oracle that routes individual bits. It rejected six altered observations. The replay checks matched lengths through 16 native words and both exact aliases and separate windows, including guard words. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/vector-shift/review/main.go)

Run the control with `go run ./difftest/math/big/vector-shift/review`.

Evidence SHA-256: `6cad8794205118bfd6cd07b97c4a8fabf6345af1721345d21955f4674d404598`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `332d32eb5c4776273fe8c38d10b6f5ec3f4e057b86982cc416907aaabd7851f4`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a42ff6927909cfa8bba560a211c72f91d2143f103bf42209ab9dfeaf3bd6bbee`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5f48c729dcc0b0a6ba4f4e4fbe0747b46c0e8b5670ee19bc32637e85a4feef58`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c4e2cf6ded69c30120eba44218d4a4c070c73ae70e8a8c5504002292bf26eee7`.

I independently replayed 2,304 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `2b6e52eec7606e41cb101a680332ffb8facd7a85d1a12027db10675bd960d305`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c86dac6c49ea9756efb790ef18d1efe12f39e3e4e53ef3713bde200d2a9953bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b665987c32f7b4892c553afa4fdc69f092b299f8146d0cab358ecbcb5053fa4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b60a49e4efe16638d9d3038202f9ef306855751566b49846cac0e9e71b1acfaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0bee873061c7e9c27bcf938d8728ed954f73c3977cd2874ad9f2f9c8caddb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74bccc004192f584c1e183e910dd288ab44944dcbaff437ad03d855c10d1fa58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fd49488850341a77118269f134a01d039579e704d4496da8531e8b4132e08ba`.
