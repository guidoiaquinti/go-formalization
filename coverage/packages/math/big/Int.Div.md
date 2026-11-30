# Independent review of `math/big.Int.Div`

**Verdict: FAITHFUL**

Reviewed author commit `2eb40ea` against Go 1.27.0 `src/math/big/int.go`. When the truncated remainder is negative, decrements for a positive divisor and increments for a negative divisor. Go saves the divisor sign before an aliased overwrite.

Pinned Go, Lean and the author bitwise long-division oracle matched 210 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. Seven additional literal cases matched in the standalone control, which detected always decrementing the quotient for a negative remainder in 1 cases. All six methods panicked with the exact diagnostic on division by zero, leaving operands and destinations unchanged. The zero-success mutation failed one fixture. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-division/review` after building `godiff-math-big-int-division`.

Scope covers normalized nonnil integers, the primary destination separate from or aliasing either operand, and distinct remainder destinations for paired calls. Pinned native comparison checks mutation and pointer identity, while Lean models values and the zero-divisor failure outcome.

Evidence SHA-256: `36b0a6c53abd00bba082db878a181148969c2e68d1926d89aac006ef3156e958`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `89ae196c1cfa06488a15d10d507b46598c18341f12b5ff94f505d6004bbf00b5`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d0c56f654bdfef0e5774af8bb3da72c797c305b865b49b8e335fed53f41c4f09`.

I independently replayed 210 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `73d01686a061f7d3222b38d3a4ac11b4a09fbe96f6fc26ca2bb1e2407ac5191a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ac45e7e7ebf7d37b8e28c90d8f71110b6df267e24691994735182eb6f42120e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7f45bb1156c2f9bbaa75575f6fbefa0800a158cd90849a95c5bed5df67e7470`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a80557a184347647fd97a09e9b64b1a9cddc46da48344a16b95fb2e89f5b2e2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7db4695e695f5b19ed6ab5d1f43e49cb0e067c9fd063e2c7610a24052d783762`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdaf5e7dd25844316ae073928b961af088c218bc6a245c13572c7309f394c856`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dd1025ecab51313f8f3fcdf180799e16de0411695be0a3b8f0f1e598c5ec5af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `671110b3871e95065b49c8514f04edd249e3d52a8d8b3f74a414fa8fead73dc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d90a24a44ba782ec8a18dc627c982406638261f61fce9e06d1c5e8ecd8093fe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `207ab9ecd9a0214e8696848e60257f0488599d2c0931cb65c641e399164cdab6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8db1957fe8ea7332c7cf6e137b45622e98a5fdecbc4af23ef9c0ac01822774a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd917da2fd90149431ed22eea6dab708d06e1f6b75559cc64a946f4242b60f05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3172c142c8c83582f7c0b64d4389aae3009297d3ba6e7f0a3f8911aa85aea1e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a68fbe13d1c2f0b8df68b292f860cc19888b1fb82b3221802ca2fdc772b37a91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4cb50dd182e619b6ba05d87314a12846f23417807f1c14e3ef557adad5b7dd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d35a76cfad23ebb1f7fffad2e6a379a3cf48269d76122cec3d597d7f95e9e2bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2622401581a5c2dc84d233919dd052eae8654b9d441ba31baa80b9ee8b095e34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4adc4d13db0c5f074cc97fe6c06f24615409326d0572008522931c0ab75d7a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eeee31f00ebb1796f6bcef6f7493a0ce0acc8da4eb25c341997589d2040364d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `141890d9214c018a9b1f07882fa2b26b7928a7a3d72b32bd575222c712697b4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8cf53f14e7cf830d18a27547c57766f954f6679c0709e35d2895567494cc8ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dc1b965b2385941c822165bee3c91c653460e7e409a0e3ebdfe9844ff4c9c3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9c5fa469cfca2b66b4d889348cbdcbae6644c149c292157e8b2071466aaaa6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92f8a46fa70aa818311ce0e541dde03ea5190dc41d434af64898a28144a4e037`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a68f4959a36b2615d68799ae315346d57c1bb3a2f2618a29003f8cf4a48c0b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c58988b741cfe8a42c96da07369e13bbbd51f6125637f5e6314c7d52d30cc04`.
