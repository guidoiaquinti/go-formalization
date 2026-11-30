# Independent review of `cmd/compile/internal/types.Type.IsVoid`

**Verdict: FAITHFUL**

Evidence SHA-256: `c56053b4dbe0a8ffe6f53c2ab23944226911c33d344ecef2ea1a00be8b399588`

The current Go 1.27.0 darwin/arm64 replay passed 16,576 exhaustive finite Go and Lean rows. Twenty fixed controls passed with mutation counts [3, 1, 1, 3, 1, 1, 1, 2]. The memory predicate distinguishes direct singleton identity and the designated tuple or results position, and the other predicates use their stored identity, flag or kind.

Previous fingerprint `7707841eedc69ba1a6a9862cab918f67ad554eef64e23100bccecb42dc52ded6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e0551ca4b0c71c187e248c6a29ae5394d412cdc20e6b7002e1052f616a361dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `582347714f9186d21c0cb00ac7158622ea52bc3d03ac7a8519871f190e3784e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40acb2d72fbb8969ef55b1f6ec91146c4ff7ce9bbbd9e76735267cd866c313bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ede6af6c2e8444d08f93685f659dcde44e901cf253ba194c2e2c45715e05e5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d37ac5d07f448811b16ac625358770be442a1adda3bfc339842ad2eb56942e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2f53e1f8ef0a8196625c42be5fbad1e8899fd71a05c360f23ac6005daf02ae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ec96a3a626b3ca32aa26528fae27699571a0ea37c4d37263ab9d91b38abf148`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36c9c39c0c339a270b4319852edd0a90919ca64312f60f8e369291e3d55e77ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb5c1fe831ec54efbf421d49c87ac1a5919e08ed574ab35d1df07bb9c89f11e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dd4dbee8ec2326c39176b689fa3c2ffa3fec83ed222d7f1446daf6226c21ce4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20c6f75b0528d550a322463f89f0cc2286040dcb26d88a3796ce5f13c28adcc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a19737082f5de56144af6f9a53d8260dcd11313b8ecbc9c63befe45a85d7c066`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3179f720a83a01366f338fbd42fb5c5e5bcb8ffa75adb8a4c6bfe256abc4454c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b54f5859125513570509cb0b0c0c9abd718bd9ed548a6d03452c05123383a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05adfce30506a0a562bf1efb04e8ab83373ad9b220e9ea2c960b4bb05b043567`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0de4a8a51b166ac63f18be7f82eaeac36032d0ac872a504265a28cdb30aa03a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5605b273ff1f3f778ae6593f597d36bff054fa13191f4543095b14552ca69c1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b276670782cdbfae9e52aad43af84236a770ae4790bfaead70ab46c3e2836fb2`.

Reports true only for the exact compiler void singleton. I checked the distinction between singleton identity, stored kind and explicit SIMD metadata in the pinned methods. A tuple uses only its second element for IsMemory, and the result list uses only its last element. IsUntyped alone accepts nil in this fixture matrix.

Pinned Go 1.27.0, the independent category oracle and compiled Lean agree on all 16,576 rows of the declared finite fixture matrix on darwin/arm64. Twenty independent literal fixtures exercise same-spelling singleton stand-ins, empty results, first versus last result memory, pointer-shaped functions, and typed versus untyped strings. The reviewer checks reject a changed result for each declaration. The claims cover metadata observations on the declared specimen categories. Compiler lowering and generated code are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/properties/review
```

Evidence SHA-256: `Evidence SHA-256: `3255bc3b2173d6f5946983d511b1a7c37b58ea3b56fad6ea3cdbb29fca6f0ad9``
