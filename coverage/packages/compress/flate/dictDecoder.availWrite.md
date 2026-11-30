# Independent review of `compress/flate.dictDecoder.availWrite`

**Verdict: FAITHFUL**

The count is the distance from writer to the visible length. The theorem reconstructs the visible length and fixed controls distinguish that length from spare capacity.

The scoped Lean axiom audit passed and the pinned Go 1.27.0 and Lean comparison replayed 991 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The author scope covers nonnil decoder state with ordered cursors, legal buffer geometry, and in-range mark counts. The model represents slice origin and geometry, with backing identity checked in native Go. Panic text and concurrent mutation are outside scope.

Seven literal controls check both pinned native Go and Lean, including nil versus nonnil empty views. Clipping write capacity to the visible suffix disagrees on 3 rows. Wrapping the flush at capacity or allowing a write into spare capacity each disagrees on 2. A separate same-package overlay checks bidirectional aliasing and failed-write atomicity on one stateful trace.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/dictionary-state/review
```

Evidence SHA-256: `ee8d04cb7dbcf4a962fec76ee83e701c1a10035694ef4b9fa0712420ec0c0bea`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `216fd350923a2aeff8a5672a65d1bfe82403e1d0717f21ef509a920677fc48ca`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2d8b47a00cccac97f03fbd4813f3f8f3fbb021eb229a19af3ef7c7d947937513`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3b916eb93e768b9181b9722792353043c9b9d34fbb0c46df2a67850ac605cb2f`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9e0651b2884855c33dd97da3cb8c399ffc091d9672ae3f4d9e4a429095ac952f`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `424650d1e88288904e5496de1e02de3cde2bc4c1558c15778f3a6864fb3a2937`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `10c52d0c1cc5c92455210b24590d009c57dda20e6922e56edfe6c9202b9232d3`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9cc65dfaf321a2a4e50df8e2e874500bf5e34e97c7b7bb85efbd4d8a0a3136e5`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3ab81eef8628542494e9d723543cc37af736d4bd65c75816b34952f59446d689`.

I checked the pinned source, Lean model and registered control against the previously reviewed scoped evidence. The isolated Go 1.27.0 darwin/arm64 comparison and the registered reviewer control passed. Sampled runs used seeds 17, 2718 and 65537, with case counts and distinguishing observations recorded below. Previous digest `7d4c00ba9908248a420b15f3520f3e6225eb07dbb3e14e350767aea2b18fe05b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a689de41366215a9dd0fd96bf7f7d8068c0145e15c4dc5227143bd07cac79d08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0f903e034797b27f2d5cc9205c0e4129d11dd6bba9f37372dc5fe08f2cb7f59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f23a02f5eb0304284c0dad32d633e06b11d4d7aae4705139b8cdfd152fac1ecb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58a9e9b368bd3634696f98c67c7165b27778f8fbe982c4fb9c3863df26dd8526`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d87deee665de865584fdfb0d9c791f8218a85cfe2c0e0f8858d7899e72f957e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4413003d61e3367d95464587a701ad0c8cd08be212984bd0658f05ad0073c40d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c5f4faa45d87ba85a2d11048f3ca19cd53137f5028f867a6dec576dd4fbdc95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17a66d46de42e37c93d6d6c718fe88d1049a7fb48565971890c71b978ac1ca5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3c67559de33e4fe780a5ae61e594021194d5ea4b4a9d1daccdfe2fc575d2d6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eb02d24091b2e07f91aa1d49bcb3ed0ef26719488d35d950b5c19b0807879cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed622f22528236c14e78edaf67e708e5d6650aa3c30dbcb30e481720a54c6d13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f6e6d2add68aa7490caf8287baab17d30029c5babe144b10247338977794e29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea72171329f555dd04c4d695dccd9d8cb1406c54fae1dd3a62b668c12365451a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b01dfa04d7ac0675177b661af21e3e4758b2153a76f7c006b107598a11fcf3f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f3f51a2a3efd71c9993a2d64a389e5483c06d5d5d81a9bc0e0bae4ab4e771b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d9988f86a8bab182f638c4e04c002fbd1ff0559b82b7d66a283feda43bd18e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0f27a7ca361bdcb597dea589bbbcade1a03a372624770beba37895c702f2f43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ab5060f4bc592b14543787d06323e0705e124894cd11efaae3d8318c40c8e3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be35e41c552f53aff0553ffd1b485ae73e1fdc1d470e4ac2c57bc43d40bb25a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `661eebfd949c91f2d3867f7486b1ef7ae9e516ae041a4097c68ac3927c19a1f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe04414d5710578dc8fba33a5121f722afda8bc411b9ff2878adeed646d55058`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34e1b73605bf31079fd713f17a976aba35edcd581cf7cd907aa848b0bd1c86fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a48f9be36fc520af9737951b207be4fc973da2d22bdcf97a37c7c4a1b350c69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82cc63b5e52a9f402f4cb6ab1b82bdaed43e118e89c5cb6f82c89aa7a8956eed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc45eeb6d01a88fb232863ad99ba1bd7648aaf2ffaffe9c31972d54e44b94ff1`.
