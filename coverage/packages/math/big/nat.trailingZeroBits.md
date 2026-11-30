# Independent review of `math/big.nat.trailingZeroBits`

**Verdict: FAITHFUL**

The scan counts whole low zero words before counting the zeros in the first nonzero word. The empty magnitude yields zero.

Pinned Go 1.27.0 and compiled Lean passed 63,068 shared fixtures on darwin/arm64, including 3,068 boundary cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed seven literal rows and rejected nine altered observations. The native bridge checks that storage is unchanged. The claim covers functional results for canonical magnitudes through four words. The native comparison calls isPow2 only for nonzero magnitudes. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/nat-bit-observers/review/main.go)

Run the control with `go run ./difftest/math/big/nat-bit-observers/review`.

Evidence SHA-256: `cb7526fe8e9404b4d463ea9a403545c0e0be7a985dbf526f72c64304355b99a0`

I independently replayed 3,068 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `87a0adae1ade75bde3f04485f88d4bf10c15a9dd5a1318b7aeedf6401529d0aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0ac84666b3c15e45fea9c0648ddfcb177e6f73816a26657749ee9fae16c2216`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63aba21ad4cd5aa5e301f4c49f63d7ae94bc8960fbce6a18e966db86de3306b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bc8a435504c48ddc05d6015b4a272cce165df3bbfb7fc92af28cb83760542c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cb2ca0d893646cffc12c6d9af13e72848e71c32d1d832ee9c29eae7b9a7149f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33af9ae30a8272f2500e9d86317ad8116984a2511ec5f9679e771a20d86c4483`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af6a6abbee044cfae05b3a31767d3fcadc04578c9a6195d152e629825a52e28e`.
