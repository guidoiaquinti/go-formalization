# Independent review of `math/big.Float.Float64`

**Verdict: FAITHFUL**

Evidence SHA-256: `490d1db669c911cb940a9e28085f6343be33c4c1d9d0de374c86a0d07ab1f508`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7fe874800b14c2a8f370c9ff017ef3c9138f9cf3c0680394a3db2f7d07457453`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `dc0f5afcb5530bd7133e5843ba8035c70020e89e6616164b0ab12276efcd2e09`.

I independently replayed 4,320 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `e2d161d4950bddbf9e701c7a24afc716d106eb7e83ab3e9b7758b6462019b916`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a86d14c02dc752fc288db76425ae03d246fc156b55195a80fbe41101a25054a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a975715b8558097fd6a63f406689b57f8e6c7f1e4c0e91d46b540d383a22a400`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1b4f3ca89693520729a7294ff79370cefdf1ff4a2dad6b9f8585091fb6204be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04b536a1c4833342f8b76be7575320f2629b164b22928e53fd2ea0d7abb38bc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28523a29cec42ad0956eebbb3279c188f09c8ca88eabd6b443b190b0fe026a0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bc661d6e081ae4a95b52073ba73684d00e2cf816732de05d70df22c6176583c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `478a01da05720c1b56c8b98a3dd09116a0f73efc0ed2c4fc5d77e2a686dafcd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `857ed644ece22999f254e13436a7eb259f23e32dfc851f9c453b65b8275135fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef81d3db06809ca9df67de28b5407c6aa5e74365e7f24fabee292662560b7e91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe498226734bcccfd81b25121a9d0c29ac707b54dc9a735847f3ce89c6352d01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e38c24b1f9d4d1eff2ee84c1e0184d02278a1c2969f7ba1bf85f4e1033102ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9004868f4e4866651f729138bbf6e86d02a577f496231c1eddc6505b1bb02861`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75529786a0b79ad633eea2f247d8ef82e5077cbac0ad2387edb074b7f1cf3a26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `232bf0eebe07dcfc8ebb117478d34dea1fdf546bc28d0a46cf39d4499b681612`.

Returns IEEE nearest-even bits and signed relative accuracy for the corresponding binary format. Covers subnormal rounding, normalized carry, signed zero, overflow and input infinity. Both methods use a fresh nearest-even temporary for rounding. I checked subnormal quantization and the sign-relative Accuracy, rounding carry into the infinity field, exact signed zero and infinity, and independence from the source Float rounding mode. The native observer compares exact packed bits and checks that the source magnitude remains unchanged.

Pinned Go 1.27.0 and compiled Lean agree on 4,320 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Thirty-two independent literal fixtures exercise both even and odd subnormal ties for each width, the overflow midpoint for each width, and signed zero and infinity across four nondefault modes. The always-Exact accuracy mutation disagreed in 24 binary32 and 12 binary64 observations. The claim covers the registered valid finite dyadic and special-form input range. Extreme internal exponents remain outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/float-ieee/review
```

Evidence SHA-256: `Evidence SHA-256: `6abedd3faaa02c6dbafa092135b1fafd9b62aecc2414000afe9d732d541d7496``
