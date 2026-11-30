# Independent review of `math/big.Float.Prec`

**Verdict: FAITHFUL**

Reviewed author commit `1c2e687` against pinned Go 1.27.0. A finite value can store precision 129 while requiring just one exact bit. Negative infinity retains its configured precision. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,236 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject thirteen incorrect observations across the batch. Native review ran on darwin/arm64. The model uses initialized floating-point metadata and normalized finite mantissas.

Run the [reviewer control](../../../../difftest/math/big/float-observers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-observers/review`.
Evidence SHA-256: `be8516f451ff06cc872145c8ba88c467812c7a5dea544a8c3b5b1c8f9a0b6b3f`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `107c616e4df5f3164571fbaeb84a5501991aede4f7127cdf55218ab49c62bbce`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6802e2a128329b31d007244e1f9ec0cddbef1d97a89cdc0b79a114166762999d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bef467d9328b3606ecec18987095d2fbfe5479ed41f982ab4123f59fb220b2cf`.

I independently replayed 2,236 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `df7337b382fb955c96f9b27d061ffb4ff206bf6aa47c095d12abef379eca5123`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddc0ff1497ed6d37acde4413d460fbbef9fc3b3aaba69a271e1a042b8d746966`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d8033e73babd8f0aef68c3510c53eee6f21b31ee6695858b60f82229f2d79c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8edeacf2d66fd90524d2f62b945d53ea7c6154c73cd4d184128a89ffb7178dbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c702f7088a89c1044e1354eeaeb7c40dcc453aa4121201d6c1b965df1157fca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2db33cb54ba4d2be5d6401fd1b89449ad5fab8b31a6253a16b72e845f6baebd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cb1a3033871ca5a4c8b7454cad8b115c560b053f6eda8a26b8b4e8832fae024`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a66c4782e779592bb355633b7f76963b2f024976323c0caaf8e878a481bdc8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `582d8884c06d03eeb1a269ab75e89fb89b52f798a0411785c26a57c4d7770392`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `870b3df57b4d57771ddb27244caf087adb30d2c7f423391103b86399e325635e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `781bca0531d69a18018076d8f150268e8ad55f0a52c432fef932de3b39d062db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce0dcda198143e8a06692989f8dbf254292dcc7666c6e8ba440d6be914bae33f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fdc5c3a397f5a8971efa9c96532ff1417fea9cbefcbcc61adc61279cd1a0aad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af3f794275bae6a7498e90cf9bdfd31bf813f0bc01b1252430fbaae420ead4c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8dc8b76e4f28f2a87eefd4705088d0280a5693bc4d582b0e50c7440ab792d64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28859622a7fd240ff82f967b9a027698199a51eae4978f099cf601b096ab096d`.
