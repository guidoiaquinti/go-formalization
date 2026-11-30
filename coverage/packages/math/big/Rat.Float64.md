# Independent review of `math/big.Rat.Float64`

**Verdict: FAITHFUL**

Reviewed author commit `e57e69d` against pinned Go 1.27.0. The direct public call reproduces positive zero with true at 2^-1076. The fixtures also distinguish negative zero at 2^-1075 and the smallest subnormal. The scoped Lean theorem passed the axiom audit.

Pinned Go and compiled Lean agree on 1,960 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Eight independent literal fixtures reject eleven incorrect observations. The direct public controls confirm the two underflow exactness documentation mismatches recorded in FINDINGS.md.

Run the [reviewer control](../../../../difftest/math/big/rat-ieee/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-ieee/review`.
Evidence SHA-256: `d8c383fd3f40c7eb1fd3a059ef24d84c8a5e6b0a30971c9075f18356f9b7ac3e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4d2afd34ff8120ac741dcca4647fa1170ded3a281466e1b38e99da742afe86f7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9795d02194b56441959a069388aaf2e38eaff191889f53f0d673bea9242c1402`.

I independently replayed 1,960 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `0534bdbce077595bcec908e071fcfd9fb75bce31fc7b28cb93a00696669baaa2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f4a6ba949b3ee07614b6e0a789f29219c9f45fcf9679fbd99d3813505902306`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ee09e096002d9e63714189d433af812b3ed32bceda5a92dc37cf58f7c734f95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4f16252317a9baf1734ccc31fa434af5d580d203a183c1bb71d44dfd24c230e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbdadf2c425e1c0c51c89e73455074526c2473635f4e944c3faf436d93d133b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f89d49a0d5459d553e641bdca61e07e34c0fcef0b42d452ed0665233eb17c2ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d719db25e5705ef69febbdc3c79bfb1828e73415fd96043e2eaa1d37e75c2e9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fc3e698ba9d9b068b03f8c0fee0fd8e97066e105d019c5d3e1323a529b77229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b91bb773b02e9316ac0368d653e6b69e918cca1eecd467ab50969f11ddcca1f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fb2f3b2709e69be994ee396346e7119f2c933f59156586d793dc5086fa93f9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f0f75aaaed3ef34b4a515ce7b4b04946b895b04b84e9a230a05566dcf164667`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3b5770943e8814e795fd68956e332aa7abce6919f92b01e8552e88c43fd6a73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a016cdb7beca0da9220bcd4b38c39dc3cbe9aed23ab99f9e3c7f8c37aae36038`.
