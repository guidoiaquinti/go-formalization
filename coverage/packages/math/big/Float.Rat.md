# Independent review of `math/big.Float.Rat`

**Verdict: FAITHFUL**

Reviewed author commit `ecce848` against pinned Go 1.27.0. Finite dyadics preserve their exact signed numerator and positive denominator. Negative zero becomes 0/1. The native observer checks reuse and confirms both infinities preserve a supplied destination. The scoped Lean theorem passed the axiom audit.

The pinned Go and Lean driver agrees with the oracle on 504 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent literal fixtures reject eleven incorrect observations. The scope covers signed zeros, infinities, and the registered finite dyadic bounds.

Run the [reviewer control](../../../../difftest/math/big/float-conversions/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-conversions/review`.
Evidence SHA-256: `4a2d71a564e2709d088c2087f720e5f2d509aa72a3857fc0da6be745b671195c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `753703f2fc1e3f35d98dc88ae0853a1bbbb75760829b532daf90775e87657a3c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f705c78b02172eacce4c167a8743a1af935f0dd0272a9249f20b2916d377a922`.

I independently replayed 504 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `ea69df80c620381927b015c03eab9efdce19e9bfa86d9fdc8bcfaf1d64878df9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf9cc4ee4bfce9eda39ec111998637e134fbd7dfb2e75dd72938a3a797211c1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `742b58b7808893f2717b15ec31c232d906b493f6a43dcb7b38fb0b24c3dc6d71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `629b414f74a6166675b855e857f3ec270c17be8e61a4c80dd29fb5fcc1614fd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fc4da70a2dff1009ff70c0af073770ffc7812a2e59ade4a898ced814c5fe1d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `518fbdcc6ebe42a3a4f418f48690602161a4e957178e2e50914f8289afafa123`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d0f04c039283c6a58ab6867de143698859cdbf8b69244994462678d9fdae145`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2ce97328da9c5e4de7cf76ab7388d87dcd7532e52f20eb3740a5d44aef93c90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9aaa31099ad1785b5022d57b021c10d62afccb0bd2091473664acfc9a69ba66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36ea678ea51186448a9e7ef59bfdee0360de4729e474f99b0011adc58043eee3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd1906428c92c32fc795d8db72857bff0b7748ad01f895535db9a0f5f49eeddb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d94279c86d8b2da52ee32bd5608f49953d90fdb97f8d99e6a9ef3e3b0d8f6cca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f1950b71c6074e49ab358195f2fe0ec9cb651232c2e9c0726973da67eed1e84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a47fafe78660e730453e89de814478afcaed4a2c478640ee71a11b6d86e5380`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40088b1f8b0c8a03a5183d32aeb4434615e8214938af67fb1b1e4a80e7ac6c85`.
