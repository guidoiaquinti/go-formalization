# Independent review of `sort.StringSlice.Sort`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/TypedSorts.lean) · [Comparison](../../../difftest/sort/typed-sorts/check.go)

Evidence SHA-256: `81bb650b2d013f03983ad915f16f5d1de470d750b9af3185817cc6449bfb3b5c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `755a0d9186833aa61fbd0a6cc0be9b9ce03871e9b01ec404a50783274974523c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `311a863b75486fb96da2a463017f39b820ba919b8e695f3d074a8f4f7ba382c8`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c67f2e5d36b3d633febacd8a93971e6bc6dd8675da2a517634d2d66f9550531b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2ff97ff1e583de6e39bd6f23bc22381f4f5d04cf9756e3446e9eda4429061937`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b29c17cc9c9f6e59b3e9d35bbbd3539ed175ce78b8cfb09a3b70aa5eb755b3c3`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f638628d1dd6bb39e5f855ea4612f13bb920dd992997f75b6aebfc6066aeb3b0`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7198357894fa31afb57872802f14489c9b9b8c16f4474b3229ec99f17cd061ad`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4a0060d3998c9491324c9226064511392971334dbf03bcf8d1df4253e4112f22`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `046fdc3803e352d3a134070370dbf4af2e7844905789bb463081ae71ef958ac4`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `684ac28b27993a2ec66934e997ccca0f76087aa74b73e9a957e9dc55ba636d5e`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `8cee5f1f8917fa02f5ca4c973ba887bdf643ac22b8f923e5537ca3e403272133`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `f70ee9d99080248cd182e3e5c4853d9d6b746a000f497d47f92af18713b528a7`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `33bcc865e23e8776e7c33562be9f294adeb6416b4a740143ff7a323a2bcb2e08`.

The method calls the interface sort with bytewise StringSlice.Less. Pinned Go matched the model and the independent raw-byte reference, including malformed encodings. The shared control rejects rune-normalized keys.

Pinned Go 1.27.0 and Lean agreed on 102 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed nine fixed cases across these declarations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `022b030ea2b95c24a5be29f8411ebdcd00b420cb1d669afe305234c192f346b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f13a31cfe3944a857c785fb981e151a01a3de48bd49c9a7d95cbc9356753b5a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a2a6ebe53765f1784582bd13ffb9562e363ad3431c1ca90498c1b5ba0c045b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79f8febecd7824769f44b37a1e1bc29deb9a9d66f12ff886cb99cdf512d57a8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a80ef2910d8f3deb65af7decf0090f507c0ef0d709f9a52c4b0268228dacde9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `841b3b4cb3bd32fb8e13137c239cf081e4900249d837ca8b678f031120b56617`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7e0753e451df053b946ddf1ea588342ce288ce5d55ed1195fb5545eee16c5ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fde3f9504e5d7484f214a2bf149bdb392e497db82b0f9050256e6c5518a5613`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cf830279425a0ec4a649a120246b68ea7ecd0db489ef021335bd4a83701be91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `063a31125902d76fd01609690299259b2ae668ca54e432fd830b0c1d0acb55ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a8e65791425016d3f3f51045f9a2fdb4853f1626281199d63efd9a76fb2246d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c89460bd14be85201930997b19ca9d3cb4ef883299f9794ad663141ae3c311e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `497fe861d4ea9805ff26b920c84edcbe74c538b5b2627ea8316bf617a6abce08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7807a1894d1617516ab045cdce5890e592266ba50c8444c8d4e34a1433a519d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `626c72c9e933adb735919d7cf4093bce0d1115444985d1459a97c353b41e0260`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe53544543a746ccc69781bca598c18df68422f1f5f057949401644725f0cb57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80cc587869093217abc9628d7f5fd364cc1e19d94fbc67f175c55cce68416bd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73c07c38f1eb8be942347059137cb90f8be9352b87eb02b2c06a652eaaa3d25b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `512f84ebf133122e7e30e57e8c3c5cd5670bb5fd793429e26a451eea853d0ba7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d91c41f955d0688c060aae9eab05daffc22217effa28e951356c2a72f1b9a79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39d5ff1cda8583a02c1bbce4f9fe9457126af33e0f61bfd5f4f0d46212f340ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7011753df8cf368b5cb4b09074c8e3455b938aa7098648907b046a96968bc7aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f5c11a0192e23db7480013d13e480a58a8ea1c76748f39a829a1d9bb501698d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eb9b8f42fe26d3f3e909d661b738afcbb2c34997a0d592ca47f2f9691e710f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8f86b6051aaf2b19fd30689e89b4802452e09205b81e4a68fc91faff35c99df`.

I checked evidence commit `a6a654e` against Go 1.27.0. Raw Go string comparison orders bytes lexicographically, using length when one value is a prefix. Ranking strings by the number of lesser inputs preserves order and ties. The independent fixture detects a UTF-8 rune-key mutation using invalid high bytes, the encoded replacement rune, NUL bytes and proper prefixes.

I ran `go run ./difftest/sort/typed-sorts` and replayed 102 boundaries and 20,000 cases each at seeds 17, 2718, and 65537 against pinned native Go and compiled Lean on darwin/arm64. Nine additional literal cases passed both implementations with `go run ./difftest/sort/typed-sorts/review` across the six declarations. Exact float output observations preserve payload bits and reflect the pinned permutation. They make no stability guarantee for other inputs or versions. [Independent control](../../../difftest/sort/typed-sorts/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
