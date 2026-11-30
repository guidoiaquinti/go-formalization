# Independent review of `cmd/compile/internal/bitvec.BitVec.And`

**Verdict: FAITHFUL**

Reviewed author commit `e3e7767` against pinned Go 1.27.0. The literal fixture distinguishes intersection from union across two words. The native observer also checks exact aliasing of either source with the destination. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the independent oracle agree on 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Five independent literal fixtures reject eleven incorrect observations across the six declarations. The registered scope covers valid packed vectors and nonnegative search indices.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/bitvec/logical/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/bitvec/logical/review`.
Evidence SHA-256: `f64612b83d88d0542ae9b9c2513a5aee7ea748d85e8b6253c256c7827db11429`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8363d84379627d955352bdd8db694dc8d08172eae5b1a53855e3f560fbc07fbb`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e823b5f4e74d2f2f5fa6b251246533517797cb1d4731c4353ef596aa87ba228d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `23951dc7214617672c321071e5a3fa4d70affa1e829dfddf1da9244ad310218b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6b11d8e80cacd330c5810109415c9f9492d6df57ab488e443efaac48cbd637f9`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a41fdb77244fb7623baaa6716dde58ca216d4146b632fbc72201ca0c542b47c7`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d9c9f5fd8ae81757069b640ca824917232505d3b6fe5c13fad27fa99633fdb55`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a5a06a159d19b40ed7c2c8d7d17b403ee9ef3ca053c88034a41141e759d23bce`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `22d15bb002106ca656453130fac6feb723cc244ebe865f0d197477bdee6b63f9`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `5f00c1d5a0cec7860d19988475477487e8937e73d81f8521f06ab78d15619f10`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `feef5e6f1731fa97dc3e8ffe94a1e588cab9fb363094941e4e2242911502e8da`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `d15f1e90f2d50e1ed3ff0f24a9243c7c94c0a14f73edc177b5f25576908c35c2`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `876274c2a9546d1386285ff4f0dc7feba315a55c10fbc76ab3eefddabc3e4cec`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `2ef7231de0d17500cb6ceed2cf24078fe22aed62163711a6dbdf0678d9f7cbaf`.

The loop computes pairwise intersections. The Lean zip and per-bit oracle check this for separate and exactly aliased destinations.

Go 1.27.0 darwin/arm64 and compiled Lean agreed with the independent oracle on 4,096 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537. The shared control passed 5 fixed inputs and rejected 11 incorrect observations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d61e704a9091af64ae05e527c9ab9178f9c7a7b41748dbb560e6232d2042cba9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08643302abde63e7335817f364a87a640dbf13819ce22e6b2b61ef61cb22c046`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f65144099829218f044689cdccb1bef51f2d3120d4b9cae44437acccca0c39cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cf2fdc64855dcedd90407b08bb1f6c6f06ffe483b3625f8d38257e2cae1917a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bb432a431c776460466b357dd1135a70130b860dded408e5493434ae41982dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1eaebc7b31032468ca73e8b718506a3d9d7f067af3cddcd29a08a95ff4536598`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca0e77cfa26431b0a04adad4618f176190e04741b7ab06a077a7d4149fb487b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01668a5b2aad7fb854f7fcc0e5069eeb8217be5cdf9176ed02c232242a7c33f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8138de1c64796393ed92ff1cc35af7ea2cb2b75dd40de57ee1079daf0c655243`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d986eeda64b4682265d67c880d8d888d2351db9dd99594275643093937b5555a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a34f3ea6bbf1b26d2e6304e3d9a46582544eb846d014f6a5f537a66642d6e9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8434bc6c76aeeb0ffe1b386a3e6550c8b6878259bfaf85a732037f3895c75abe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab6880ce63c265cb5e60c31fb50a91bd7dd8a88a0ee9629d73f884990f13194`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ea87618ab2905cb2321990a728e442acbd0a92946205a46371f03f448642e87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef23d05c72947ef9c197f685fd9bc0b193bb65e974a93f0c2a7be40c1c1aea87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05ff1c28b79c62fdf2d728878713a10f9f2e3fb3c4d741476380c15b9660a1f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fbcec975184592bea6920cb950e8042b6bcc9267640f67a6946cc06609b030b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3425854dadb117a0ad86e6f1a9aed8cb1186cafb9f53ee0d9d59df237d98a4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5d957b39c3c76f83f5bb9eb1adcbe656e4323cdf85cf1ba403242bee5b51bb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `636e2613fe7014e90ac263049ec702654894c57946393907d440dd337a8bd7e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a34d2f22f4b7dc45e3fbd51bfca912078f10aa07993480ff8551cd48c2c6feb3`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
