# Independent review of `cmd/compile/internal/types.Field.SetIsDDD`

**Verdict: FAITHFUL**

Evidence SHA-256: `009acc4e0894e16251117359d41b4d25af9b5d8b332eba2dc25c8d4f051e066f`

The current Go 1.27.0 darwin/arm64 replay passed 66,144 Go and Lean rows using seeds 17, 2718 and 65537. Two independent fixed Go and Lean controls passed with mutation counts [2, 2, 1, 1, 2, 2, 2, 2, 1, 2, 2, 2]. The direct comparison checks copied metadata and flags, the sum of width and offset, and distinct field and type pointers across the registered receiver shapes.

Previous fingerprint `fcd96c2c06cba30667391de30625715fbfb1c0d4f9d9bc97ca395b96dbd70c9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02fc7d7ad697116de3a7dc2e7d88314e6aca66feb56e795c64e289d1a79a0914`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9413a69bd30a9fa3381210a3dfcc1d3fa3f7722bc96984614179feac1cad58a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbdce9bfe2c4cef579b183acc96bcfb597cad84d11322b80cc825c13c3f7e778`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31cd56326a17962007833a6e3a9802b59d78bd32b1d27278aeaa28914032f613`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87d21f38108a83d2c29030c73b1d71bd33a49307aa8c33187e1356ccb50eaa52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49c9ac932f03bd09f0814c6ec4d681af90495579b2357957df073bb0c2415d58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49b856741445fdeb2381d5452914c6e908fa7edea3eaa3959be0d6f3bea0ea4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdbbad08e4469988c0d01e6928a1490a2f3036eef89239523a45adf383efb6f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b527e7d3be8ee340fea25c6c96df4044f59ad4b81cfb8fc9ec0827a995c867a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `426a31b97dd502386cd56fc03a0297229b7f02eb07d6799140c78fdf6938faef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e04208df687939d078521e74c77a403b1be5776838a7a6d1f34321a3cd934429`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e1298c20f032488ea0b31995f78e7b508d4b22a87b402056f0b631c7fd30fc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a513efaf19905b2afced5c0e9173eb95b11743b17f78c7d7df0b0587b0acbd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ca5ebf54b643843637e71afeadb86eda5539f8b5ce49a29aaaf92dc42cff121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72e48e790f5f858707d50433d592cdd0555802d2f2962e3dd3c33e201f8c9fe1`.

Sets or clears only the variadic flag. I checked field metadata and pointer preservation, the shallow fresh copy, field end from the stored width, and the two flags independently of other bits. Native checks exact retained slice backing and capacity for nonempty fields, nil for an empty list, and aggregate indexing by type, field, name and offset.

Pinned Go 1.27.0 and compiled Lean agree on 6,144 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise different field and type tokens, true and false flag writes, nonzero spare capacity, and empty structure and result lists. The reviewer checks reject a changed result for each declaration. The claim covers ordinary resolved metadata. Layout calculation and invalid accesses are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/field-metadata/review
```

Evidence SHA-256: `Evidence SHA-256: `f638d14c6b14ba4263480507f7bc3c5c299535adc7f43793750ba41b9c8b378a``
