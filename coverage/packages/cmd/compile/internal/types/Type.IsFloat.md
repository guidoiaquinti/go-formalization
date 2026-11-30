# Independent review of `cmd/compile/internal/types.Type.IsFloat`

**Verdict: FAITHFUL**

Evidence SHA-256: `e4b2f796a290916b5859b1add952b8523835b158be84e62da04063e1ea0d75ba`

The current Go 1.27.0 darwin/arm64 replay passed 43,008 exhaustive Go and Lean rows. Ten fixed controls passed and rejected twelve altered outcomes. The check separates raw kind words, special untyped singleton identities and direction flags.

Previous fingerprint `d021f3144cf60ed8e84172c98d86b13ab4e618b273c1f7afffe3450cc31f3027`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbcae414c5b19aa9cb51de9653f3f2c955c51ce03e83a173b18da6c2885ebb60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f09227eb7c182999a330222b779de7fe1229f2fa5c73e60e95d1343f365b1c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58b8a90fb2d1bd8993f126aaa025e49f62f2986827818a19c8bc9340a563c4c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2762666373d5223daebc9a9fdaddfb4372037b6c23191e7a49dcd47a07adc62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80ee2ce8b7aaedf78de0e7313ed839d48c95d727b0349c0de5033ecb2b050c11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a59cddb543efdeb832a5cbd3f8cd62121efba04a3dbaa090af12749742ddf516`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfedfa0940be7b59f76d1cb26bac5fec6fd44fee47382bc2f20348813e67c2a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a60b471c70694de595e89b35292ece86cb37ef80ffc1080194b3e15a88a51c15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `943fc0887954129cb20b6f98094a72fd6e20943e7e2575913ec49e711b0edc8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d40978ae83bff5815b00ed4aac88c1f52073ae37f435bbc4b687b503d8ebf76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46d86115ed66f4ad4e4ce918f7912ad8152ea7d3dd7680a69642610a91358d20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eabd0fc74d4294f06c4c9876528ae5799c60b06f1fe00d1381bc0f5435db0b45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3789f6ea4885201007a6a6f7e62362665670ce43b25911722aeba9042ef4a49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4af2c794f1891a159d5719bd80d572a60119c2b94b16fccbb19d700601128ed3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f283460eb01c1e63dcceb65fcf2242f0be75f4e1ff125ddbb508eab7856bace3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bc4e8f96a35c3d6d6541dac7fb11e0efed7b6ec051b02229825a5200c88e51e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e35ac573f89f671aaf0116e095ea4f03390469912e7824f9f955c204d020706`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `474cbb5855686081bbb24a789016010a3893f74c03bf663f46c7b7c82df27d98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97e79b92a3874d846080beb0eec8e8fe38b55db2113fdd511f0fae92a19ccca1`.

The untyped float singleton qualifies despite sharing its stored kind with an otherwise non-float representative.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/types/type.go` and reran `go run ./difftest/cmd/compile/internal/types/kinds` on darwin/arm64. The exhaustive native, independent category oracle and Lean comparison passed 43,008 rows across the stated kind and direction domains. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/internal/types/kinds/review` checks ten fixed observations and rejects one output mutant per declaration. The evidence covers metadata-only observations, exact untyped singleton identities, and the four defined direction flag combinations.
