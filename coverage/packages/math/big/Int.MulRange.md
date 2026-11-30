# Independent review of `math/big.Int.MulRange`

**Verdict: FAITHFUL**

Reviewed author commit `b86aac4` against Go 1.27.0. The signed product handles the empty and zero-containing branches before mapping an all-negative range to unsigned magnitudes. The native overlay checks receiver identity. The corresponding theorem passed the scoped kernel audit.

Pinned Go and Lean agreed on 2,112 fixed and 60,000 generated rows on darwin/arm64 using seeds 17, 2718 and 65537. Seven independent literal rows reject fourteen incorrect observations, exercising signed and unsigned endpoint boundaries, coefficient symmetry and limits, aliasing, panic and consecutive square thresholds. Word storage and allocation stay outside the value-model scope. Long nonzero range products, large reduced binomial arguments, roots beyond 256 bits and other native platforms were not tested.

Run the [reviewer control](../../../../difftest/math/big/int-combin/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-combin/review`.
Evidence SHA-256: `c11fccf9b3398f31dbf5ab727ee22cdb63f75809d6824a6c7fa2761a4d86783f`

I independently replayed 2,112 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `5e7b3f0a27d3ae2f68525f4890b65ed265e7ef7a08e13dd515b766649c6013c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c840897602e0372ac3464a4c8181638b4be7d870e93468447a22449586f382cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daab80d1bf1ccdb01a6aa3d77de82900275a2c25d64e59a33130c9f129045dcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d850d7ba3e404d325a6fe3cd9c9f0e78ec8d83cd208e4af400447a42af3e323`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd3d920201c0f47c5703d3bb6d5c5caf0288f9e14b8251f2d96bdd011136b9b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `064156a2dd9dacbf52ae75fd0eee07246669bf963bd70dea5aad5d19f2c4143d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af45d6730bd507836a6d9c54b6dcd39841b6da34c3898b4e8bce35e94fa9d968`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1584edb345c99ff7ab4989211574c443fcc9fad259298b752fedbc3a0128dc4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c5c6bd1d95fc38286b2e997574ae2b21d8534c206b61e4f2bf0562c204d079f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74f89127606a60d219323fcaf49ecc34e432062548214c834b504b0040cef013`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ae62f3cbe25722f9231908f12f60388c93b837200f3225e2596e7a8a1c1972a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5728dcb016a8aec3ef4b5645971b9540c3f85bf96ecf13637fb968c4fee7aee2`.
