# Independent review of `cmd/compile/internal/types.Type.NumFields`

**Verdict: FAITHFUL**

Evidence SHA-256: `00af432823626e49f741fcae930a57757429953d6029ee2df79fa5a606e6ad4f`

The current Go 1.27.0 darwin/arm64 replay passed 66,144 Go and Lean rows using seeds 17, 2718 and 65537. Two independent fixed Go and Lean controls passed with mutation counts [2, 2, 1, 1, 2, 2, 2, 2, 1, 2, 2, 2]. The direct comparison checks copied metadata and flags, the sum of width and offset, and distinct field and type pointers across the registered receiver shapes.

Previous fingerprint `ea207170ab18403c057a47f3e83abfeb513d5f371ad2c7e82f9f6de07f2f4559`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8cfbc79bbd5ae8ff6460699d1d1555b64b68aa3451d6fca9b02d3a990f25b8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8726d5eb17499420e89862dfdeaac7e9a76d1edb8e30b8999d942e466adeab87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `613da76b749c7ee98c37610d196e49d51082aec6ad98dbcaccb8d2b222a810ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `152bf881cc141193e321183fe45b8ea510d2869803baa0686ecbcaa5fb272518`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b8232aeda0b63d81c286bc7377882684207b9f084ffde755b58f9dd012a5a66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41d3958a961a073da0432201d58961ae3cc7dc7af8d4a5ab29e79409a6ec3844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f18e638baf5837faafbc183eef59dd79c29533c97e1a09304c4fe665dfe1a2c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac7e9d324a1ff0bcc9c8cd359487780c5e388866834adc5eb8a91387af51d1fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f94c397f511e542f421f3850b9f3c48f9092b43bf30e2967aaf2ac2fae1ec53d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `875f856fb253ca1a2b66dd33c6b22c24be07f4e085fba70d5ff88f159a1076cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef63caa61d679191a690f0d2b8405eafa82e817997ef274ad0d826d6132de6e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d97a0a05c1b6908eaf9f30bc5784e7d59e6f8b290ce1562a5956978f9a44f267`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e40dbe730b6f9d4a3745ea34232a9f4c805b8ce48fbd081b4cad562ab7562dab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `562c0a023e7db86d2883fced0730df52f4fdfaa89f5fb6cb3a506a4913895a58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95865e84790d38c2d873062c23037ad223b2b1dc70df983eaa09b22cc2e0c538`.

Returns the count of struct fields or result types. I checked field metadata and pointer preservation, the shallow fresh copy, field end from the stored width, and the two flags independently of other bits. Native checks exact retained slice backing and capacity for nonempty fields, nil for an empty list, and aggregate indexing by type, field, name and offset.

Pinned Go 1.27.0 and compiled Lean agree on 6,144 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise different field and type tokens, true and false flag writes, nonzero spare capacity, and empty structure and result lists. The reviewer checks reject a changed result for each declaration. The claim covers ordinary resolved metadata. Layout calculation and invalid accesses are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/field-metadata/review
```

Evidence SHA-256: `Evidence SHA-256: `62bb3eedc4b3ddbf14b899600a91f47356f5cd592e19fb6de1143b1c6fc2d82a``
