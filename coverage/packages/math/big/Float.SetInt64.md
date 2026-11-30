# Independent review of `math/big.Float.SetInt64`

**Verdict: FAITHFUL**

Evidence SHA-256: `dc5a44e9b541b6951cb4790e2f7ec48d2aa79126cb98defcee57b5d396edb869`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `177db502c933b42ce201ed4d0bf2fb3f1838fb14a3856002bef87610eca7f3de`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bbda52f47c7fc719de9f34fa17cd42469b8a42a95fbf1edbeceddbedd68ecbaf`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `df4576c9c1bf93aad590e131b07b2bbae75d372bc019a47a3c9e55938c68e669`.

I independently replayed 1,980 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `e943cf976bdf0fcea77bfd4b2ad3840ef237c3430f1114a5bc31c09f4a8276a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b76ac8696b8ec279d5554db92cbb941d9df048667f5e8d83ce834de6596b5f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97789927954a6f62783b9148e19dcf2771f3dff04974d6fa41da2039a5e24d2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55b1079f166df5dea1746f7fbb0ede6206783a9ebf96810c7fb708f846109d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19db6ca5a0e0028cbda1058271503c78ce3dc3540c68f142eb4cc9863b1b4d41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4cc5e0128f1f233454c82582f1e6d032f62c477f98a145d65bf0e617422bf81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15075278e06a1f5640822900f9979ebdd6ded1c741954d96b40abab3f750be38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db6fbf44453b7b2f8954e77f45ae949d960cb91fe3878c01598c0f8289ef9c14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a18aee6adf5d8dc2b7ca1243cf0a36c9c506c993ad2dcb8d283825592e6f7b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0c2b584493786c1afc34a551736faf6b1d259fc3ed50f6e51090d9822f07ae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f77fe29209e8ab710ddb30d93a9093bc5adbd2d457c41f257119e8976b92574`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c98d01137c0ef4edbd6bb744a5d5690a11ca2a7942199caf2baae7060067f868`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c14ddc2b0dbbf3d0b511701c69eda2e2f48bcd2a372efe3bfc32bf950d9ee3f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `012867fdce3863d8cb626cec19d1e20dd72010256f538d1bb20013ef3a95222c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `652bddb37b533b52e8a4b16968ef60a5d1dd5b3cb5b11ec6d9e8077afb186a49`.

Sets a signed word with sign-aware rounding and default precision 64, including the smallest signed word. I checked the precision defaults and clamp, unsigned versus signed integer interpretation, and signed binary64 cases. SetFloat64 initializes default precision before raising ErrNaN, preserving the previous form, sign, mode, and accuracy. NewFloat reports its own NaN message. The error method returns the raw message.

Pinned Go 1.27.0 and compiled Lean agree on 1,980 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise the precision ceiling, signed zero, the smallest negative binary64 subnormal, minimum int64, the initial precision of a 65-bit integer, and NaN error and receiver state. The reviewer checks reject a changed result for each declaration. The claim covers valid states and bounded input magnitudes. The native host width determines whether the precision request can exceed the clamp ceiling. Backing allocation and malformed receivers are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/float-construct/review
```

Evidence SHA-256: `Evidence SHA-256: `b6f04fd1d6c6e4abb0cdf179dad3ad5165c4a23b951285154bc79149f4fad55d``
