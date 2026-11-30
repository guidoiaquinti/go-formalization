# Independent review of `math/big.nat.utoa`

**Verdict: FAITHFUL**

Evidence SHA-256: `886b0bc5b33a26afbf443d10b1107f0ffbb03e76405b7f1bea983605d689cc9d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `47d7403fddd498f2a6cfee36ee00aa0d6a183bd4167c792992f6fdc84aa98137`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `02463e24bde670fb82204a77f9ac03f7470a487eecbcee58c3caa7032deb5090`.

I independently replayed 3,168 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `47eb4e3b0378bba3b0416f7d7c864e3ca71b90912e11573fd466fbcf35075a26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c790390da5009b28f2510da389c6e086ff182207ed79a483cf48ac8b6a76ede9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38a184de1a6492c66e3a8a910f0e300e156431391173135eeb20a1aead35e1d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `335edab193abf751a272f1dddfa139f1431ead6d2c07b7b7fa55b7ff71a44e39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff80e4177baaf4ae999dcf2e19516e12b08d209a549474733cdd5b281480c03e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7ef9ca8c90242bc98ae884ff2c861ccbd523d95d1e1078910152c5364b299bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0c5ba6ed8f41391a73ee14d1e5a6001c8e5088bde66cfd7e562b8fb043ba4b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59461ffa3d7b2ce9cb91d67335f018f42f62c6d9aa244adc61d864eec4d88244`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f5794fe8b48da5ba0538c3887cf69aaeef0ce910c55b7710369155bada08b66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a87a7fd29fa6f9299cb3284247999f8fca9f4ea1702c1a6370305bcde546fe5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cdd0c9e8b67ba5de7065122a9c7b7108cf39bc1bde861ac5d0d754017a341e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10d0abcf29959f5a3bc48bd61cb9834f88448f8ef2fff6a62f92108a2ed68d96`.

Renders an unsigned magnitude in bases 2 through 62, with the pinned panic for an unsupported base. I checked the digit order and sign, radix validation before zero conversion, and the different nil paths of text and JSON. Append methods retain arbitrary prefix bytes, and native checks verify backing reuse when capacity is sufficient and spare-tail preservation.

Pinned Go 1.27.0 and compiled Lean agree on 3,168 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise radix 37 and 62 uppercase digits, negative text versus unsigned magnitude, invalid radix on zero and nil, JSON null versus literal nil text, and raw prefixes with and without enough capacity. The reviewer checks reject a changed result for each declaration. The claim covers canonical bounded integer values and the registered valid and invalid base range. Allocation growth policy remains outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-text/review
```

Evidence SHA-256: `Evidence SHA-256: `b8522c65e9e07fbeb3caf6ab33790c08bcb5a6e26907adb207b0cb16f52cea91``
