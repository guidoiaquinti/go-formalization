# Independent review of `go/types.Array.Len`

**Verdict: FAITHFUL**

Evidence SHA-256: `96ed4bd9c801414ad7cfb2ee0aeb3b578cda3efb060ee90016ba8fd46cb549b0`

The current Go 1.27.0 darwin/arm64 replay passed 61,008 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed and rejected twelve altered outcomes. The differential checks exact field and identity projections for nil, zero and constructed receivers.

Previous fingerprint `b4c1a3adecde1f1b059c4297b4146c06d2cdbfdf305706864b1ccc18c3aa8cdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e04a3f20e9196a2ca63579d7d27429593d0363fa95c1fcfe65ae3fa99bfd5b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dfa5ada7595a9de33f326c6d09a73283cb3d351ecc65b6ae0823135d9cec430`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2639a0f1250fad4e2a77a2711436490ac5071a86014b9bd5ba0c209316d5975a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8678b4585843f3e858a646aee75b1e5805e84d795572e0c96c89eab0851b889`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7393f7aaf26d7ff969933ccfdcf849282691d28852552820f37f81eeb38ee63d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9758ecdf3dab2761b2175f8581b398dd9602c9c808beeee5b9274f3bcfa8a994`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcdfed82d77b7a5e150c6d0ea80f1c4610f86e3ef5bddf54c0500ee9d8747575`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dc4ae1ac97f9f375b1aca8efe6d41db2b78ce4691804ddd7b0a495c03a84fd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f23d486d87c1203aebb525e185a275022d6abbc0e6a170303e34a87d3477d7e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `235cee5e27719fc5e9df85bb805d1e628f76f638903c777fea670bbf6e4db157`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c72fe3e3458b33cf855bba89c5eee90204ea47bd866a8364aa308b0818e5404`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `957e46957f229b57ec3dbcc044fc7e642922da31bc4bc44112a922d8042b02cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dddbaf862da7021b26dd4901dd2c98cf589622919d19374173c2125648983a32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7db2e1abea86eb893745ae8a40c3e8dd27018ba7ee144df38cc51cbb9cb32c08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9ec204699aebb538f73048aafe7e68ff9dba9dde1573623f80cfe25393b88f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9717e7b52344526b8489662303b904922dd64f75ee97135048d103e69c2cedc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d43206757fa217f0834b768bd6d994eea7ad4957fb67ce00ebef32e3e1a30c24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d8dbb7f2fb8949dd894304b77ba8db30e1978f325e6528f6837b50d2ffaf9f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00d2162f6963fbe370c3fb7e975a562074d8981224b51577e6da8f16fdfb42d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `808e3ecf6366ded421bebb5e92046398c26bdb115b753dc2d3cc62814ce4ccfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a8e664f0a57c5d87bbf71209de2297446eba31ab7760af88dda544cb6173846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `080c565953c7acc2143ba8d72a25ecbb30be24969963d8ceb678f8e8d7a9d962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c40254ddfc77e7b3039e5c92c73df5e922379752353d2e801b9464b58dd1ddd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67d2c920cdb8ecfc67846f6116f1e0168c539a81dbf50528dca8ef63c6e0bf32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65ed1708a287a402c5047a205335c705409a139c7a25d0d54e31c4c87756b330`.

Returns the stored signed length even if negative. A zero-value array has length zero and a nil receiver panics. Pinned Go and Lean agreed on 61,008 observations, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Go/Types/ArrayChan.lean) · [Comparison](../../../difftest/go/types/array-chan/check.go)

The independent command `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/array-chan/review` passed five native and Lean fixtures and rejected 12 altered results across the group. The native fixtures check object identity. Lean represents identities by symbols and models the signed native width. The host replay used darwin/arm64. [Reviewer control](../../../difftest/go/types/array-chan/review/main.go)
