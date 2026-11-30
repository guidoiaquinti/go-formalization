# Independent review of `math/big.Rat.SetFrac`

**Verdict: FAITHFUL**

Reviewed author commit `352c8ce` against pinned Go 1.27.0. The numerator sign is written before the zero-denominator panic. The fixture recovers the panic and observes the previously positive receiver become negative.

Pinned Go, Lean and the Euclidean reduction oracle matched 4,056 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Four independent fixtures rejected eight incorrect results. The scope uses canonical inputs and separate receiver and operand storage. Native checks exercise receiver identity and copying. Limb layout and allocator behavior are outside scope.

Run the [reviewer control](../../../../difftest/math/big/rat-construct/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-construct/review`.

Evidence SHA-256: `7f6de624145bcb75abb92affcdf518d6a7efad3075585cabd4c29e17602f82e3`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bb2fd0da22267b279d49f76003067cce1957bb6b1e977488626fa1a9fd912242`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2d276d17784e5d0b2eaee0f1fe4e592ad399a3c2866cda8604ad310af0cdc196`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `24b8e127c68db48a89274ec662c8d4ece280cfb2c45eaf6792b8b00daf509068`.

I independently replayed 4,056 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `60f97c424970e57f28b29728619f1735b38320d1de564b7c2039878d6715e31c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2ff8a759158c734f6aa0ceb25d07ae4bd472a19f08d8a25fc8dcea7ce18c094`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8290d37095267e0773b87cb1149a16b971868c84c6ab08e7059d47e8112d6e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6be8e158e782130afe8de9b86c8b46fb5496fac6214aaf3adfc111f7897d0f3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17471e188c7f80a15e689385a5a42869e16f94f5a884c696751eaa9e8e0479ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f84e70815c4573113cf962d0cab0f6453dca91adc45d8359425d445028fc01e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `577e06049976a2fc4b6cc4f6c94a307352bd2fdf3096252ff94cf5c926e123f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6072fcad67e495e78e4a5757531485271879795c84ff62b510ae708b653ae68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c25374a5f5ee61a0dbac54c513ca10ca7b56178f6fb8eec204482a052bf7a95d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29585de18595ea472686e4d6858919976b4e2951f4214ed1b7f39d1dc764003a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b55736ed6276282f7bb6c0d5c5f7617f08b6d3a12c52ce885f63a754a5c77044`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64ed6635dbb8b5993a50c354fa25219590fcf5bd82cda6cf0aa25c615f0e4af1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df2b69e64ea546283f7515428024cb4b60523c1f4831eaff11618fae31961506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `609c2e9e30ef7ba895adf4cf685164b27a3f0be1efac0868d71322b49c934f22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8831850d85a2945df461de81b5a1b7ff7768f09446aba6f4e7f07768a65564c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1d20c837cc2c8c52850ae93e189a7160a8ac4b7a0cdd5ce3b0bc7da28ef2d57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18e95bf59df540b1fe02cd853cd661ef665ab57602544dbd0d957d7558d76bee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93b69007012352c2f8c1630bdbaf2db62d56df280755b331a197542b3aa71c7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eec50b64380be76f97a7315c46660b1ed3a4e0d5118105f85e52c07759096f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `762b1522091bad27c6b7f538c2f9c61650ef34c34638d7c73db712971f316d02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bfe7170f591d98382009c5a750f9d9ac66713d141436909e0751744098b3dec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e479b66c8127fefa8d7950c590cdc1e50f0694ff297019b3bf6ea14094ec514`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5800516cf1b82a41e22b63ef00ad1a96766d253ceb09a161f8327db9049da95`.
