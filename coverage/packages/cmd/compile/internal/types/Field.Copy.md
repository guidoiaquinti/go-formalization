# Independent review of `cmd/compile/internal/types.Field.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `32d2fada84ad3d0f4199bdc18bb9a1c76df8a833692e1965bbe62bb24042ae50`

The current Go 1.27.0 darwin/arm64 replay passed 66,144 Go and Lean rows using seeds 17, 2718 and 65537. Two independent fixed Go and Lean controls passed with mutation counts [2, 2, 1, 1, 2, 2, 2, 2, 1, 2, 2, 2]. The direct comparison checks copied metadata and flags, the sum of width and offset, and distinct field and type pointers across the registered receiver shapes.

Previous fingerprint `5be3e23f867756b08dada761e0814986237862e55175884b785e8c30fe1ec139`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62c3ef885ec51c978ca10e627fcbc28431f1928bda8ebc83fd9edebcf5c00feb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbeefbfc80427a10f9b1213f72b14ef8da3e00b3fd37daf6a42bdf622fe2de30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1783c5dadd32981172fc683b567dd010aa3f8e45001c74f707da412832359a8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bd79fa814b38f11da79242b6652f5cc69637638e09cea2334de9704b963645e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a1f07ea09e3b00a6f6f890c207e9cc4bbb7670e9d171b9f9d970a52d8d1d9c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7de5158bea127e6661e6be5b17281542483929de244f1510c5f8ae25c0e05962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07fbe9d7cbac2629847f62a65be511afc0da8bc4dce4e48f2eca2428d4e128c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `203419987e3b9327464fd47f2ebdb54cfad726732f394ad2f0f782434e9f9f4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ae927b976acc252433a149486d6f8dd239d62b20a57e709f0f6acb0c4acf335`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6255adab52841bc1cb4d46e0c010de64e11f26308f9296fd850e6f506102a180`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65700124ab76d00c6ec6dfc250fa06b9fd0eb76b1537335622ce0ceb79639bbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f646481758b42fac31a95055d8dcc9ff663e4c5e11d00b30c14480fcf394b02a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2b2bfab3a2b86304074a34914adeb7f706d121e68c8e6fa596e734793dc3a3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11eb55e96c4d69f3604bbc436247dc1774b4eb8d803783b1d0aa956ada894f6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0755f5e750d17fcca06c0ef1420cbba7837fe11dcb25be9e3db11684318e6dc9`.

Returns a copy with the same modeled field metadata. I checked field metadata and pointer preservation, the shallow fresh copy, field end from the stored width, and the two flags independently of other bits. Native checks exact retained slice backing and capacity for nonempty fields, nil for an empty list, and aggregate indexing by type, field, name and offset.

Pinned Go 1.27.0 and compiled Lean agree on 6,144 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise different field and type tokens, true and false flag writes, nonzero spare capacity, and empty structure and result lists. The reviewer checks reject a changed result for each declaration. The claim covers ordinary resolved metadata. Layout calculation and invalid accesses are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/field-metadata/review
```

Evidence SHA-256: `Evidence SHA-256: `55b5adae3a995b4950c5082dca58ef7b6b42d306c51687fc4ba69351466a47f1``
