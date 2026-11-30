# Independent review of `math/big.Float.SetInt`

**Verdict: FAITHFUL**

Evidence SHA-256: `7fc769a0819795b31b6610c3eb5bfe0f625c9c3a54a76869b8bcb31e046acd1c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b50d1ed0e010224adfcaf157bab5b4315585a0c2a0713108fea595f0ed9869dd`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `048389fe57ce874ed74f8f1f49deed9fcedf37cfd8d4acee60311f140005a7de`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c47616b59d391515564c70dec302e5b2c9181ade0b96c616d3bd17d6c41b27bd`.

I independently replayed 1,980 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `c5c473f50b9aec29f19681d217ec6bd26c85c5fbe765f75493c1732ed4631170`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e181d359520f656b4d4b5814a9dc7ba5c9e60789d5dab3e9316b3fb673618be2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f6cf19ffff86b8b290b4c27b35499f65dcccca46808e38e88d2b6bbff9e9cbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92477223c9d18df2570cd4b6f586bb884144b88e03e04623df68b7b8bdfa9544`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5018cc8af1799ac61e316cc384209a83ba4074a0b9d0d7103736d6280de04ac0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10e365d1ac03a75ecd026d404f853572a887d45821c176019b3bb2cac5857610`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02a363b2a4491b9f7968912bfa102f0868b1c5fa3f79f9d1ba7648211ac81be5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a56f3c7833356eb6bc14e8180d8933aa7ac8c148dfde54f67cbe0110309e80eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0c9ca15e11cd5a90d69de19145fabfb557275a28dfca2abcc5775990cd63442`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77477f9cf468576b886a3bcdbb1a07f6d3d40c8e5b9a40becd261f6a2375dc33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3fbd0cfba6a5a7860ee152b8c964a01b7ba081c9fb24f62f8aa72d08bddbaaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73f23ca44ac170a6a4cc7a2581b02864c4f2bd33a8c6766777079553c18f0bbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2631db17db2e364d02001e0346d69dfc246727c32bc0e3ad6f5ee7d5260ce0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `572e6e5c8358bb20dd17298d0c45b3f59e5227e84b58fd76213b74c2b14fcd52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11a84529937da28ec6e189a484056f60ff67a86c9bfb70e080d4dca3c5b16e04`.

Sets a signed arbitrary integer. When precision is unset, uses the larger of 64 and its bit length. I checked the precision defaults and clamp, unsigned versus signed integer interpretation, and signed binary64 cases. SetFloat64 initializes default precision before raising ErrNaN, preserving the previous form, sign, mode, and accuracy. NewFloat reports its own NaN message. The error method returns the raw message.

Pinned Go 1.27.0 and compiled Lean agree on 1,980 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise the precision ceiling, signed zero, the smallest negative binary64 subnormal, minimum int64, the initial precision of a 65-bit integer, and NaN error and receiver state. The reviewer checks reject a changed result for each declaration. The claim covers valid states and bounded input magnitudes. The native host width determines whether the precision request can exceed the clamp ceiling. Backing allocation and malformed receivers are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/float-construct/review
```

Evidence SHA-256: `Evidence SHA-256: `1642193386b63bd3e0c1e557cd12307149d90de3966bebb7189c897ce2388464``
