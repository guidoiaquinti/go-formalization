# Independent review of `cmd/compile/internal/abi.ABIConfig.LocalsOffset`

**Verdict: FAITHFUL**

Reviewed author commit `43af242` against pinned Go 1.27.0. An independent literal distinguishes the stored local offset from the spill offset. The scoped Lean equation passed the kernel axiom audit.

Pinned Go and Lean agree on 1,620 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Three independent literal fixtures reject fifteen incorrect observations across the twelve declarations. The scope covers initialized and bounded metadata, assigned offsets and the registered alignments.

Run the [reviewer control](../../../../../../difftest/cmd/compile/abi-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/abi-metadata/review`.
Evidence SHA-256: `9fee8522ff15750726bb9a14fba24f84f05dc7ec67a278df0994463ca899b9ae`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `90ac8e173a210fc698a5b13c8b00ededdd6f3ac1b44a3cf86047f1b15811d3b0`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9e4900e59864708265d658d37ba1f8da6201cdcd8570a41ddaa0d8cc94427566`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a64d57e704f23c5c0782765925fc9742b6eae09ee704b359f6d70cd9c2391851`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e8eaefbd6c523fd545841a7bc2dbc84a76198375221534ba50e8645b8a5ff4be`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b2ca7e33e24638baf904e188463e33cae8a8138b25273e2282d319729ec8e7fc`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `52f47830c072656fc96d9b56652013e5b0aa9b42f0ec4367096939269a4f4c8d`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `c9ae116e34cab4cd34d715f9d17cf865aeedc7f4fe52737226efa8349e68192a`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `88e3ae4a43644d927ee4e3c79521f618a36a06ce722ffa8fe1d966b59394511f`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `c221c1f54be7d8866432ec0115b89e86eea6fc36017ec965ab176c38aee77f08`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `241c7544908aa6d8086ac4eabb790dd50f7f9bc18f6d74930e7bfdadd8d155a9`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `0a60831d0782f11fac87a1902ee4cecd79c2c83064b672bc513990984f6fb8ed`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `aa149f9c2e0f9c538523efba7136f2f213b0434d5af7c40bfa656ecc370bac79`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `18b49783faa3e2ea29523d7098ce755e9c1ebcc6550097e015f9b01f59a8f306`.

The accessor reads the recorded locals displacement and the model preserves its signed value.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 1,620 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed inputs and rejected 15 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a594fecc5667adaf967713317b851279906245f9c76cd20475d4266101352f0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d05bca064c8017fc0dd9d1b7afff394cb060f3be22dbfbc16ebbf0ffdae4c7bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c5d9fefb0ef6d3adf21fda2655b2970eee82466d26d633b6547b58e2c8e35d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95abaecbc3ef63e690c1831d009b934fa479c9deafe9d0aa43b6e4f0255a147c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b01614ccef124d18d30780fa2f15ab0891f632d3b642091dec8afd286fe959f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac954d2e18f9829a9774539c0ffb45e2c6cfc6064fc5d9f339b9d95385fe4a7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9de5a014d35d268a59fae9e6b482198a586dbc11ac39ef94e817cbb0e1c2bf2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aff143421f1da79a64eb2119a3635a43b333f0b91bf504ad85da1fabebfcf36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `617ae095bdaf2abfa7eb2d69590d99ea0259b796c250b444dc616bf13587991e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c5e74f1915d4b77427310db6207e6b987c082ad2ab5e202b6e0c0a7ebdee34b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96364525dc6bb4a7df995fc764a3041eb6c9443164bdd69cdda8878d22be560d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `226e3e95d5a6f4af16902fd8dfe64e6357691c075e38056cfe1d955c1d0ca469`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07fc5333886b8a41b56660097220b3244011385edc73521fe46d36bdf0e28932`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `235dc761d9e6dd77daf29fcc004227246e0aa65db005435ebacd50a4c881a01b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db89c07c94022622085f019573dc9c45181de1db5a29a96d2b25f5cb6b1cb784`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f76a63aed58f3cbca9ded8955e39366566929b97f84092869739e53257424e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c00de28a5ee0fab95640d1efefdf9676f95b9a15faa64e71b8cbff95b285a04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8a964c0daf359c2b19ffb5a23d8b116baac37a6ced0ee862cf2d467d9ae2cf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50aca674672d3017aff3d5bde3014dd1cbe6ab55eb6cec23efa7bac44c337a7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24ceef32bdc1b3f90e545556f91c5f0d86e9db3491ac7468a3db8a863b45cf21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7431f720958261a7a79553e42acb25699807d7206e04a4cf1c7a88678257151e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
