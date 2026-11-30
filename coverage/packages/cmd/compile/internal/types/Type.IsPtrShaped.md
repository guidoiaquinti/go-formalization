# Independent review of `cmd/compile/internal/types.Type.IsPtrShaped`

**Verdict: FAITHFUL**

Evidence SHA-256: `fddd5ae1010900da16395102b9e96be670b8ed9837a2e7916682f92010e7ba05`

The current Go 1.27.0 darwin/arm64 replay passed 16,576 exhaustive finite Go and Lean rows. Twenty fixed controls passed with mutation counts [3, 1, 1, 3, 1, 1, 1, 2]. The memory predicate distinguishes direct singleton identity and the designated tuple or results position, and the other predicates use their stored identity, flag or kind.

Previous fingerprint `31b09805a0088d8d72d3c10632e27b4f5e9328f79950123d1aac4aeb0026033f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50304b37ef29c11e06fea0a1f8b83b1396b41cf7d4db5b82e0ad98c00672183d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a80aefb98cecdb81d009fe0d1eb9c57ff856d8fe32e576f77dcc53a4c35db01d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c90d8a001c34a7d27fc6990d6b55344cdc63293f8c697b7633682e8d52d7282`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0945dc7ffbe440833d568231cc3b1f8cbea0db4807e7a1e1bf826935041feb99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47362b7b37a695bd209292948dcfb62714fb4945fa73bc8a1a770a8e70bf80af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d361538d00b4460427c5bbb4d9dfcf024f9e93a836a88ef68c3694bae93086d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d944f5cc8eafd82fa5ec38c63e0a95c686e7cdc8a6d211d0da8937bdc687edda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed7e23e55bd90ca2a735fa598d3dd6608816453361653288cb19c745e2a1ca01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13ba70d3224f007242eefa46ca7c3d84410ce2a4c920d4b847f8b2ac3676aadc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dc30cfec84dbead25dc654d62bae9877226a98dbcf241349dcb3bcd0073029f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc323e32adfbce9bbf01ec9c4efef9159423acd0c4a43f08fe3c2a7b225ffd36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25c09b3f77d14d712913fa6d130752f38e61048c3cd10b786e2296a61a7ffc1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `035faec20e38c98837c47b8a4b01ed6a5c1b71ff6c530eb6ca5217f257d63773`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8909dc87a13f1d4ade6ce7a98b1b80e434e34188557e9d2f96785e4a27ca0059`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2b5fc062bdd29640cfb66836f0ac87393cc3a7c2207e91597bdd915747d3e70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ff28257777e048e6f06a69170f9f1922b89e5a287e80cb313ca35865450d3c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e176200b2c68c8750f444541bcd04757f963e0ab19adbd19e2ce8facbf606021`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb8b2922f7fa4ec3341044e5035c2834917e2041fbf08cd45cc78b8ade91fa14`.

Matches the pointer, unsafe pointer, map, channel and function kind codes. I checked the distinction between singleton identity, stored kind and explicit SIMD metadata in the pinned methods. A tuple uses only its second element for IsMemory, and the result list uses only its last element. IsUntyped alone accepts nil in this fixture matrix.

Pinned Go 1.27.0, the independent category oracle and compiled Lean agree on all 16,576 rows of the declared finite fixture matrix on darwin/arm64. Twenty independent literal fixtures exercise same-spelling singleton stand-ins, empty results, first versus last result memory, pointer-shaped functions, and typed versus untyped strings. The reviewer checks reject a changed result for each declaration. The claims cover metadata observations on the declared specimen categories. Compiler lowering and generated code are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/properties/review
```

Evidence SHA-256: `Evidence SHA-256: `50dd342de2ba106505c68648b724ee1e4e25e1c509091072d5606bca0845972b``
