# Independent review of `cmd/compile/internal/types.Type.FieldOff`

**Verdict: FAITHFUL**

Evidence SHA-256: `143f6b86ff67dd0b8c3521e2b7dbb9ba99582d2c693b445d08b52bb15501e181`

The current Go 1.27.0 darwin/arm64 replay passed 66,144 Go and Lean rows using seeds 17, 2718 and 65537. Two independent fixed Go and Lean controls passed with mutation counts [2, 2, 1, 1, 2, 2, 2, 2, 1, 2, 2, 2]. The direct comparison checks copied metadata and flags, the sum of width and offset, and distinct field and type pointers across the registered receiver shapes.

Previous fingerprint `054ca62561e1e2632fc7787a69fed9cbc883dcc32c61aa6a46ffc2af9a376843`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b73bd1c876f91e26b44bc14ccf4a1da75bfc65e07ad722dd348b0b9297b589c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fe43182e9b87bff2ea728ccf86f6fc33529efe4d818b3e57f72943ec81ba841`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b90f8752b07cef746e14847e4425071246121b7776d81e805903b2f4e2cbd0d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38fc25e53571dd9fc24bbc21fe10dcae2ea7c396c6b8f892310ff1f3594c5f3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f8be8204f5b72857089cc14c13d9a83519b3572c513338986eeb0f69b31c3d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f98ad411da639b79fd0cb8db23e663016a10b6ad85b2f3941a51782c361e145e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b1c687cf260b250154fb9fbca04387ae93d53d134b427dc34331ff9f68d34d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1527df286c7a5e82c197efc8e83866ec7fc99388a9590343fad001a5269f72e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc4b87b465ee37501d0a94638a30e41c97bff88765a7fc01483b06d4e52d931e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8217d15b4cb3a9922ef02812a3f1b432da1301148cf83d3cd88665695a33e021`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db72d9e77b5e36c6bc5ae9981e53bf4b36881d09e08f858039b1f61f65b653dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8124296714efd8fa9358869a49320b3a7eaae45645cdd6465011d87a702bf51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4cf46f228c0773bf5421ec7331596535f13e0a12ed46a547db84502d353f9d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb975f2815c96a2bd221ace8e375138bd796fe23c1d293a18f5545ec0eee30ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1f66df1fe28622adac7cc87887be3c1a0f98080c988a9ee97e5a2794c252d55`.

Returns the stored offset of the selected struct field. I checked field metadata and pointer preservation, the shallow fresh copy, field end from the stored width, and the two flags independently of other bits. Native checks exact retained slice backing and capacity for nonempty fields, nil for an empty list, and aggregate indexing by type, field, name and offset.

Pinned Go 1.27.0 and compiled Lean agree on 6,144 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise different field and type tokens, true and false flag writes, nonzero spare capacity, and empty structure and result lists. The reviewer checks reject a changed result for each declaration. The claim covers ordinary resolved metadata. Layout calculation and invalid accesses are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/field-metadata/review
```

Evidence SHA-256: `Evidence SHA-256: `e7f78f21ac9e0a5839cd6890776bbc1144d6b2c1c5bf7cc05164f059a0431e4b``
