# Independent review of `cmd/compile/internal/types.Field.IsDDD`

**Verdict: FAITHFUL**

Evidence SHA-256: `23a2c63ae0a4f69442a8dc0c58b26770ca834cc06c94e31cbbfe3dd293f79b24`

The current Go 1.27.0 darwin/arm64 replay passed 66,144 Go and Lean rows using seeds 17, 2718 and 65537. Two independent fixed Go and Lean controls passed with mutation counts [2, 2, 1, 1, 2, 2, 2, 2, 1, 2, 2, 2]. The direct comparison checks copied metadata and flags, the sum of width and offset, and distinct field and type pointers across the registered receiver shapes.

Previous fingerprint `0ac821414f92ec87b64d3ccdfe9d6eb5c466cdffdebca3621033a5d9c25d17e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `541bef2f59c1351d2aacc8f1199fc34798197d469f3941a69b21a0eedce2993e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3eb8d93df8d5e139e83e65889f9a83150fd2efaaca7423b913208b9ab45bffaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6856f6e8137eefdefeb3ff486431ddcdc639050705fe09c1cefcf682f7d39d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa4ab5c1ef9d8dcb3a39b4ab62d2a2f0fea7f3c4b5391914bea9397de85c4a40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b81a3dc5342cada0409018d4537ccf2304930990c3c7a0953db98829fc5777b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e2dc4e718cfe538164252e3c9e110dab8fcc44fd631657d907f82ce9c20a978`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fd281958d7f5813c0b0b71196c3f20e9067462ce1b05cb87862574d8bf557fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca63f058a3e31964cc64e66d9b82a631ee5bd97fb0ee82291b5ead2583c5131f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd8f814bc40accbd7303e118a32d590337900a9d586d7f8edf83bceabc04ef18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2062b06356a3002c420ea398418136f337ae086f8e6cfa54adc71929bd576e8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61f1c08517b24679c7ce7eaceff98bc23e4be000f57a027447d5141069b41baf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb28fdd554aed22550b157293474955cc8b857bb630ac03f4cf54326f6614398`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `214fd6a068d3f8e041d16433306bddf32ed793932e4f0f99eb61a5b8431e3421`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d7defabf8652826b532ebb336868f535ee5aa30dcce9a043beebeb8947699f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5463009913b1265c29a26a3d5ebdaccad08f53b16645b9fc1c53392b5ecc9e83`.

Reads the variadic metadata flag. I checked field metadata and pointer preservation, the shallow fresh copy, field end from the stored width, and the two flags independently of other bits. Native checks exact retained slice backing and capacity for nonempty fields, nil for an empty list, and aggregate indexing by type, field, name and offset.

Pinned Go 1.27.0 and compiled Lean agree on 6,144 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise different field and type tokens, true and false flag writes, nonzero spare capacity, and empty structure and result lists. The reviewer checks reject a changed result for each declaration. The claim covers ordinary resolved metadata. Layout calculation and invalid accesses are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/field-metadata/review
```

Evidence SHA-256: `Evidence SHA-256: `10be4efb8c53fbc41439435bdedfe4da58a932ee5897107c7191f53e2ab88536``
