# Independent review of `encoding/binary.AppendUvarint`

**Verdict: FAITHFUL**

## Current revalidation

The unsigned continuation loop appends base-128 digits one at a time. The control checks the old spare byte written before a subsequent append reallocates. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `6ff2cf531c71b224c2bd01c2cefefcaccaca5080f2d78bbbae5ca14145584fd5`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `00aab839b4ef0222bd3608c2f7f795372d646b09d7a5541b388961238412dd66`.


## Earlier revalidation

The independent review checked the exact general payload and prefix or backing equations against Go. The pinned comparison passed 1,070 boundary and 60,000 seeded cases, and the reviewer control passed. Go 1.27.0 darwin/arm64. Sampled seeds were 17, 2718, and 65537.

Previous evidence digest `c37ea39bd483620b45b09f5a61930127d5cee248ceeb28b14969f3bb14aa10b0`.


## Pinned replay

The full `encoding/binary` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Encoding/Binary/VarintAppend.lean) · [Comparison](../../../../difftest/encoding/binary/varint-append/check.go)

Previous evidence digest `c61737d3c0211a8a363bda0d1662076704d1e7446ba5b916e10c5ddd90464506`.

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3684ca5778d3134efd730524e15e265cbac6ee6494aa2c2bb7cfb9b1b2ac7594`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `66169f78a6e4dd5134f677282a12c92a657b1e218c432c813632c0c9768fb981`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `215b541d3c33c43d7e688b90d9a1b00b95545c0eea47f254820afe719adf631c`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `63f0114c0d687f0cae6abd0827b27c068d807b2ac0b82a5f2b8211fb77dc18a9`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `781cab88c7978758729647c63de4ef424db2819520ae9366dc670e2a32b0ba8f`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0b1400d90be01e40a72ea843dfe8fca2e2aedfa7148e14c1fc296caedfbce9db`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `cbd01ffebb67553b1d85c8b496802fa22652a8a114b8ec411027bfdd86f0204c`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4b5472057d4949613f5966e3337e88fe68f743e31befb17dcc1ced38fdb49a2f`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `855a58b4b27da530992125bfcf3186567bcfc765c344468ec20ad513e257a2c5`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `82d63003dda3cc0b7ef6480d6d003f6d6ea10ba5a09fe8f2f54f6e9b171c90ba`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `de7f107bcf38d05b789fc6de8d47e2baee8fdfe2f0a862aaef926e558fbe5ea3`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `8f2098e0c3df7ffffadb70c8e57a58eaf9e29aee8248e8bfce090c227ec11c4c`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `baa489ed33e38af39e9031b572af8343c51d5e912aa75357bb6551029631a97f`.

The byte-at-a-time append preserves input bytes and writes the available prefix into the original backing before reallocating. The Lean theorems cover the payload, reuse and original backing. All seven reviewer fixtures passed. Reserving the full payload before writing failed four fixtures for each append function, and omitting the signed fold failed two.

The independent bit-position oracle, pinned Go 1.27.0 and Lean agreed on 1,070 boundary cases and 60,000 sampled cases across seeds 17, 2718 and 65537 on darwin/arm64.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db65e665295f781fb938741d816d70c74d8644d8fbf7888e0578e730119dbe26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ac4e612ccde87076f2310a548ad14fa90e4ede295d43efb61b13bd61e576d07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b708672074c2e125d83d09a6f58cacab2dc4f7a5c83d289fa1067fef26d02a13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd6144cb7462062137275f441e9d295adfb615e40cfd87c9dfe867f8a650311e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20491cc1758335bb09657eeb3191769e838503679b09e0d8178ca41c4db5266d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a81c59a5470e1746f185cd09395c65815869397d61f5d55baa07310eff2be8e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46b90f907a6e9c36e22015081fa0cb005c9bc38d536f69b1ab49570a2bb03666`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cfee274a023727632da6ab1006d2d0385d9e80dab429da6468677c4099820ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9106541944fb5304506cd1aae77f2e88654c21e0add021a95c2d517a5833d96a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `330cec686b467dba621949253c6ec7492bf2f3f662a181477d9c5330cb36664f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25e815be898da454f6c8fba5432c985d1036464595bde3b27ee087411f1fdc04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e219ddaf0aa2a8944fb9a1b019dfff2bea11b6a4939d5b1e38286055aa97c25b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3438858aa4147d2705233367427b40689eb7bf1dfa2455578a2ba49c16c95cfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76cb14f07e713f9cbe2eaf1a6416164b10878c6ef76d3c6be9db0c63e5ee9ccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a55e41566a04bcef3bc2adecccb848fd82ffd8ac8504c8c17754ec2d40280ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9c6b2474287ed530ce120c10a0cb034873305dbb6fdab281df057379030ba64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94e9dab5de96aed309316eba1df11163ad6b39f53b49f9612f0862b81478955b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7968458380da3cd6abe096672a16b79b6bdee144e583962aa4bc208ee4594b4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddea00fe091caa11578d2f7cad6890e0452c6c5a0360da94032b44d3fe194d45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c700262d3996140d58cac99e1b74c0486c95d534f376cbd5c3ce80aa96bf7554`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c37470185ea8d49fb2c25e71b21b711d070c94fa58a62e0cc6964f2addd5c53e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f66c09300e70c30d434c52d60352cb301e7d671ffec35bf5f7d6ea6467c384d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d20887bc3abbb92ce9a3456487ab488b6c37a2430ec2ac030c33da3737f992cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f70a1826b515810c3176abd7ab743a0d64d6a4a28232e3c624505ae24290c5ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88ff19b80220ebbf73071a4abce64593bd0f319c09c73a7d4e023c8dcde13e26`.

Pinned Go 1.27.0 `src/encoding/binary/varint.go:41–47` appends one marked low-seven-bit group at a time, shifts right by seven, and appends the unmarked last byte. The model's resulting payload agrees with this order. The Go loop writes all groups that fit into the old spare capacity before the first growth. The model preserves that visible portion of the original backing even when the return uses new storage.

The author checked 1,070 boundary cases and 60,000 samples using seeds 17, 2718 and 65537. Seven independent literal native and Lean fixtures cover nil, exact fit, split growth with one or two spare bytes, encoded width changes and the ten-byte unsigned maximum. In the offset-view fixture for 128, the return is [9,128,1], while the original array is [7,9,128]. Replacing the loop with one bulk append of the complete payload leaves that spare byte unchanged and fails four cases.

Allocation size after growth and allocation failure remain outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
