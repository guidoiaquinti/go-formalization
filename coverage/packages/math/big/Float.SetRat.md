# Independent review of `math/big.Float.SetRat`

**Verdict: FAITHFUL**

Reviewed author commit `d59bbe9` against pinned Go 1.27.0. The controls distinguish integral conversion at precision zero, exact dyadic conversion with inferred precision, and rational rounding at precision two. The destination retains the requested mode, and native observes an unchanged rational input. The scoped Lean theorem passed the axiom audit.

Pinned Go and compiled Lean agree on 2,916 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Twelve independent literal fixtures reject eleven incorrect observations. The Lean quotient uses exact rational quantization and the native observers additionally verify aliasing, typed panic and receiver state.

Run the [reviewer control](../../../../difftest/math/big/float-quotient/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-quotient/review`.
Evidence SHA-256: `c0ee1df31d6b53420b7461b6414d2110954b8ec1dd797136a995c78a2ea48d41`

I independently replayed 2,916 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed. The scoped Go driver, Lean model and controls match the isolated files. The recorded width and input limits still apply. Previous digest `9afd2cb4dcdcef8f105143505b1f537d187ebdb8bfe32359b90e563bd3a3d0fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b230070e0d8dbfb876e275930c1ca1258969f2239443eb5049002f0b0cd833ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb6a0f3141c7170ba7d63fbd7f026b4a3d0a75d41cda97b2e25661d522fe4158`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6866a9d98ebc50bbd122e7c239416d06d6149f38327a160bc944827ed1f47219`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05ded430e49b071643f6cea3339e92283efa1bd9f9588a8054ae6ee84d30b098`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `748aeddff3573be6bf9f3680364bdf50177c8bfdb05a0c519fe59d248f1965fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c333d87b20f9164b73fb49baed32ab8f1a6b4ff1bfe85346b1eebdb4494b515`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b8bb25e2bfa87b99dc97b4c14d65a06225d3213393a77072ca94c688aab28fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc7f870a772ed4dc35b714a59ef7bdc470a3d7305387f01ebe3a358a33f0c9ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9ef8f61b356428856d646ed3e0d91dcf9ba1ba20d750325519dab0466a5261c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `562d652f4f4b917dc07cbdfe3d84bbd097a510365bbcfa8d3fc68f36b124085e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98bc3b597c14631daa2cccadf933c1158bc0acfb6a38e8ca7590a988b6ed80d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `334bd1a4a8fac347204710ef8e9a77988471782e46d86725a92a909d790276b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df6dccb67e015b06e35af379051995b091a8008a903a10103c75694053b9b168`.
