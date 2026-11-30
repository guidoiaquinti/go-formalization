# Independent review of `math/big.Float.SetMantExp`

**Verdict: FAITHFUL**

Evidence SHA-256: `7eb612edeea043e3ead0d159fc5e36106a0df2ed04d55cc7c33621746c345054`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a89226ab6d6071923818f1d308f76efac98fd37529df40f8286198e027c113f2`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `69a636eb3be56019502293dc5ded7447d2570d8c0e45dcbd34f3613e207d52fb`.

I independently replayed 1,512 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `584bd67276a13ad079dea6b9254d74d14ad612e7192e82d03c2f17ab8f876856`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6ea9e1fd1654a0b4f288df9b59a03645c83a376bc8298ff1bfb8d4f7823b425`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `616f80332cdcfa7a341e0faaba7b419402331a0f8136714816aae1027628f0ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6c013f4e68bbc7664c97a477ac7ee8a34c700471eb50e3060436dc22d3db0d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b3f1f74ff09489d6085f80492e484108dece4f3748a9d9b301283c5f9d57fdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17bce2a2128adf3e0d7c4a28e6502e9a70ec8883def61540cefe41ec99333f97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c906ecda38b320b5e93aaaad501c8c68e3a3f53cf8526f42f4a42a629cac7e01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57d92c9f7c021e8392dbacb9b8e80bb91a143bdbed7c08a6126941c31999f5ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57553c7487c736c3f9fd9a2ffdfff9ba5b4c572ca9dd261c2b929a64fbbf8cc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82d5dc22dd50264d5be6f44350308e0716c49f58e70aecfd21a05bf41080144f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35c003a5ef396a63b40ffbe7f281ef77dc156e4dfb4c9eea7e28535486a208ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a2bb82190cdc8ee08422de02b314a0c90543c3f65c3173e81279680dcab3c7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9a10980ad41d86aba811a001a279b6b85b76e2c97fa7563cc69af00e014889f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e798be1b8b9b8dae6beb7cbf37349cd888bad8be91940041d80230d7b2967be7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2069bee98dc921b2a589f73559c965d1db295ed9804e4247705641a77a03d20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08f0b7daa9d091948a1d96157f212bcf35b4db5063e5a8c411786f92d4b0a05c`.

Copies the mantissa state and applies the signed exponent adjustment. Records signed underflow or overflow accuracy and preserves precision and rounding mode. MantExp reports the stored exponent and optionally copies and normalizes the mantissa. SetMantExp copies metadata, adds the requested contribution in signed int64, then applies the exponent bounds. I checked finite accuracy reset, signed zero and infinity on saturation, source preservation, and aliased calls.

Pinned Go 1.27.0 and compiled Lean agree on 1,512 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal fixtures exercise exact minimum and maximum finite exponents, underflow and overflow one step farther, negative zero preservation, and both directions of signed int64 wrap. The reviewer checks reject a changed result for each declaration. The full-width wrap witnesses run when native int is 64 bits. The claim covers valid normalized finite inputs with at most 64 significant bits, and signed zeros and infinities. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/float-mant-exp/review
```

Evidence SHA-256: `Evidence SHA-256: `158db80b4ab0630a1405918f8ea3ab0ebef52356f21a2870939cd5e2e2270ba4``
