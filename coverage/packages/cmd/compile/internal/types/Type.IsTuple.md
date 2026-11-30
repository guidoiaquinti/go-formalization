# Independent review of `cmd/compile/internal/types.Type.IsTuple`

**Verdict: FAITHFUL**

Evidence SHA-256: `0bde0659cf6fa5da8047ca0525bde1a13b80ae264e070610ad32dad63c83ebe1`

The current Go 1.27.0 darwin/arm64 replay passed 16,576 exhaustive finite Go and Lean rows. Twenty fixed controls passed with mutation counts [3, 1, 1, 3, 1, 1, 1, 2]. The memory predicate distinguishes direct singleton identity and the designated tuple or results position, and the other predicates use their stored identity, flag or kind.

Previous fingerprint `17f9606dc264a6a6d8c75b310db86fa378dcbae5b4b79c7ae3d29b66b1ede6b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `595d7e00157f8bec6a6a60d7e558bb21d7ed12f1374a66b9e3e5ab2d54f5e5c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `375ab187c91b6095e3304933b1cc45412a29bdb0ed9d791c6e5896e27e47bb65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6d086bba615251c33600f60d6d8e966cb3030d86bf75b3a5e1813c3eaa2ebad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `391cc6b763542b13bd2d8548d5fdaea6899a6a052908fec6c89e10b8b66aa7b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7141ccb4e6684720122740c7f9aadda9ceb21dfb3c983c54ee2c389d6d9073ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efa28acc8d73343ad63e12aa3a230ce1bb3d38ad4922f87ad2a240c4ead5004a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2a924e42cd2a80662ef7d8017c6ed5214c20e0da1567563899db9b7e219177a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41e90ac67dc9c68dcb5ccbb3e055744e5e7274351941f31464f7e86be230e607`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `586164702f70f62fc79bee8815ce922e209eb0dc30e40bb66898156eaf1a5198`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53ca5eec2f181d1e2f66aeba573b6e3d4e365afcc186e8bbaafc7fe903807d5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ecc8e2a0b6830cdaa2a3bd55f34e16fc07973fbea7d728574f3ea22e2917d00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `620d481e8ae736d46af9a84cc999a15aee282b9f1d7896ea3169ce9a7012d9ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c5ddc30d4afb0d3c93d1b9973ce0db655b3e75cbc13b4691a008fc0a05887f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deb2089373b92b00f892450b513e4f121150f0734175603708758c7a8c3eb5d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55f876807325af5f0da31b29c84681b35eac9550fe9a57e0b5069a88b769e5e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45e49571a833b9e90f00cf67ac460ea34d271c8ed716601dc337322557bad326`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4612e71d8060c144403d17c42f7889a0b25e47d027f77226b2dc9686c7cdca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97cac3aa9d2ffce3e44eaba67678c8212fe3980bbf496ab18f64dc4715ec8f0e`.

Matches the tuple kind code. I checked the distinction between singleton identity, stored kind and explicit SIMD metadata in the pinned methods. A tuple uses only its second element for IsMemory, and the result list uses only its last element. IsUntyped alone accepts nil in this fixture matrix.

Pinned Go 1.27.0, the independent category oracle and compiled Lean agree on all 16,576 rows of the declared finite fixture matrix on darwin/arm64. Twenty independent literal fixtures exercise same-spelling singleton stand-ins, empty results, first versus last result memory, pointer-shaped functions, and typed versus untyped strings. The reviewer checks reject a changed result for each declaration. The claims cover metadata observations on the declared specimen categories. Compiler lowering and generated code are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/properties/review
```

Evidence SHA-256: `Evidence SHA-256: `bb691cbdddaa5c406cf20464c67f37e68a67f3517686613f19e25c82e549c0b1``
