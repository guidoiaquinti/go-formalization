# Independent review of `cmd/compile/internal/types.Type.IsMemory`

**Verdict: FAITHFUL**

Evidence SHA-256: `e8bb9dee878fe3687b38bd9ad2ff9f69b24923871eeb1c81367105d4fc31444f`

The current Go 1.27.0 darwin/arm64 replay passed 16,576 exhaustive finite Go and Lean rows. Twenty fixed controls passed with mutation counts [3, 1, 1, 3, 1, 1, 1, 2]. The memory predicate distinguishes direct singleton identity and the designated tuple or results position, and the other predicates use their stored identity, flag or kind.

Previous fingerprint `b6a25eed7f4f25377ef16ec5c624da155a909f6cb759de90be3f3f3473dcd550`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7b9755f1a2094af5a38c86c605cf5515543bf243a872a10bc0acf9a57004ce9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d42152f6afe165e7b93ca79cc5b2535ab55fc557c610d7963af44875b9b3280`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9493f65e09b41c00ed913259b6e353037a2d1172f9400b818929aa8b2e7e5b74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee985b61dcf1734fc87deaa5f30e1c6ef395fd40a514b9a43b5c76b78010e8e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f4bf4d0f751f67db7ec0a961b7983d37b9bec7ca47e56e14a0a2f7762fceb63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f08e62ed2b708402ca1d7c13cd7ddd8007bae65fa9dbac6dc3fd4f8bbefa43b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59bd3ef6e6ee049f73095e3df6cc097257dce9b4e26a7ad7e356bc253d6e6f2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee9365fdb8c640d71e229d2d8ced53dac38fc3d6f0b1df3117346d1793555152`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ddff0983cb4070683c9ef800c6e7a11bca84833c68dd48ab39acfa94691bd80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76073e20b391a9ed7849875eae98f9fb1394d44161d59f763dc1b9b6c698058c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ef9c75911793d87ee99a4415e709afa80d3a3d51a2b48182e2be524c8bb0e6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc35ad512f6cfa9969e3f55c1b227ae6f6114e1bdbbab8a625ef874d7dbebf14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b814c167a4b4fcc271c22ec324cb952fcd711f28a8382183405771868a86731`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47a5f5f3e1c07b2b613ac4f2c91f2c94200666de1706533b86863b8325ccd191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `841cdfa741264e46e51ace97ef969fe9c2ca815231ee95db29a6f3f5a248fa1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `276b8fc6d7e9f2b1cedc335fe5b166ae67df9dcac7db92e8016a3e6ad7b7c653`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a58d4ef3ca00428f0605f4bb78b29d395750f5899b59e181a6c61e5a92c434c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `203402e95ca9e36d46f3eeea163eb567257c8ea2720ce5b215acea1914bb61bb`.

Reports true for the exact TypeMem singleton, a tuple whose second item is that singleton, or a result list whose last item is that singleton. I checked the distinction between singleton identity, stored kind and explicit SIMD metadata in the pinned methods. A tuple uses only its second element for IsMemory, and the result list uses only its last element. IsUntyped alone accepts nil in this fixture matrix.

Pinned Go 1.27.0, the independent category oracle and compiled Lean agree on all 16,576 rows of the declared finite fixture matrix on darwin/arm64. Twenty independent literal fixtures exercise same-spelling singleton stand-ins, empty results, first versus last result memory, pointer-shaped functions, and typed versus untyped strings. The reviewer checks reject a changed result for each declaration. The claims cover metadata observations on the declared specimen categories. Compiler lowering and generated code are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/properties/review
```

Evidence SHA-256: `Evidence SHA-256: `f8d365c1d071ae1947ac49be2104f0c3e46259e2077f562795445afcfcd7f303``
