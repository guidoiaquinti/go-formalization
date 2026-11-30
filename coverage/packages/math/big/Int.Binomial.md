# Independent review of `math/big.Int.Binomial`

**Verdict: FAITHFUL**

Reviewed author commit `b86aac4` against Go 1.27.0. The reduced multiplicative recurrence matches the quotient oracle. Literal cases distinguish invalid arguments, symmetry, and an exact coefficient exceeding signed 64-bit range. The native overlay checks receiver identity. The corresponding theorem passed the scoped kernel audit.

Pinned Go and Lean agreed on 2,112 fixed and 60,000 generated rows on darwin/arm64 using seeds 17, 2718 and 65537. Seven independent literal rows reject fourteen incorrect observations, exercising signed and unsigned endpoint boundaries, coefficient symmetry and limits, aliasing, panic and consecutive square thresholds. Word storage and allocation stay outside the value-model scope. Long nonzero range products, large reduced binomial arguments, roots beyond 256 bits and other native platforms were not tested.

Run the [reviewer control](../../../../difftest/math/big/int-combin/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-combin/review`.
Evidence SHA-256: `2921ee19d666334992f148d9a8e422f8fcd2a7c9c1d1716e6c5b3289b9ef23e7`

I independently replayed 2,112 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `92593aa555d56f410d31d8c391550f6b683959a527533ee14db982f68dc81f83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70df914cf8786c1d0cae6d3d96005c571091c06a02d087bed1e539b37ae69176`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cece4c6bb29c486a68a7556a6b7149380884e79571f5228347fe0e6a0a0133a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63ec09b691590b4ef4896f034e87f018bc23f4bed898476de82c78c9b25c6f5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98718dc8a651da5e7a9deb460c944a4dd4ebd14992e12d73bcc23185706b1f8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c9a19d6f094a1f77e150e11fc57b5c401e285a6ece3a49640aa102f8fd9556d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2877dd140cddd85e1a49eae129b676ab4f12b7a3adc6185eb13a4a757acf187e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `758acbd94045ec3b1c79dc55414568159e15c6c9adcee5e466eb75764828db15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dafc1b01156834a9dd79d236f3377d2b8fe90366ee3195bda92a08d0d41a5b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `587cf6e80e022e49deedd80f9d048948eb8e144ef30dcc377fa9008fa8519083`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64444cf9e65e3ccbf69ccabcbdc2364c8277de26bf74a564bbf2e81a3edf9c61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10c3a8d88858a4efa39425f7abdbdbbd082a21abd5d77d3493368fb7c51a30a3`.
