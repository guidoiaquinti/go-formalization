# Independent review of `cmd/compile/internal/bitvec.BitVec.Or`

**Verdict: FAITHFUL**

Reviewed author commit `e3e7767` against pinned Go 1.27.0. The literal control distinguishes union and intersection on unequal words. The native observer also checks exact aliasing of either source with the destination. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the independent oracle agree on 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Five independent literal fixtures reject eleven incorrect observations across the six declarations. The registered scope covers valid packed vectors and nonnegative search indices.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/bitvec/logical/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/bitvec/logical/review`.
Evidence SHA-256: `f1c7e99944785cb86140c6bccbb7ddf2b09789bf5328990f8a727a136dd33343`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5fb63e734bb8139e199f6f010c0c8a8abcb6ba381e1c5a43f9f4e4274f5a54ed`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bf3e38b78ab60435053873c3e0a91d7a2f643860d01a53a1909dc9049e350780`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `301eb0f6665768d0ac3c63d1ee33e20b88c6f80d4d906cc7be83a82ce5945d7a`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d83a4ac609319cded4b60e8e9afedc83a1fb09ccf839edfd10fbd712e65a0cdb`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `59f089c56512cbb1f78fcc1981e8d723dd060a8c06a26a160ed32088be5770fc`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6b0658fab752d72b0002b55584fa1e2ce0eebd0167fa743a9ab1f3c12183850e`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a8f0f788c495cf83b9cb8b45d20203632b7c52da0fb4da615f3126319c2e1902`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `62f5bc8d9063859c41f6a8cacb2362bc8ce4a8cadf1f3254b301a5f8872b2071`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `2a5d6464cc18580e1ebedcb0e43e3d0bda4e4cf35542e14d750d7eb632abf6c6`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `e58194964e4b6a86da956d3db584a6da7dfe6f1c1065337fd1e7f14dfeb279d7`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c74892c4a8b7746e091e1caf133b193e9b91930132bc5b992132919d2ab226be`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `83b3a13eaf6222ea2af7c935529fb082149fa93c6eab566d358554b4c7745728`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `71a0072935f2ae7b29154063c70d76fcc11c0f3e95039fb1670a2766d5bc0ebb`.

The loop writes each pairwise OR. On canonical equal-size inputs the Lean zip covers the same range. The differential checks the separate destination and both exact-alias configurations.

Go 1.27.0 darwin/arm64 and compiled Lean agreed with the independent oracle on 4,096 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537. The shared control passed 5 fixed inputs and rejected 11 incorrect observations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc9a5256378391e0aabe8b2f4568a3d72fe5d5bf48cb34ed32e964f72b682d6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ad25bbe34a51955cdee2cc208aae0db10a78e5759a3f3ac789d547454f1f1d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f736b7bdbaa3c338cc944c33e4282dcde453d6f7bfdf514d95c32f225f9f65a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff9e8ce122e34f933cd6950dbc6d2397e6d01e5ed3d38716415673c4fb550ac9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e59690ff4bfa7a162f54225eedfcdfeb49e1df18af2906754fa743539c7d167d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c347570544832baff719ab292e65af650db53c10b1241744c5a33489edbc30a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99e6a99576bd4363f47aa49fb2197cfe5bcd03d96716c3b74d6aa8308a4aafbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a553b773b023544c90e31b14d9159d3381a15939817731c15ea072fa6324d9fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92cc55217eece5bfcea130ee9f98c726fc52dd452f70a6689b2c3f01e7b6007e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8131f15096b1b6fe313613742ecbfa6f779f8a59de8e49e43fd1d0655b712fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ab0cb9b2e32836a9e08c3696b8ef5b7cfca3d9f263e25f51b6ebf002a29bc7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6b76e5514f8d03cfb5a9b5ad089d47ca431f5da4eee381f0220365ca5222265`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7be9468fe78607584f772f49b81ac51c1ada46a532c55662e31a5086bebca05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2954f03d902766bea51e7e2df1542ee497bf2464d9ae3d5b6b85988ca744b12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7897db935f835ddc5f4843a9222711ffe34e8ebb4c92f316bdfaa6502b58a7c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a3dce76398696601e687061459e20cb4b883f747a3d40f3ea4eb141d004e71e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f14c715326143bb887a4c51aea7ebad85b71b20e2caa39cf3ccb39a1d4c9133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd265aa965e1f2a07d3ac5bc605345062ca21fc7fcd0a4acf2ffbbb5e636c7d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `910fe7128fa5e9d6584398dd8e7b5511612224611996e179243e1ffd1a0647e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca322962603d3a4be6f921ae0e19dc51ec114f06e4b45f12558c44000f27c0ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d7f1645c8823abf12102eb8bbf2bbe75f7d8f64e62e9f1ef4e9df405e2c21c2`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
