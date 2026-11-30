# Independent review of `cmd/compile/internal/types.Type.FieldType`

**Verdict: FAITHFUL**

Evidence SHA-256: `51d6c73319307e059f3a941a8835e2fd9aed0f8ad504c4bfe6501049bd9db9f0`

The current Go 1.27.0 darwin/arm64 replay passed 66,144 Go and Lean rows using seeds 17, 2718 and 65537. Two independent fixed Go and Lean controls passed with mutation counts [2, 2, 1, 1, 2, 2, 2, 2, 1, 2, 2, 2]. The direct comparison checks copied metadata and flags, the sum of width and offset, and distinct field and type pointers across the registered receiver shapes.

Previous fingerprint `36b40dce235e88830320e88254f9c252c80c49fe703c2706ab65e6c24c46d59d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5315e8f5c7ad29a9a9690fa5ff9470ffb01af741cde9a23013184cd3c6ae5b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f5a504710d071c16d79246594e5dc969e5fe4eda370f2e6c0cf772323c1f4d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98cc192687b46c5d890937d27e0c92c7fe6e368662156398537404bfcbb9556a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dccf5bbef1f8b2b5756036e91d8334ada08f1796dc2d658312e4646e97efa00e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27885a3c0004c75e371b4ee484ca92f7655803701d5da2fb6c73b4cc77ddaa7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e75e33b3b231bfe67f2e538c51999eda65e768fc8e19f1d083713c2bc900a53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6c80feb657a6f8b9e2e05b1ec06735af59d83a05202f12953f0ff9e26412ceb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a64f3e02df65a41fe12521a4ce425d8702960919dda9f8759dc327a800e39854`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc60cebb298ddeea2f57e7447344b498d05af6ccb6dc70835b5360f9000da3c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `431aa6e31fc49f82d81f53d5d43b05fe0905952a9e11c1dd55e37ac7840dde35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5363d0dc90175505e5369a1dda8713396f3a554eccd6593537e67c220e74a123`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8002c7d85c776702823e3e0d77eb73d6be08295e0fa512b386db8191bb6138ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `382be0d8acda0dc3edf49eaad8238f1eb9cb6108c2d5c9b8b07976dfd6a099bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2177b4560f892aaa0e87df1349d6a9b00485ddc337fbbc30da4bde3bd5a4ce44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edebfefe8011e0dd7805d074aa8ceb9ab85090c5cfba83955d9bebb0f8d8e566`.

Returns the exact type pointer at a valid struct, tuple or result index. I checked field metadata and pointer preservation, the shallow fresh copy, field end from the stored width, and the two flags independently of other bits. Native checks exact retained slice backing and capacity for nonempty fields, nil for an empty list, and aggregate indexing by type, field, name and offset.

Pinned Go 1.27.0 and compiled Lean agree on 6,144 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise different field and type tokens, true and false flag writes, nonzero spare capacity, and empty structure and result lists. The reviewer checks reject a changed result for each declaration. The claim covers ordinary resolved metadata. Layout calculation and invalid accesses are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/field-metadata/review
```

Evidence SHA-256: `Evidence SHA-256: `b92429f88a69d1d8704678a374bb5cd200fab654b3a24f151b664b88d4678da6``
