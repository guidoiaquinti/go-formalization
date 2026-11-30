# Independent review of `cmd/compile/internal/abi.ABIParamResultInfo.ArgWidth`

**Verdict: FAITHFUL**

Reviewed author commit `43af242` against pinned Go 1.27.0. A nonzero local offset detects failing to subtract the base after adding the spill fields. The scoped Lean equation passed the kernel axiom audit.

Pinned Go and Lean agree on 1,620 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Three independent literal fixtures reject fifteen incorrect observations across the twelve declarations. The scope covers initialized and bounded metadata, assigned offsets and the registered alignments.

Run the [reviewer control](../../../../../../difftest/cmd/compile/abi-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/abi-metadata/review`.
Evidence SHA-256: `7f3ae1f769e2ca2acc639088dc31f331d9ba2074403396f740234fba4ae9fcab`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `62b72c7fd42ad828e2d1329762f96ecc3e75d3bd1a805dbaff3af31e6036610d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0f6f7215c16f504acea2e1de31f487fdce900f3e946dabf39d95860eb1f43b13`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1bedd7b2441ccf17249b96441907a534bd2410a6eece486666afbc5b406eb49f`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `eb1efa4ff0c143cd30c0f6fb7612e43a207f1e224faf90f24a555be292b1bb68`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fbb95c65f029d25dcd1a7c6278f3880f217961dd11129ee70bd055f006693d05`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9fdbf3dd0ccd5ba44c7847d8a909a9ed51ba7cb2eabe84784d1bbdd9eba64753`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `239a4f02941d4600032f16d2eed40756496febe7b2086c9454481eeee57c5db6`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ac71357cd70554a47cd3b7af9803ee6a6600fdbe5fab611f7d7724ad1d58ba36`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `9e04a470bab8d9d9098cefa8d7166d9b2f488580b21a296f5ac81e89016a4d07`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `0856367d0461b3bc925a7d2ebf7229ff71c2a0031a8d64b8ac9b93db27cdff37`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `5507e0df67c60243f1e372ede33ff780a8cc145130ad69f7eb919f166ade6992`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `43844fe640c620ea91d0fab6cadfe8f437d7efff82c1b99d6f555b083f1db330`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `62e79435846b1318926ba4dd2ad924526729252faa9700fa3a1c588e7a64148a`.

Go adds the spill size and displacement and subtracts the local frame offset. The model preserves that arithmetic on the recorded nonoverflowing domain.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 1,620 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed inputs and rejected 15 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80043cb3aa617213834026dcf64fb5c61ad2417f9c308568193760236d42bca7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06abea6288aa1f837685f97cb4c405896d916fb0a0833f069c5945fcc9edd4ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ff2f4e390ef4a25cfe14275c424a654e1b8cbe80ada4d4c1a9d06862e3b8860`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf8e569b8187323a8575747bfaddcdd0f45e5461bd0ab058bc89b3fed34d09bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4866da07c9a74751354961fbd73ec58494cddb436b67c9f05bc480cac664c39c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `481bdca8b41a8094aa8e9fa1382e68c4e4e42b78a740358b655eeb03ec6e1ef4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc03c2854d5f5f3798b029d7612c840451a07c6925d4bb608aeea0bbbc13b640`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9016520fd33a3e8be959ba3ad869126b487130698d7e079a0c4d116cf7f6e9ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df679405b7d7a65e530f87575936c08a6e5be6d1976120a49e48a62bfa8efd4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e7befb6072a1f88ee3cacfa86e6c57290dd8b8db6b28ea1137c651d6457562a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abfd7424ec62ba61cdcfd59ea22f50ba3adbf5942101bf28c3b19276042f5ed3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e437fff245ae30adff939e575476108894a5d5dcce695367e28fb379bd69f497`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50a5a46c66d83abb1719b889bef1d4b833339f5537bc01b878680cab7d21bede`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a71a7d2d8161add14825d201b2ee8d116dc55d49015287ae8eff48ed508c05e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3de1f247648f703ff201c2b4949f95314648748b7c134235af131f6d798cfc34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71763189da5a1b1d0c505379bd0c5e8b37f61a1156c21d22636dcec057da96e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd78229a63c5d449db901f238deea6f191a03dcd9272c79a9621fd85ea38fbab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0448268209e1780c4df0e2de713b95a4a913f8b87131f745cf695258b96f973`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6c223ae5c338e296d061ce8022203a109d9df79cb0ee4945831d2ce81e6f165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2fb7e101e49f229f0ce90c7561ba5f614c03b4dde977ddaf0b333dc45f3eefc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8f226ca444f46a99c1cc1a04560719ec9b58931e98fe7f0c538e57595c65f12`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
