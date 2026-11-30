# Independent review of `compress/flate.dictDecoder.writeByte`

**Verdict: FAITHFUL**

The write checks the visible length, including on a slice with spare capacity. The theorem establishes failure at the end and the independent native overlay checks that a failed write preserves both cursors, the full flag, slice geometry, alias and all bytes. A successful control confirms the specific byte and writer update.

The scoped Lean axiom audit passed and the pinned Go 1.27.0 and Lean comparison replayed 991 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The author scope covers nonnil decoder state with ordered cursors, legal buffer geometry, and in-range mark counts. The model represents slice origin and geometry, with backing identity checked in native Go. Panic text and concurrent mutation are outside scope.

Seven literal controls check both pinned native Go and Lean, including nil versus nonnil empty views. Clipping write capacity to the visible suffix disagrees on 3 rows. Wrapping the flush at capacity or allowing a write into spare capacity each disagrees on 2. A separate same-package overlay checks bidirectional aliasing and failed-write atomicity on one stateful trace.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/dictionary-state/review
```

Evidence SHA-256: `f66311fd04b48af1b506fb52c0ff199b89559a67fbfb6884bc41cb4a3701d334`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6de6cc340cc502c7920cefda26cb60a77d5cf1c6c72e4e3ab3f9621c7df96e00`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bdf90247829a1677896613323638a8f978d9e177774d6989c18cd1b1ae8978d9`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `086ea1eb807184a031e5125bfc807bef33a7a91d9421b6524db967c38c832faf`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6c31a5b6f4ead54dc4fa05f7db4502d1b87ba761477c8797a003b9a1a2773048`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7c4520b97a0e12480e43ca8ebb53d290c3e4a7810167604c3a6e683622ef5551`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f3b96f75e15740c1a591b22f78eda4860461c8b3f0583e8f53e879c9b28e040f`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `41a6b9f5c36c3a4711dbdcf7f8a8c014ab32e0f76c82dc8beb2f9ba82c7bf3a7`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `46b221cb40161bef3fdce85c309aff3096d7d3ffa5bb995a4e495bd68abdd4ad`.

I checked the pinned source, Lean model and registered control against the previously reviewed scoped evidence. The isolated Go 1.27.0 darwin/arm64 comparison and the registered reviewer control passed. Sampled runs used seeds 17, 2718 and 65537, with case counts and distinguishing observations recorded below. Previous digest `878e970326dd1450ec0e3e1c32638cdee0e152af3e78820476d7521dfb608403`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93b9a13c72909339e7864da9768b85602bf88870b5218752cd054c4030e2240d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5e9531de2c14f20b71a5def58739efd67427c153a3f53e514c9bf9d3f26c76a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96435ca6ce23549c3c95c2e1760198456148b965a9fce313278a466c552922f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `403d4cacea9452290a3347fdc6dcc9e7243f4868b084a7474ea520d2ce5b0351`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bde010a107b1da941a1a25f425ce968b28c04bf21055c18f2b20ef7d2c4ee6a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f79ae900ecad9163e1777d87b748be8c57ff7283bbefc0b9a9b3e7d52a71bf9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7827459ec9ed69037b8e04fb8026b7b013042090b96f9ba8874552b7f5d87b8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f52c5e377c48cf39729080de456ded11e96e1cd63412fe7fabcf3b108baa5305`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abd13d12c21eedd2415bb708d56c7540f6927055b50003896f650716afb28c84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f044f851706aac985d80a262e8923e51cdcdeb432b24ce8161c73ea45e5e78d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a14703ddca3d6f876aba9ca9c7e3104f4abfb49b9aec84f2358879109092e4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d0c161716726911a62683a6e710fce291aa10e02e57d3099ecfa6e84c18f5f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e1ac89d6961653dd86a90337bebe0849fc6afa9e75013c1eb03a46acf6b3638`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa822cdad4dceb4db5de1833a1af75227b706bbb4e52710b12475d9151f7eb0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1f544c3b13b126f0ca7c4cb2efcb3455c83d9c38ce0138c27b6d5daf56644f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `574c6affb3f5d1cb02786e7717301c983a74cc748ecbf7fac7d699cf14d40847`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0938ba3dbefbd8dfe56e8c0a4697bad078e9744efd3df6385e51bef2e5892b0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c83fbfdf10d13e48ac82f7607431f4e0ebc15c501a2ec2a7f88fc6749fb5bb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a63a5981bad6473991b13aa16bc4dc33d0043256285e656d54f24a43ca2d8ce9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `319ef97d216f4657524ae95f337a94eb0cf9ef31c5edd334969556142605e10c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6725e1223f9ddc91f521d528d187d006000bde9e67f25cfc7a826c09d9dfdc1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98b3d8254a84bfa2a27f3c3f1779450e2bd0412ccb4497f3287b0649a7d700a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd58526508331e7002977cbc3b4e231372af0aef62458db932504a8b9d81ad34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0daccd8e6d2f06c0ffdacc4bd3758474d29a7f101d53e953de48ec2cdc7844f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `445d0e8d9fe74aefb65fe04aaec713dd2cda8702c326bf2ccca7e7d108e0c44d`.
