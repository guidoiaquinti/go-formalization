# Independent review of `math/big.Int.Bits`

**Verdict: FAITHFUL**

Evidence SHA-256: `a1f11144440279cfa7fc101e1a59ad3df66286dfdbc832de4377a66fe6c8e3ba`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a88df6da92fbf659ff659750fff4cbd68a27e023a4418e3cf4db8c63c1553c25`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bf8e9ab2bfd8e1bf7878e577e517bd7e9d9f26ffd32fff7e62c32aa1415d9c8e`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4b47301b4a95b45b0b6ef6e3ca42cb69370934a4565310b4b99ff60730968912`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e0e269dfd8270f223aa42dfba612d157e9296d820c20d33d6760bd6d2bc8934e`.

I independently replayed 768 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `83e14e739f7f4ab5e93d3e28bc4889684d42456dd514cf1588d4523e5a738d20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59aa503bd6549169646134d175adf0352488c1a98a54d2425e5ffc85f930fdb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b8ffad4e7811264e68530bf09d97b7308f6fc53fb68233c73686acc371aec3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea6136495f3c415419e5d97a2aa5e3055aff37454006000bef72d484b2a9402e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5a953bcebffb38ba4669b1149293ac773acc4d868e04cae29670b96c83acd5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82c1ac62133916d48f682427442618c78f91282175e349a4119e27343f0eb598`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75f5ed041aad3d42932b7aaa23f257802d407e8109cfc7fbff705fd766672435`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b5fd7a7d79fa60d089dc6c173b9ffe6646f712aeda4ca0bf28f2af59eb9d65e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed4f7a40bd72bfb77877979390cdc57bfb7c306ed4f8323ba7b4c2bbce44e090`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f4ec6c88c73b12aeb65d0f2e351c83f5eb5468b952f0d503b43f7e12b57002d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e474cedd76f80fa17274a1c22cb8fe59c102f2cd7059b6c739b0381c684a1d3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6f6191bd7df6f5e2978f005b2a190653cc068aad8bbbe9d0896c46fff2f42cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d99fd227d0691589fb9546bc3b7fcd6883f5cbbd7f848b5a490610994b3dc7ab`.

Returns the stored little-endian absolute word representation. Native checks confirm shared backing and nilness. I checked word normalization and retention of original backing for Bits and SetBits, unsigned receiver assignment for SetBytes, and big-endian absolute value encoding. FillBytes clears and writes from the low end of the magnitude before reporting a short buffer, retaining the low-order bytes that fit.

Pinned Go 1.27.0 and compiled Lean agree on 768 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise little-endian word order across a native word boundary, high zero words, a leading zero byte, retained low byte on a short buffer, fixed-width zero extension, and a nil zero destination. The reviewer checks reject a changed result for each declaration. The review covers ordinary bounded magnitude conversions, identity, and short-buffer behavior. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-magnitude/review
```

Evidence SHA-256: `Evidence SHA-256: `9fd841f4bfd3365eb34394c8c6d5c4f80557a27742e8d4fd98ed55471104960c``
