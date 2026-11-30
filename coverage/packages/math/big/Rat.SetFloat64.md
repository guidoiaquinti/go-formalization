# Independent review of `math/big.Rat.SetFloat64`

**Verdict: FAITHFUL**

Reviewed author commit `e57e69d` against pinned Go 1.27.0. NaN and either infinity return nil and retain the original rational. Signed zero normalizes to 0/1. The smallest signed subnormal converts exactly, and finite conversions retain receiver identity. The scoped Lean theorem passed the axiom audit.

Pinned Go and compiled Lean agree on 1,960 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Eight independent literal fixtures reject eleven incorrect observations. The direct public controls confirm the two underflow exactness documentation mismatches recorded in FINDINGS.md.

Run the [reviewer control](../../../../difftest/math/big/rat-ieee/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-ieee/review`.
Evidence SHA-256: `e93d4e70b3b16ef2a821498b7522226a837975e070f9d37ec86345368133a11c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0830654dca9a4d9290714ec468a6ab98237f179a91b27800568281133300f012`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f5a522d7968656787011099f538cd1506e6a4e11b73b0565c936eb18a725bedc`.

I independently replayed 1,960 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `5eac55003cf47fb8d1da76c4c3352448b2d48d3d2bfecb78ff29c20ad4f6b754`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcd0bc6923c764284c9fa1e491d7cef4fc6bb31e1d657dfced24c0d485b2f496`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5b8bce9295b9106dc5588ddaf77dcab0eaa3bee562a8af33a1064abb3f570d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12e728b6e01b02d6009371b8061f89385967b7f3a646d8f5a404b7c76ef85d5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a93c8bc9fc44fd7832d212729de081417c0dbb476bc01ebc839a7ff326114d28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b477f744aa36f472867ef4b40520de03001b7111f9019e4fa0db34ba7764add`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb5baff1c316e3a8c099f39e87a8de9295e4ea1bb7b68c453e438239ab1ba59d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0267d4e12a675a95c1379925a544f64294fa23329e33999aa63bf73b25a24a0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c4cfaf5729a666db9065205065d8e67bee504cd657f4e7a1be29dd336ada747`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84fd1c5ad69ef106bf344a02f4361555f5af7485a4ee93472b27fe7c2c7e43e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d40223a7a2089a194f2e26aa73d2890e2c8d15c5b6e7a3616d5267c9b378c9e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60186d9cd90e85722f68ed7f798451df9e6a0841785be4a05016d4a1bf854761`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18e6e3d1ff2169ae4f379515be7fb7c4b76e42e6159a4fd2e579b92b6ffec06f`.
