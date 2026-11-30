# Independent review of `math/big.Float.SetPrec`

**Verdict: FAITHFUL**

Evidence SHA-256: `db25fcaa5dd1a0da697bfe9ff1bab50fe0df660529b79960b93c2ab99ab073c1`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `993840681a83fc92ae101162156f266327d1385377897a69345e17ccb50c421c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `081911acb2d715d936a00101b2c3bb1ab5cbdcdef0ff126579d10cc469419ec1`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `45abecd03c60590cc784d517510ac4e9e219a7f398a2d50056627118768615d8`.

I independently replayed 1,980 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `85315e55ebe1a96ff4c53df1901d92a98c446aba168c712235bbe1768fbb031c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a994fca25801656a1a353f401c43ac2e2d38bc057eb813d18b4b9e51f00b9e7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e59c90708eb44d402f62d9bd0c1400ba893c57b64b88b042e270e3039dd11757`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8f8126d19ee3aa23185a1920239235af2de0a82e7932832f78b8cf9a23926bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec90b67fa44b7303d3ea05b273bbf7316ce7e6bfe592ba3c64ae1c2bf9fbaaf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `284dc051f34e40812e93fddb34958699b72751711f5edd0d0b6f6a058435fc21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ad6380c2376835babe308de2acd704363fcf06d7ed4eb74e58bdd165938596f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `303f0d2b22249ad94351b57a859d945611fedd4a8eb6f53e339c9202c77dbe3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2053ff06fc68466cb770de10704820f21f8acbdd54618b32b1503e833a5b6b8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b56a211be9cf9dde980d456a116e5fd12e43249861d7f60f659950d73d5c9cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4a1d08b5b8b70c6bad113652af727980b2547b4bc5c311f1b6ed747cec7e4f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed2d5eb31428d704144f97649c6ab33e375dafc10b966fab0853c588d780f44d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78fab6018c7cb486a865563df4e6fa20fd39f0c4894778960000d1687738ff49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a39fb94e7f5e745f3e38dc1a8a48c8310a7b04ce5f37c14c922f43f101c8f518`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d77461070445aa2089daa77e3ad73694076cba4df485f4e802e9a429595a02ad`.

Changes precision, rounds the retained magnitude if needed, clamps the request above MaxPrec, and maps finite values to signed zero at precision zero. I checked the precision defaults and clamp, unsigned versus signed integer interpretation, and signed binary64 cases. SetFloat64 initializes default precision before raising ErrNaN, preserving the previous form, sign, mode, and accuracy. NewFloat reports its own NaN message. The error method returns the raw message.

Pinned Go 1.27.0 and compiled Lean agree on 1,980 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise the precision ceiling, signed zero, the smallest negative binary64 subnormal, minimum int64, the initial precision of a 65-bit integer, and NaN error and receiver state. The reviewer checks reject a changed result for each declaration. The claim covers valid states and bounded input magnitudes. The native host width determines whether the precision request can exceed the clamp ceiling. Backing allocation and malformed receivers are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/float-construct/review
```

Evidence SHA-256: `Evidence SHA-256: `e065887f463a209b0b762c79f37ecf95fd8552d0ce762e84ef372d9b6424716a``
