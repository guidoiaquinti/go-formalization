# Independent review of `index/suffixarray.unmap_64`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general proof gives the exact prefix lookup, text-ordered tail mapping, and unchanged intervening and spare cells. The disjoint layout follows from spacing of the classified LMS positions. Replacing the inverse lookup with the original compact ID failed the general proof. The comparison passed 69,841 cases per declaration using seeds 17, 2718, and 65537.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. Nonnegative signed 64-bit symbols and suffix storage. Length-matched text and logical suffix workspace with representable values and additional preserved spare cells. Unmap takes the actual LMS count and a valid compact permutation. Malformed internal states are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/LmsLengthUnmap.lean) · [Comparison](../../../../difftest/index/suffixarray/lms-length-unmap/check.go)

Evidence SHA-256: `d25a1908f7bd2facdc3945ebcde5f31859467627e580e6da6cbb5c4718475e7f`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e516db835c524f6e8fe8e8617cc756b9f8b7bae1f123b47277eca0bd57230e62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec4b02c1328fbf42cf256d7f54ad36d9a918e9639dcd354e6033533d99ca88d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf96c6db10e78b9a7be7fb40cf66d7ac01167e7bf6a41416f844b269b45236d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05006b776729d3d817ae20adc1b709c3c0f9419d610e62a28250547cb31edead`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a10ec3b204af2b5f29d3e625d180049c8020881df5b5d7e94fabe1219eb2cfad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02d3e1c77effd0c2c7034df9de7241478c850c64ba9a5f7221e1e26fb815b32e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7179a635ad00e0a485252cc7800c98978de96320f43463dd25a67e1fc1bac4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `320633284ea91cb6d080fef5516b9e5b1ee1c4bd06cb1389e847440a6226f694`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa8abaaa0e30549faf00ee09977277a9c32b648fc545019cd16e978f57e663ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `902e3f07fecf1c82bd7806b3c72467bc6beb488e7ad25e22c676576e4be0816f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c28c3efd5784813f949de8a92f328f0bb3dd7cb4e6e3759d3ef36887f2caa8d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `990f8bb4316ce150b5c4e0ac4c345cd111ad37742eb38971925652ff5e4ba784`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c2d15accd058435721882d348cbe03a07dbc930a0b69c50a1c8204753d84967`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9320c31a926c2efdd5532e3fea1df3834ea21e3bb66573dd8850f57b7afec43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f1830e636e6bb0c934403cfc2526c82c58ac88c879f2de0eef944afe4b8d959`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbb90090a754d81cbc703183707fe46514e365e6f80881f33b2bf1d3488a26c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9e8f2d9a8ae14eba22022e67ed0f4c768d917a6cc0482b4fcb5c5ef107b6c34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87285a66dfe83140e46916f6918e93187c8b53eea1d52f7ccac6f5040d4de1a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ac0375887e712814df900bd7bbaf2440ab64e01413f4ad4dc0c6ce30cf5d806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51bb7d9a7cfb1a56de680d5d1e5cc50c4c5d9e9ce4ed496a130b023f9495d5ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08ba5dcb991ec6a9fd448a7e98bd1034ccff3942689881b771dfd75252df609b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbce3ed78d023542330e6103454072cb791d3c419dbf62ff97fa2b6379c98d11`.

The pinned implementation writes text-order LMS positions to the physical tail of the logical suffix workspace, then replaces the compact permutation in the prefix. The reviewer checks an empty mapping, the exact single-LMS proof witness and two nonidentity compact permutations with unchanged middle and spare cells.

I inspected Go 1.27.0's `src/index/suffixarray/sais.go` and generated `sais2.go` and replayed `go run ./difftest/index/suffixarray/lms-length-unmap`. The pinned native and Lean comparison on darwin/arm64 passed 9,841 fixed ternary texts of lengths zero through eight and 60,000 sampled texts with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/index/suffixarray/lms-length-unmap/review` checks four fixed Go and Lean rows. Three rows reject the no-write mutant for this declaration. Evidence covers valid length-matched workspaces, including retained spare backing cells, and valid LMS counts and compact permutations for unmap. The wide native tests use nonnegative scaled bytes as symbols. Malformed workspace states are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model writes LMS starts in text order into the 64-bit tail view and maps each compact prefix entry through that table, preserving spare cells. Omitting inverse mapping disagreed with three of four independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,841 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `6b9d6e2ca9452bee7c4e632a4ff3192f77399670e6726b18c0bc29b3d2775a83`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
