# Independent review of `math/big.nat.xor`

**Verdict: FAITHFUL**

The source copies the longer tail and writes the differing bits in the overlap. A literal fixture with the same first input, second input and destination checks cancellation, writes into visible storage and preservation of the spare words.

Pinned Go 1.27.0 and compiled Lean passed 62,560 shared cases on darwin/arm64, including 2,560 fixed cases and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control passed four literal fixtures and rejected six altered observations. The scoped kernel audit passed the registered property. Scope covers ordinary normalized magnitudes through 17 words, disjoint storage and exact same-start aliases with the replayed backing profiles. [Independent control](../../../../difftest/math/big/nat-bitwise/review/main.go)

Run the control with `go run ./difftest/math/big/nat-bitwise/review`.

Evidence SHA-256: `2db6556f7e1c3bcc46a6bf5d6da3c06e3b64f5ddf4294e9ea2792f39aede83a8`

I independently replayed 2,560 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `18b588d81253d399ab2b3317504514c7acac1bb9047665a6e163a5e101de4cc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f9d0701f21fa439fe6e51f972b05bf940b862784f46169b382a834dfaed47d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7108f2644f87f9dba612fe9432a0b4966118949adcd6f7040d4c3df96897d882`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c858b32606b7247cae90ac8b332d65ddbe5ab090af54496b6b097d821b1a59c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdfd4dc2d9781ceb39bc7164f418b904697249160ab12d246475c3fd2649769e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `146bf8d1ab5c30e3f80dd5517d54e8d67c6d497e69a2d33f06bcf6c6746bef8c`.
