# Independent review of `math.archMax`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/ArchDim.lean) · [Comparison](../../../difftest/math/arch-dim/check.go)

Evidence SHA-256: `d15985f34954f3adc9e8f157a27f936dccf3f919aae646edd61109d2c6de11ef`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `578e32c9ff3dd3d5c8f2fd73d8b0b2d7456d5bcced370cb065b035fbef75364d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6d39082897e4a82a3856ffeb7932754e17a7e106baf3fc7976186c57aced2ea4`.

I independently replayed 784 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `72bd25249c0556d52f4efd53373a7e90d87494d9a36f71e39d7e9ffb31d63a3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d293022eeddc61a0ac9e60dfd67f8c6b82ba2c8ee16b7458f22cb05fc5a0c988`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f691b55fc0be8afa01328a2ca176a910232af5df4ac03a9421a8b3825f1c62e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `752befc4f5fa1adb2c7d570618ac1dedf40c124db9bab3a5d3c852173d2b8bfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52ad88ea89e74af51d0a9528bc1a3942770cf1b9d48c9d61c88ed9a713a08da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bbd3b02f0eb46e01c86704b548f897491271b2090594da1619b0616a96bb605`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20540f8ae8bee749210462940854c113462eae73de793968d3987c021c41d501`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93f8bc2e878b1cf076ce4dee43b42c1fd3ff59367f63fa531cdb9bb19679d368`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a0c88aacc4a5bb833c7f24c212dfa5d72e4c1353bea57cb5435cc5fa1c34e77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa0607a7ea38cd533c9a323e73e99a11be8d3130c623330caecf0b6699412379`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cf07fbd3e598af8307c3c59278e8f85086caf76391b525f2561253566e59928`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f56204ada1676926f4fa9e8569372eb1be01cec3ea912111efe9cfe984318e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8913ced02b21fe3e5811ae18ee563a599937d106dc4c4f86f3e68a66fa1ae42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `946a7f3f907e38ee44fc2ab02c4f68501ab611cf7b8abf26bc5783a5fe465196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a55cb94ee610ecf29803f80d67bfd41b18a93c0e5fec8b4e23ecf43111921133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b4662343a9e877d5dcc7fa04233c6181fa075d388f52ef0f6ce58ec03c4f254`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f13443b79fd0d703be0e9aa623f933f8e54197e68be64004bcfa710397e3a93d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe8778d5b63a6d78114bf41308ef4c91844dc4630b104c90be15d4f9e1812e57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `097a1b8ac54f0d864e020cbbbfa4d91c3fb37c3f8cdbb324b5bbf79e961dbc4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f633f390de7c96aea2ca19cd403c8549a2c7538aafdaa8764508cf0b2ce729e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54b54b155c37dfd4d76f647e324bb964c3ab5f58e9bc20ed5f4a66f65a16f546`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8417cb1398d5473974f1203ff921f3a84192c19345a2cec02e270ed67b4d1b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8c944de21646d034e685dbaf58d675cdab7fc789862aeb501dc35c7f0c937a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39b1dd5a09061f67f247bf4044ef91d4fe572b2a21e7a28675d70cd5e1496832`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2db6ff58bc40ff8949cebcf00e4d97143480a423baaecaa65336b0ecb888fc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14f710776ab831c5805fe3cf34fa4f8b9b0d794826e2497fdc6bc1db68ea46ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc6fe4c4a493cf1609993dde4260a3fec159d109eca852f581259a86fd67cfc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23d49b3a4ec24ce6308fbab6582179237b305393f0b284b8ed0192119d7aa0b7`.

Pinned Go 1.27.0 tests positive infinity by raw word before processing any NaN. On amd64 the assembly returns its exact canonical NaN and prefers positive zero for a mixed-sign zero pair. On arm64 the hardware instruction gives priority to signaling NaNs and then takes the instruction's first operand among two NaNs of the same class. Go places the second source argument in that operand. The result preserves sign and payload while quieting a selected signaling NaN. The no-assembly entry panics with `not implemented`. [Model](../../../lean/GoLean/Math/ArchDim.lean) · [Comparison](../../../difftest/math/arch-dim/check.go)

The pinned darwin/arm64 overlay matched 784 boundaries and 60,000 samples from seeds 17, 2718 and 65537 per declaration. Independent controls matched 13 native pairs and 39 Lean profile pairs, including swapped NaNs, mixed signed zeros, subnormals and dominant infinities. Canonicalizing ARM NaNs, selecting the first source NaN, and placing NaNs ahead of dominant infinity failed eight, five and two paired fixtures respectively. Native amd64 and no-assembly execution, other assembly architectures, and caller-modified floating-point control remain outside local verification. [Reviewer control](../../../difftest/math/arch-dim/review/main.go)
