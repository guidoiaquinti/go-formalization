# Independent review of `math/big.Int.DivMod`

**Verdict: FAITHFUL**

Reviewed author commit `2eb40ea` against Go 1.27.0 `src/math/big/int.go`. Corrects the truncated pair using the original divisor and preserves both destination pointers. The model theorem checks dividend reconstruction.

Pinned Go, Lean and the author bitwise long-division oracle matched 210 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. Seven additional literal cases matched in the standalone control, which detected using the quotient that overwrote the divisor for remainder correction in 3 cases. All six methods panicked with the exact diagnostic on division by zero, leaving operands and destinations unchanged. The zero-success mutation failed one fixture. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-division/review` after building `godiff-math-big-int-division`.

Scope covers normalized nonnil integers, the primary destination separate from or aliasing either operand, and distinct remainder destinations for paired calls. Pinned native comparison checks mutation and pointer identity, while Lean models values and the zero-divisor failure outcome.

Evidence SHA-256: `e96e0269d3f0eb2cbc264a76022d1d5e2b050e425b0eb67b0b171fec6108e4dc`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0d9ec5e445f7b4dd45aa592270e54425ebda4b76271b190b6667f9745a91488b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `83fada8da27aab18467c635425260f5108b0ce36c72dd4ca3cba40db7d096571`.

I independently replayed 210 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `80a19e88e9a00c1596274dbc1ff1f63b4eebc9bc15caf80cb72c72699d9f5057`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b76ae74a679649353a84882167c780e57359c202fe420330c8b1af7530a70b78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7804f7cc40cc03d648a79a3f6f8d22a98eacd65a8d350d665c01ee563672e2af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cff14e10619c939c21d8e26b9277d41c8531b68efe69dbe378606eb19c67a42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a222f142bf6a31b3a291d0f6a9fd0c6b44d1fab653aeab906299e8b59dc6ab12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6431c02bf028c7eb3c1dd6df970f627db56db33e37a27c424d78f2784ec67648`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aff1c6bed435d43198e3ab46c532438d63f80345755726b77f056217ec5f7c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `856393acf69aee42addea313046713286fff7dcfa399bbb3c7dca893d15aa1cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd3341e76a93d3f2c9144a8c591acfa4f4bce91eed150ef0b00115d19080d800`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c86c84ebf72fdacfea6509e6550bdd78fcc3fa34557b55906e9d90b2c9be332d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b49377ca44344fdb2450506780be307541897553d3adb6f213cce3d4f9660d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a24f0153dbc69aed7fb2da563246b75d92fdc2a5f68874ddafe66805316767b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a09cd4c6c572835f94c2ce61b24cffe1e3530bb9f804ed575039306f9c4c94f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `730bd857494067595cb71b3f7f4d40ba9c30e2f865f5bfb6e304de68435cc072`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6282131ed95e656a1f28022f408a721e35bb5a4129f692c4cbd96adfe64513a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `842fe5e7ecd4f1402eaf77c48beecf34f61d95ca6d53163d80e62a489eaf0d21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2f1e5abf72d05f1df22dbe1823858aa05aa61f3cf02658754185f74585aff04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8feb33a98f237ab579515189672daac60eb52b7555d7d0353db7a3c0e616d0d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1a5c1c52df40f9c14a6bba996ee43d0b121f3cab61ec0c20dde9cfb311137fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93077e81e8ad3901bbd6a30b85054f93b72d068b697fdf4a98190ee312eeb65c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d1e55af56a4affb4d2b00fbfaf7ea079fd1e62f16500c3048855f69938862d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84d0c03f3980cb641150c484ae8fb282dac9cbfca5219ba321aad14e395471a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d59ad49ccafe57207a3e0b5b7a82fd5c19b651eefe04fa3a555a9ee6b719de21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb5a35492718c06034b156ca815d036f5b307cf858fcffcb0b32e111e2db8201`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bebcf4663eb828eeb2a50b41bdd7344ca3608e6ec19e8f1abed1638d994770d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fb677fb5ad87ffe3b4db8c06a18f60c442b86d72052a6585f93a6b9a1ca3703`.
