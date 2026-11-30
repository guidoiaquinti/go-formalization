# Independent review of `math/big.nat.and`

**Verdict: FAITHFUL**

The source writes only through the shorter operand and then normalizes. The control checks a one-word write into longer initialized storage and preserved spare words.

Pinned Go 1.27.0 and compiled Lean passed 62,560 shared cases on darwin/arm64, including 2,560 fixed cases and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control passed four literal fixtures and rejected six altered observations. The scoped kernel audit passed the registered property. Scope covers ordinary normalized magnitudes through 17 words, disjoint storage and exact same-start aliases with the replayed backing profiles. [Independent control](../../../../difftest/math/big/nat-bitwise/review/main.go)

Run the control with `go run ./difftest/math/big/nat-bitwise/review`.

Evidence SHA-256: `13a53a881b4b6a2056096392f852142a589e61bf7875b2e057d08b86938725ab`

I independently replayed 2,560 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `c73a5b5bd191a91fae9ce16e38d816ebd0c8fb27eba3aea584d1161548600ae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e897aadf142f5cc210afcff78d57f4d086c86060ee5422eb9d658f77bafa2c66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `268343ac82195f07db6ecc58906afa99a2c626dcc4ad4fd92f61591f4d597e43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `227e48325afb79e49fdcfa47b9482408cf3338cac98b9074d18f8ee396adae2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0260772450ec69d3f64f6a31dedd66303be6d716ad05339ab731257300d43367`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abc7fbc65efe786e518dcd00779a2680d802fa1b41a2b314664099500e63e0f8`.
