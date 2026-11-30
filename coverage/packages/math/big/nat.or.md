# Independent review of `math/big.nat.or`

**Verdict: FAITHFUL**

The overlap combines both words and the longer tail copies through. A literal fixture aliases the shorter first input and forces growth, checking the old backing remains intact.

Pinned Go 1.27.0 and compiled Lean passed 62,560 shared cases on darwin/arm64, including 2,560 fixed cases and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control passed four literal fixtures and rejected six altered observations. The scoped kernel audit passed the registered property. Scope covers ordinary normalized magnitudes through 17 words, disjoint storage and exact same-start aliases with the replayed backing profiles. [Independent control](../../../../difftest/math/big/nat-bitwise/review/main.go)

Run the control with `go run ./difftest/math/big/nat-bitwise/review`.

Evidence SHA-256: `1ad929cecf722803a6601534a0e823756ca7965158a323eb243715156351ef16`

I independently replayed 2,560 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `e06719aa1cff86e4c142ebc970b9e7785f6af1f7b5e59b84e13f203fcc99b28b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb76927d824fbc2ac7f2ba63b03efd66ab588c30f71256f52d6604ba330cc102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22873bc6ad58ab793a0599be4417a17e0805ba5af3cd26678f88b9b06347c37a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `531df31bfd6a57a717f25d80b7c654d66f33ed9f0efc6f455d10109ae16f30d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be19c4e11a61e9ed73463273feba236ce86fb3f2428b72eb2bce3ab88dd750bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7080abee3fe19f6185bd1914dc269d2a1696c3101d9b22d8d13b78d5b04c019`.
