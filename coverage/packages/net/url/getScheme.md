# Independent review of `net/url.getScheme`

**Verdict: FAITHFUL**

Evidence SHA-256: `050982b09d37cb39c87a2c9093fc6a1b7f2d29c135b9d2ca8f92e3ea14aa128d`

The source recognizes ASCII letters first and permits digits, plus, minus and dot only after the first byte. A leading colon errors and an invalid prefix leaves the raw path unchanged. Lean preserves original case.

The current replay passed 66,608 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 11 fixed reviewer fixtures passed against Go and Lean. Lowercasing the result and accepting a leading digit each failed a control.

Previous fingerprint `6300db75de428e727f38d620421945111c1a5de22fa97423ddcc61bacb803998`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `914a104ce4c170db9590b0eee4861af0b903b29a2b24d1f8256063087a76119c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50e6197abd1a07a4a1f0e2a3b4cda34457bd2658dcb24bd28c64a541ab6559db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94318dbfe7a01b331e2807bbd216770d0e5d9db8fee0a98a8611d3015f3b580c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9e643762b7d6139370c5f650d54e166ccd2c1a793821640214248fa11593d75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9908c6583322d92e2efcc6f6fd4726a471610047c77ce3fbcad6fb1cd5cc50d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c664342bfdbfff65b931d6d9ad4999db13fcc0acc494e3f397bc20777c819cf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71c93c32f778d38ea40e1e6b85ea2fbd4d8918b1b59966fdfc071a854369a28f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b1ad7cdecba2bbfa97b847d8e4b6ba7287fe1b15ba1debe26c30a8cda5d0fb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47ee8cf4dca5229ce00c442907b30979415484edd8343d3306983cdd7483cf59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb172d3aae0270cd53f6e51caea3a812bac71d963ab8763681c05e2a38becbc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e205e7fb5a63efff09cfd2d543850ee2e77013c64c6649becb1cf70df055390f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00d6edfea20c26d71159ed449cf484819dc7f03583551a1cfadbb966932876c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fa1e0535dc221b8438506ca2e4bf6166b6ecb7c96e8e02392c9ae2a9acc474f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `083b0dc6a9ac946858be10f4af7b455a2f5835b6736b794516baa1261c270a87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8edcb13d33e14df16f0122fe0e660aff6d70c624393afd91b380aba925f2db2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6f624027e79ba311891cefda5b294cddb0abd6e0cc42cb28cb20f4074343f24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccd312a3270b0580db14c6622e4f5400db35dfe4fcfdc36c3577fbf2107d80d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1bc794b0a9509ef1a7a4782d6786e2cfd4380e86a3fa04b239e214e40d90339`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1cd82047d13e1eb0778b0d9b801ce22a9ab56f45bf4017d5f02305f4462dd1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e22e4fb8688f88488f043bffe615b0338377339ef5920c7207dfc958dff66b3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `934b9db04fc809fd77273c8f3816a4dfb5fd4280c0ad702523c1c78036fdc9b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd7827e07412025c69dcbc369f330c354bff72aadaa4ea1ae9550d1d0f767bd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1fbf844144be433a33d0b4eb8db8d5d5887ee7403a0fc1fe333fecd96f355ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f36619e7d05c748acb6c155aa27b480e059838b788cffd41eb533e3ba0beed3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3322a1ad6714162062ea9fc63987ed9c4f65d061fe570d6f3aeb9deafc000e68`.

A leading colon yields the exact missing-scheme error. The source retains valid scheme case and the raw suffix. A leading ASCII digit keeps the unsplit original path. Pinned native Go 1.27.0 and Lean agreed on 126,608 author inputs, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Net/Url/Lexical.lean) · [Comparison](../../../difftest/net/url/lexical/check.go)

The independent replay, `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/url/lexical/review`, passed 11 native and Lean fixtures and rejected 12 altered outcomes across the group. The scope uses feasible raw byte strings and excludes allocation and concurrency. [Reviewer control](../../../difftest/net/url/lexical/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
