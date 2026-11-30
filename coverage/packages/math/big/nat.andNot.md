# Independent review of `math/big.nat.andNot`

**Verdict: FAITHFUL**

The source uses the first operand’s length, clears selected bits in the overlap and copies the first operand’s remaining words. The identical-alias control checks that cancelling writes clear visible words before normalization.

Pinned Go 1.27.0 and compiled Lean passed 62,560 shared cases on darwin/arm64, including 2,560 fixed cases and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control passed four literal fixtures and rejected six altered observations. The scoped kernel audit passed the registered property. Scope covers ordinary normalized magnitudes through 17 words, disjoint storage and exact same-start aliases with the replayed backing profiles. [Independent control](../../../../difftest/math/big/nat-bitwise/review/main.go)

Run the control with `go run ./difftest/math/big/nat-bitwise/review`.

Evidence SHA-256: `74a9309b91d84c38dd74c7d42c9a0b84d09c6e13ad71fd48e4430a8c52b0fb19`

I independently replayed 2,560 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `fb19ef9b70b9862cee72908bfa474033fba4435f3c113c6de06b9f6dcae2a813`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8df7f4d15cf2ef3bb90748517b4d37af9f2d96fde7a7681b1e8399e332f1a048`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba88e3581afa1ad8348b7e34c8f07862a23b32625fc0b9c65724562def0cbb03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3a3bab86d9345aec3b25b15665b93ee87c1e67c966a87ef03681a2480593ccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6c10015be05ebce3a5486c5ec87c65be994ca99c6688382ceabb353d0291fd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19fbd590def1a0a4d884c42776ea9258a7a4b602f1162226f0d463b41242bbdf`.
