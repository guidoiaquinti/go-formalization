# Independent review of `cmd/compile/internal/types.Field.End`

**Verdict: FAITHFUL**

Evidence SHA-256: `6143ac472c1240f23fce2e6b1a55903196fcbcfd9ec56742c221307d5b4e6117`

The current Go 1.27.0 darwin/arm64 replay passed 66,144 Go and Lean rows using seeds 17, 2718 and 65537. Two independent fixed Go and Lean controls passed with mutation counts [2, 2, 1, 1, 2, 2, 2, 2, 1, 2, 2, 2]. The direct comparison checks copied metadata and flags, the sum of width and offset, and distinct field and type pointers across the registered receiver shapes.

Previous fingerprint `a8c2afc1066f0fd2ea201b72a851df5d819e97c7565701bd1fcee6ffa30340e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06199637adcc2d9738f21c07a7c1f8378cb502634836a9e3df5efb2297b3f642`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36117b672e3aa057f56df29bda56fd5be76e7d555196c0e0ce4e4d08facebaba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9321313300629d8e12cb5f18c18f4e0c46b69026d9c0aa7a5efd30f9b5055c3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34878d0d54d2215f4bc452318c2eba12fffbcbdc602a17dc9ede29ef5ca30b4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `448930e4fe5958cb37e683a9d8e1beb269849ef9656ffa84ba073c2078d3d38d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2983d4149436311fb80a05bd337080fdf1091447be6dce8dbcb4038d830c7f87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `beec04efc9d7180eedfc140964d4476848098bd53c3f9ef2a7ac5a90c46c7e96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e36c7c2f89582c302dab3084a8c50ff19008cc0e77fb9af56a1e0cedd26bb27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31cdf15a514d952b66787b329a4cc49e90ffbaaef55b318e0be6bc8983015ba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50fbb557ad607ebae34ec850a9106623ad5a450a6c298de9f728a92dcde22b16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec740d615afb7489b7b8dfe3844a6f36acd071b8c237854640c4e7be215f6bab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16366433338271593e7a9c96b900e217aa159be8cff0cadf5a087ce4cc13282c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b33112822b52157880352596e4bed5a5f1c0490dc5a0e10172547c71d46312c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cadd97cefb86ea34e3628ecd9b024440d930e30eb53ca1ec3d9d2912821d7150`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c7b205165b95eed7131e76699477c9cc16b5e354d9674a9ed2b20f99d6b923b`.

Adds the stored field offset and the resolved field type width. I checked field metadata and pointer preservation, the shallow fresh copy, field end from the stored width, and the two flags independently of other bits. Native checks exact retained slice backing and capacity for nonempty fields, nil for an empty list, and aggregate indexing by type, field, name and offset.

Pinned Go 1.27.0 and compiled Lean agree on 6,144 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise different field and type tokens, true and false flag writes, nonzero spare capacity, and empty structure and result lists. The reviewer checks reject a changed result for each declaration. The claim covers ordinary resolved metadata. Layout calculation and invalid accesses are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/field-metadata/review
```

Evidence SHA-256: `Evidence SHA-256: `1a6fbc6d31c128460014151752296142f6f49a41f6cee4028d16802a5a384116``
