# Independent review of `math/big.basicSqr`

**Verdict: FAITHFUL**

Reviewed author commit `e0a26e9` against pinned Go 1.27.0. The mathematical square follows the pinned split between diagonal squares and twice the cross-products. Sparse fixed inputs contain terms across the basic-square threshold, while the native overlay checks exact output and spare words. The corresponding theorem passed the scoped kernel audit.

The focused replay passed 60,360 nonempty native cases and 30 additional empty Lean rows, from 390 fixed and 60,000 generated rows with seeds 17, 2718 and 65537 on darwin/arm64. Seven independent word-window fixtures reject nine incorrect observations. They exercise exact carry, old backing, detachment and lengths 12, 40 and 80. The scope uses normalized operands up to 82 native words. Stack scratch, shifted overlap and Karatsuba's intermediate state remain outside scope.

Run the [reviewer control](../../../../difftest/math/big/nat-mul/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/nat-mul/review`.
Evidence SHA-256: `e531ba857bd519577239422230346a51c3bad3c11260a1932d5f24033f23b4b0`

I independently replayed 390 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `3f55edf330e41b730cc11f1db297b98b5a266ba4a852504a7aad12a5f0cfc6bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ebf8e56df795d4219ffa215a81d2fbe7d042327b603c2d66841865b4b7e7993`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bcc443e75da5189243fbf75772a33cdcb5a87d6f937edce18e352f84bc422e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd198666f16eb844141b18e65b961e7e2202acce9c1335999d347d07d5b5d6a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66a1fa3a3440c428b57b3f94ff16086f39511ac613aba3d60295eab15d64965f`.
