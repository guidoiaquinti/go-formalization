# Independent review of `math/big.Float.setBits64`

**Verdict: FAITHFUL**

Evidence SHA-256: `5d79f039c872e0120f8eac94649fe8bc93a600742e266912ddd3416926cfe2dd`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e4641ef4c465c66e98b3b02fe5566fb57d77bc6af11f97711e2d06ddfe1a71c0`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7b37c2f9f82f25dae835951593fd631e342852c4f255d79d16922fe787d249ac`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f619efd2d564e16af5ae0665b0623c35bddc0f7c332f5aea013a0a4e9931aed3`.

I independently replayed 1,980 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `f84f43751889d1ec3e3f7a09b8a8f63c8ccb362e6b3756da796a28a698b3119a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e3b466513632b21f43ff2d0b43afb8ab0b0292db4015617fe34d3537f342a93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4f5e634c1381dc8e0509b06a2c7ca80592ea43d9ccd6f2c034c3f915c05c00b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b4c219f556cd942543860be0dea6065febe7ce6e3023d0207a494c580708ebf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de35337d45dc8b566c34643ebec6a3fef1df9a88570a926e787970fe9314163e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d45944135fd4ab7d4e6995256223edaad5e830d4706d4332ea9c680e66b3e7fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b4be2307a508d1d4b8aaa6f32d8e282419f20c22beb71fa1b54b02d7572426b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdaeab95c744325e65b1bb632a86e783daf07934209bf6b2e3d236dadbd77c2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3e5aa93c4232795bf60d38ae9e2f3ea8630a5cc0b88d1d5cf465175ddcdba85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `089c7609921d6ba30bf06fc606736e6207610188c7072deb6553416505f9680a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dd0e11adc804095f1c526d0c60210c118e14ac7ac9f034b4c6ec674da7f515d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49408a4ec8dd34638b3f78541c867f1b39ba5b2afa91dc15b6dbac5d12ad2b0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aa3ca527d6be5952bac939b83e00d527b0540422c041e7d0da79b3035aa5e25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bda51a6d377aa173a677feea04b752e52cae183e6c57020a24eddb9f187e6e29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a93389ecfcc6612347f5668431ca9787d62cd94989e3bf5ef022e522521e11a5`.

Sets a 64-bit magnitude with a supplied sign, adopting precision 64 if unset and using receiver rounding when needed. I checked the precision defaults and clamp, unsigned versus signed integer interpretation, and signed binary64 cases. SetFloat64 initializes default precision before raising ErrNaN, preserving the previous form, sign, mode, and accuracy. NewFloat reports its own NaN message. The error method returns the raw message.

Pinned Go 1.27.0 and compiled Lean agree on 1,980 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise the precision ceiling, signed zero, the smallest negative binary64 subnormal, minimum int64, the initial precision of a 65-bit integer, and NaN error and receiver state. The reviewer checks reject a changed result for each declaration. The claim covers valid states and bounded input magnitudes. The native host width determines whether the precision request can exceed the clamp ceiling. Backing allocation and malformed receivers are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/float-construct/review
```

Evidence SHA-256: `Evidence SHA-256: `08e4ed7660a0c369f96735f1853f11e652833567dbb5731239675f96b9e9f7d5``
