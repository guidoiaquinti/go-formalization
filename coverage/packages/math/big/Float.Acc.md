# Independent review of `math/big.Float.Acc`

**Verdict: FAITHFUL**

Reviewed author commit `1c2e687` against pinned Go 1.27.0. Configured accuracy at signed -128 and +127 is read without conversion or fallback. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,236 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject thirteen incorrect observations across the batch. Native review ran on darwin/arm64. The model uses initialized floating-point metadata and normalized finite mantissas.

Run the [reviewer control](../../../../difftest/math/big/float-observers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-observers/review`.
Evidence SHA-256: `d291777b76639bafb46aebeccee7591a8a212d919366b6b1eef88120b1d636d9`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `52708820b41e37b7cc0c92c3fcaeac1781f1d88b1386e4649f20b3dfb487543d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1da663a5bbd046fc1244a8470430d18428b51d8177319cbd1bac8ea884396aca`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d49024f5a83472354852041e3227621a2267c6180337d7ca30335f3dd1f7f3a9`.

I independently replayed 2,236 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `df8a585fde5cdfebe3e7dbcb9661dd8cc0fe4575e30234a80845e68573412983`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aaec1dee98d0bb75e7b29897ec52a611d55cfb4c3dfdcaaa7d5820e09495d28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5147e6304d9ee4928757be3cdd9e50a18cadc64f89c3d8b482087a5bdb610df6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aed6e389b123b9c7628fa88b2308ffb542458d4a1f4ab26a942810da112c559`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a2edc061587ceef3b72f07d84399d4030f7f107e430af098443ae809e601b91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd03e66a2f09f354871621d57c80a9cd6fa95fad15113d504ff00839b5d2b944`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c45d43bf296bc99c325e99fbc1ac443b090a604d017a41917b06aac7f2c7a1d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6203fdb0254a3fa29712482dd87f295867a1a41045b38b054b1065ef59ac012c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fa417fe7ce63432039d0642e67b607b17977ab71e4bf059ef00dce528961480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6587a49094ada76aeb272505e7664c11bb18fe0a92eeeda6264991f4ea55c181`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8abdfde8249465454ba89114147a26471802c835c5d0c6258754b0f0da1870e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc4b24924ae206cfa97e716185691b763807c1cc9ea03c9a5cc91dd297018f79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe3f29bb3cea1f26016da2411fb6c335c89f7948075a20cc20aedc3aa96e63c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15158095dd1dde92abf6602dcd5e86cce2620ddf77adec3884cec3f3d7a0be15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c48ccdd8378c7bd1985005a1a6dfcfa34d1588ff7d37ae1ee0b483aea7d2be4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c8b99cd371a7410f355e19f5d266be48fed82af5131f2dc5308b1d38709c415`.
