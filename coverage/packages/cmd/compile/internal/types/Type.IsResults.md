# Independent review of `cmd/compile/internal/types.Type.IsResults`

**Verdict: FAITHFUL**

Evidence SHA-256: `0efd38b3e754aed7f7ae8d43b45c286feae988a4987cfb0ac160643fd0778bdb`

The current Go 1.27.0 darwin/arm64 replay passed 16,576 exhaustive finite Go and Lean rows. Twenty fixed controls passed with mutation counts [3, 1, 1, 3, 1, 1, 1, 2]. The memory predicate distinguishes direct singleton identity and the designated tuple or results position, and the other predicates use their stored identity, flag or kind.

Previous fingerprint `52c7244d00ce9a6448a028e5ef885ac6ba0d345752e2da94dc9ad8be20888746`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95c7e7e40a144ed03659a5135a4a0a77a883e5b6d7189216bce3b57f7eaade9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b0e2e2eeed84f7761f4d22415289e9d281de8934e499ee1922715c9a26ef734`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c04e8785371e032bbbd8fd24b48f6c1d06cc805205ed237dfa31ed0ef5ece75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f7ac5a46e8ff67662988e5041ddb03f246ff3b07e7cb758785fbcef03279e3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2c600627f0e65ac566c23714b959616ab5c8b61d2c47784467ba53607adf738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae8e800990c337c29edb89077553ce28451dc640caea72aacaaf440b371459f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b62aa76e1183d46fab3bb09010dde79c8749b578759f9358d21380f53bae02eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16500656fed29766f50945dc087b8dca01279f689b018e3ef41a6ba5acd25450`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `861201f5e20df30151ba5d7a81ea32bee73bbb1fd211ee16627c7396e0d8ea78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3765f192356298d9a47fcc24f7b1849ddfe532632b0ff007c5f06d256764b376`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06eabc662461964b28d2b010fc52191bd40624d48845497f4b543d9756f7a698`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5860c8a3bcfda98baf4fd512dd08f8585c92b517f6c3310f6916a3d7a6fa050`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `123e730a8f5aba9eeb3d76497a853afddf7f1b90908d01208756ab037a8a1086`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3de4e29ee3fafc30d460996a39a2f5f7acddb3a295996d7f066f9b66a26519ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `447d565204fa1c7c7b48dc06bf452edbccb21e2192f5ca4569089a85e12f7062`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79eaedd42f0fc7ffd2c7c5b7a828a79800d56d262b7f02defe4dcafd15c6f444`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c9f5dc7f7e703ecf68ae702a1d58c9a4e4c97eabd50cab49a35e46a100564ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd9ecb874c24f28c4b8aae7ab3a3645b703f70a7867b25038ba684079866cf70`.

Matches the results kind code, including an empty result list. I checked the distinction between singleton identity, stored kind and explicit SIMD metadata in the pinned methods. A tuple uses only its second element for IsMemory, and the result list uses only its last element. IsUntyped alone accepts nil in this fixture matrix.

Pinned Go 1.27.0, the independent category oracle and compiled Lean agree on all 16,576 rows of the declared finite fixture matrix on darwin/arm64. Twenty independent literal fixtures exercise same-spelling singleton stand-ins, empty results, first versus last result memory, pointer-shaped functions, and typed versus untyped strings. The reviewer checks reject a changed result for each declaration. The claims cover metadata observations on the declared specimen categories. Compiler lowering and generated code are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/properties/review
```

Evidence SHA-256: `Evidence SHA-256: `6330506d2941c1e8c0e46a61ebdbe862d105d122cb0452b1529b8ecce1b54f49``
