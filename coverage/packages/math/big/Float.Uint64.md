# Independent review of `math/big.Float.Uint64`

**Verdict: FAITHFUL**

Reviewed author commit `ecce848` against pinned Go 1.27.0. The independent direct public call to Uint64(1.5) returned 1 with Exact, confirming the documentation mismatch recorded in FINDINGS.md. The 65-bit significand immediately below 2^64 retains Below, while 2^64 saturates. Negative finite values return zero with Above. The scoped Lean theorem passed the axiom audit.

The pinned Go and Lean driver agrees with the oracle on 504 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent literal fixtures reject eleven incorrect observations. The scope covers signed zeros, infinities, and the registered finite dyadic bounds.

Run the [reviewer control](../../../../difftest/math/big/float-conversions/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-conversions/review`.
Evidence SHA-256: `1e39d17ef87b1ca7eb06dbb0a85b095402d85d2bd8be1be3a664a25daa76fac1`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `78a08d95220b1747b05f7d1248163edc2274c4054a34f0a83e763c2f21a20d7a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cffbb3802cafb8031cf3872b395d984260cae425a7a2e4c2a3e6af50ddd68e8c`.

I independently replayed 504 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `bdb1b152721a6f7cf19a05d68c0a5febcdcbbb7abd067f4974afb20e6e37026e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bef081d0a5ecf63eef80e8a7c0d5964caa916f4a18f3d52aeed1e338457dbae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcfc5f5f7321b1eb3ea5b8cfa02af5603c928d2e44c334cc1e00dad211389d1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dd6e72e03f0dfec6ef5a9ee8b544d87cda08dc56af8f65133fea0bd29198899`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56df24d6ffa6435291e4f0be441f9ad719f777dc804b97050e3087dc05be0991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc161bb650e5e166a59270de550e298e639dca59ee9587f68f81cc23d0b65bf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1a73208b75205fbd5a773384e1c66701b7afa822a3d5feb9cc25a333f4a04dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a11a2c052ba35937bbeb6edd970d116c998afc7edc911140cb41155d9984028`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eec952817a360fac4181f2a2f9de000b3d47e90d7a3e5c38213bb43e77e1dd9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae766f0a13e63424ab6949a7fa312b3fa61f3ee58949859d2eb47ecf32e0d50e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b857b334aea3db51be4b170ed1d3679690f5863ef340dd193fc886ad8a4ab44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1518cc3b3525e01bf486ae4bbddc5c95963cf08c8889aea89b543ae1de0dffd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d0c676432d6fc854d14c81220db3410acadfa623fbb03560fb74796de955c10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f1cbb6cd47068a28d4bf211555dac7f1c9eb3e5049a2301b23377d80b92c313`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b98f68ba75c1cfa0dcc80a5b9789539b20184b2b710d937cabca12047f91dcf`.
