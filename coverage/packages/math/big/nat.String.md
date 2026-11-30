# Independent review of `math/big.nat.String`

**Verdict: FAITHFUL**

The pinned method prepends 0x to the hexadecimal magnitude. The independent literals check an empty magnitude, lowercase digits and a full native word.

Pinned Go 1.27.0 and compiled Lean passed 63,584 shared cases on darwin/arm64, including 3,584 fixed and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control passed four literal cases and rejected seven altered expectations. The scoped kernel audit passed the registered properties. Scope covers the registered native word arithmetic and normalized magnitudes, with disjoint or exact same-start storage. [Independent control](../../../../difftest/math/big/nat-scalar/review/main.go)

Run the control with `go run ./difftest/math/big/nat-scalar/review`.

Evidence SHA-256: `5512b0e47cae5d1ff27b98fe16b715e3ccc47adc2e47bff29c31b7dcf6e3b4c6`

I independently replayed 3,584 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `ce18d11936b56919630c37695ff1d31cdf410f168f4b617a53e1d331d97f2328`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fdfe3a5b66160899386ca2f74bced7c877f1d6a221b3d4175d9e6eb3876faed`.
