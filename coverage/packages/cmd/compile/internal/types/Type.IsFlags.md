# Independent review of `cmd/compile/internal/types.Type.IsFlags`

**Verdict: FAITHFUL**

Evidence SHA-256: `11565e53747669670aa2b6652e001636e60a5b3d0d01fab63477eafc03df4027`

The current Go 1.27.0 darwin/arm64 replay passed 16,576 exhaustive finite Go and Lean rows. Twenty fixed controls passed with mutation counts [3, 1, 1, 3, 1, 1, 1, 2]. The memory predicate distinguishes direct singleton identity and the designated tuple or results position, and the other predicates use their stored identity, flag or kind.

Previous fingerprint `6a0db500045b84956d2b9f92b8131983d1113e1ab3439c47480dd7375dbe3cbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d40c04c365f559621b2767d032d451e5e523a255d148d122862de54ef21e9e02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19e5cf8e700125590d434e5e4a85ff098c924f666b96f3fe037dd18ee8580edb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af83652868aba2f72a5bdd17a367113c3d2ce5d3a8dc5b809b8540b577b98662`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29a1bb1960def7d6467a965b9b9f6156094d07ce3c72ce9911e9e72c5f750fc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `024783cbfc9f07b84332b92e423a39d7fe6c17217c7c37159d255c8d9342168a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2097ee8fd9bb91c4a84a46040b7683b88930d43918d5647f4240653755cca89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c2b21e1b3a9dd8a9fb28ce80fbf68e99af31172e8c60633a6d970f4aa31008d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2baf5d91150cdd7d0ccfdcd6545d7920e5a0327affb3d63be23ce9fc22e8894c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `559748e5dd0ecf521089d7bf0a366cdd9d10ae41234c636b757ef72910fee003`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59107dc04b8299ea18749a71f4349fe564ac9222025c8f31a59fd2836e4ec95c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `916b759152cb1be28ec8e2c042eb804d2bf1367beaae3730a309a49fb96a9b03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9481503794db8d3870ecdfe3655cd48fae561410661d76880cbdaaf7f4f4f8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `975c39cb872408bd5b1322d7d9ad981286b727fd47f7b870c07b419d06ac64d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37ddd4dd0c7d7208a7994c728319359154fb6e150560b899dd160702656fdbfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e984bfe0e45487c00c39ab0b154b011e6d02d7cdcf492e878f15c80dc1b1b9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eb730277b17527ae969722173a43dbfffb2c58df266eca177853c8bedc992f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e12220b03472b583e0e177de247250beafe5e73a76f948c1f52dd254ad316c4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feb747eb966e498b090a00e51589c6869473626b86da1b21f7bb8be4e7fe6753`.

Reports true only for the exact compiler flags singleton. I checked the distinction between singleton identity, stored kind and explicit SIMD metadata in the pinned methods. A tuple uses only its second element for IsMemory, and the result list uses only its last element. IsUntyped alone accepts nil in this fixture matrix.

Pinned Go 1.27.0, the independent category oracle and compiled Lean agree on all 16,576 rows of the declared finite fixture matrix on darwin/arm64. Twenty independent literal fixtures exercise same-spelling singleton stand-ins, empty results, first versus last result memory, pointer-shaped functions, and typed versus untyped strings. The reviewer checks reject a changed result for each declaration. The claims cover metadata observations on the declared specimen categories. Compiler lowering and generated code are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/properties/review
```

Evidence SHA-256: `Evidence SHA-256: `b38b30be258ea75fc151d74555abdd76baccfcd6a253a3a2d84b59b7f94da395``
