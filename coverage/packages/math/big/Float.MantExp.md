# Independent review of `math/big.Float.MantExp`

**Verdict: FAITHFUL**

Evidence SHA-256: `0cb83c55c0aaf2abea4d37ed1f30475bad5ffac9b9b2f7c0b5da780a3c786992`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1a1fedd2b4b44c2ad356d709aa30427251ad0ecc87859b6d51a21c126ca7e782`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `57e6375f5a2a71713159b79647059c3cce6d9ec0e881c6220de19a7e731279dc`.

I independently replayed 1,512 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `d1304e2dbca86277f32722ffe823963aa0bbd8d8f32c1b4325fe49589ac75f61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5f4761097ddfad6ee7d3481a3eb6e2670739a6c2e802ae04840a27beabff844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3507d712df16a8673d8365adc4e6c5d43c9cde3ec8039464aaae1c61822d16d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a096087bc8de3d123a7051318f5fc8b2aaa0d39bc88a7d98d485e19a12f02271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cdb3ad706db4cd169b7232f0a4bf621fcf9371192ff818dc6af89f7483bcdc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7019bc20533e124d1100f6e70690bd47abce71915de55f6958bb142d9a592cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `551e4f2bd457b98740c3ff85105ebccc44ef0905ade53d5e50b8b183bb76f9e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11e33bb8a12c8223074d1800b82b87355fc5ddf43b96a1d2cf7471425dfa970f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e0bb8c23af890538f8f39efa6704b413a6bc76cb884e6bdee268b0f8f9f428c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6b23901bb60c91a4624b2b66b0ecd5f044052c95b697f0a1975598f7d6eaef5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `279b2d281e78b8d17f15c7c6ef728f9342e4096d88d8452085588e89f3398852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `337400e619a7ed4b7c279fc4c71748a7cadeb740ab99b8a3fde4719cbd8a6d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5005530c6b34289b2a5b178e5dbf883d181e11a3f1ce19c138d7040e08d33ab2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86e38014f26592a297d790f3d39f96ec896c71ab66c38450e9c9c0b69ba44611`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd3520a28200a8d63f4ebeca7c4e1474bc31dac8ba076828b1b1796561a00f2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `052bb7b7e87841c5d1c3fa8a3efea5733ddbd4da0451104872f3e7af6749d961`.

Returns the stored normalized exponent for nonzero finite values, or zero for zero and infinity. An optional destination receives a normalized mantissa with preserved sign and metadata. MantExp reports the stored exponent and optionally copies and normalizes the mantissa. SetMantExp copies metadata, adds the requested contribution in signed int64, then applies the exponent bounds. I checked finite accuracy reset, signed zero and infinity on saturation, source preservation, and aliased calls.

Pinned Go 1.27.0 and compiled Lean agree on 1,512 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal fixtures exercise exact minimum and maximum finite exponents, underflow and overflow one step farther, negative zero preservation, and both directions of signed int64 wrap. The reviewer checks reject a changed result for each declaration. The full-width wrap witnesses run when native int is 64 bits. The claim covers valid normalized finite inputs with at most 64 significant bits, and signed zeros and infinities. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/float-mant-exp/review
```

Evidence SHA-256: `Evidence SHA-256: `6bc067612358b78849c336d62e84342c851288d60c9024d3426d282e42323dc0``
