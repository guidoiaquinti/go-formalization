# Independent review of `math/big.Int.MarshalJSON`

**Verdict: FAITHFUL**

Evidence SHA-256: `10d3273df572184c59185c956ff26a0210d80fc7ea0ed98eb1bf8a8c65d88afe`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d70c7b8ba66ff971b964daea1ddf9c628ff9f9777303d0644652c2a451352c56`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2cd2ac27e73bffdeb385ffa9fcc57a7328d037d7506d359f6f88d31ee6ed789d`.

I independently replayed 3,168 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `3899a4f8e51dc95f2e3d9558b0df5ca3c1233405f6dc22e61e378d20d7f9adeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cecf0a13c9a725acce542a2c1638defa50b21e802d8840722159067d89bf324b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cba6f690dab77dce380e7b0d56baafb1f89997a9d340df6025373ec29909264`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bdde3fba59ad2e300bc7ab6345f9df118d139e39e6a6a35532be022022628e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79f911893c69d557daf65ec3c0507070d5d0e7fb7221d90757407b516a3ef12e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `818b524bc44d6a4d3605b9fb64d6910044d478f51c5da57ab6741fda55e4a8a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a469560946a4b78519cd968adab1b0a5f65bff4576d8ee5fedf2c1cae2fdf41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05a22fdc5b33b10467fe219f8cc179af7866e635be498297085d0d8e611efc2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `298c00a6859a60030bf1e7c65511ef2be46e5270471bc56da38d5e028ae135a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31434266c6c41faa06490c0ad38eb740763fef29cc82757aee4e5ecfa0d5b454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5312c5781274a7156b93142fb814a445e75f0e23927b2c5c7dda1a205a3f38aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc62c0f5ddc172686ba2b735702e42cdd617c7dd33f10102aacac779549a4d64`.

Returns an unquoted decimal integer, or null for a nil receiver, with a nil error. I checked the digit order and sign, radix validation before zero conversion, and the different nil paths of text and JSON. Append methods retain arbitrary prefix bytes, and native checks verify backing reuse when capacity is sufficient and spare-tail preservation.

Pinned Go 1.27.0 and compiled Lean agree on 3,168 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise radix 37 and 62 uppercase digits, negative text versus unsigned magnitude, invalid radix on zero and nil, JSON null versus literal nil text, and raw prefixes with and without enough capacity. The reviewer checks reject a changed result for each declaration. The claim covers canonical bounded integer values and the registered valid and invalid base range. Allocation growth policy remains outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-text/review
```

Evidence SHA-256: `Evidence SHA-256: `9bf26028f4c3447d62cb5c279feacc05feeafa996c72e2f8c4ba9715990de2c8``
