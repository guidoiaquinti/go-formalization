# Independent review of `cmd/compile/internal/types.Type.Field`

**Verdict: FAITHFUL**

Evidence SHA-256: `d7e07b07255e96e18a50be92a8523920811e566e2eafac80ae112f29ac2a1bbe`

The current Go 1.27.0 darwin/arm64 replay passed 66,144 Go and Lean rows using seeds 17, 2718 and 65537. Two independent fixed Go and Lean controls passed with mutation counts [2, 2, 1, 1, 2, 2, 2, 2, 1, 2, 2, 2]. The direct comparison checks copied metadata and flags, the sum of width and offset, and distinct field and type pointers across the registered receiver shapes.

Previous fingerprint `afad2de6ad8bf0fcd295c0a14ae2acf7438a75c28c180deb7c419e118764f660`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3d1decb6e35d10eaf8a58d3b4e0f7dbaf3644124bdff53832f05ed8034bb0d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48d111b4a6f70e29edc970aea17bed41aa4e165c6cd2a759d2fedf5b77cd6d98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcbe9997db93a7e323785229a78511a82a4a24c45509e237c3ed603dc4ca5ff7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a751063a22b646ad85ec5fdef67d87d2e15fdbe0a939e6eef3ef576fecd38e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c5cee235edca3783f477fd5b0198c96a31b81d4f16c3e6c62fce965ef52ee27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5227ee0e81d57fef294275b3e5645640968153a5ee4f7626b00988a006bd063d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d3eb4f42023d0b57f3f3212a77374cace14ccedd7e3aab9f24054484c40b0b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b13ad9b6f1537fa3d2e1c476932dc7f602302101f0dc623085a07c460f48ab03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2f2251f94ad3d1421e73ce81bf9f01c6b7c45d6f48bc52d763668941f272b35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f2ab17c5c89ea8eb5d6ba9d7c139a7cd7354f139c956b4705411e9883e663fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `207206cfc1ae2675dca67bc0900d2a5f3cac7db6505103f8e5deb3b8037307e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22f9975ff18b9c3facdbf355c42d4b3dc7485b7f86b5797e473c4b91df1f2fc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77aa1cdd3dc326591d9d6b5aadc9e5572e687fc464afea90c4e379c798c5a8e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa5b4c06873db7f6c1f7a971f15d339a9734f90a4f220b8f8216e756dff1a74f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37c91fdc3f94e420035b4ce3eb148d89b9dd27412708794cac20d6db147380e2`.

Returns the exact struct field pointer at a valid index. I checked field metadata and pointer preservation, the shallow fresh copy, field end from the stored width, and the two flags independently of other bits. Native checks exact retained slice backing and capacity for nonempty fields, nil for an empty list, and aggregate indexing by type, field, name and offset.

Pinned Go 1.27.0 and compiled Lean agree on 6,144 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise different field and type tokens, true and false flag writes, nonzero spare capacity, and empty structure and result lists. The reviewer checks reject a changed result for each declaration. The claim covers ordinary resolved metadata. Layout calculation and invalid accesses are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/field-metadata/review
```

Evidence SHA-256: `Evidence SHA-256: `95c5665596637a498800b5c050ae9faee3b78f9cb86a5a9462a862a5fe5d65c3``
