# Independent review of `math/big.nat.sqr`

**Verdict: FAITHFUL**

Reviewed author commit `e0a26e9` against pinned Go 1.27.0. The single-word path produces an extra high word before normalizing. Multiword squaring detaches an aliased source. The fixture includes the diagonal, basic and Karatsuba thresholds. The corresponding theorem passed the scoped kernel audit.

The focused replay passed 60,390 native and Lean rows, from 390 fixed and 60,000 generated rows with seeds 17, 2718 and 65537 on darwin/arm64. Seven independent word-window fixtures reject nine incorrect observations. They exercise exact carry, old backing, detachment and lengths 12, 40 and 80. The scope uses normalized operands up to 82 native words. Stack scratch, shifted overlap and Karatsuba's intermediate state remain outside scope.

Run the [reviewer control](../../../../difftest/math/big/nat-mul/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/nat-mul/review`.
Evidence SHA-256: `cfd77068a553116ad0a7c1fae455fd4f7c6a3b49625a33cf72c153081a0c8a1b`

I independently replayed 390 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `b22a6d567d03e3eb10cc1f52c98732d84267b2114ee4f9e37cb28323ea96f629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51b5d8d643f6c72855370c70816b999743acc40605baa8ec7a278731bd25dfeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c754d8a5b1fc446a9edf35d3f025510a9e1ed009dd143e55788f6740c47bd307`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52c055b8c32d1af04b27ab6ca305982b415ead25b6400ab60bfce3e2b87429b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a64c992d936dd4b2beedfd59656f1f639751be2cabe481e2ae1e0208a101594`.
