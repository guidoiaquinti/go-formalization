# Independent review of `cmd/compile/internal/bitvec.New`

**Verdict: FAITHFUL**

Reviewed author commit `7fdb093` against pinned Go 1.27.0. Independent cases at 32 and 33 bits distinguish exact and rounded word counts. Both nonnil empty and fresh zero-filled storage are checked in Go. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree with the independent oracle on 901 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject seven incorrect observations. The scope covers feasible valid allocations and constructor-produced bulk states.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/bitvec/construct/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/bitvec/construct/review`.
Evidence SHA-256: `220c420f0f469d3c8bb2730ba6719ec92478d886c389f4b74fd2fcfc195e2a37`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3a677bf4ab11f99744a9a712103f6181f19b493a3f6c9639648ffe198a99964c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0d65b7df63dda240d8cc4316754ce3e537c4619d63a56f0e79f48973f6c3c7a9`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2de1dd03ddbebbe75a23dc75d4c164f45a63f49a1144773c308ebdc23bc07cab`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aeecb739c3a55f52e55e69612acccfc0daeb47c6a2dfe5a788f02221874b7bc1`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d4b3e23922809e4e24d179fe8168be5ccb298c8145190e8bcfc98345dd3d411e`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `691d85e1aa99945400e6618dba187c9ff15b8a279e24e50bbf6e93cbc8c39cfb`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `34f95d49fba11300511024c39eff4d3d192750307ab31ee6d79ae27a276c0d7e`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `036d212a20ad010331e425c6269f4ec4c2b972fa8a044aa832d318f1af3fde5d`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `edf17a291999ad416526a7266cb88be18b33698772c42e4103d59e182a333361`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c3b4375590fe158b226a6deb792476d4b9452affe7017e38b119c65ac134515c`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `7fd7a57da35a7a0e0dd43d371b0fdfb7874e5620da81cb137a51a64837ad5042`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `f4d18705d1a28afa84ec0b9bb43c63870f53f75fbf45ab91ac74ab3c2104b8c5`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `51a5a74018866c522c1276d5d8dc721ae0c123bf5a75bbb891cee9394098a64f`.

The pinned constructor rounds the representable nonnegative bit count up in units of 32 and makes a zeroed slice with that exact length and capacity. Lean computes the same ceiling and tests the zero and 33-bit boundaries. The controls rejected rounding aligned sizes upward again and omitting a partial word.

The pinned Go 1.27.0 overlay, compiled Lean and the independent word-interval oracle matched 901 fixed cases and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. Four fixed reviewer fixtures passed and rejected seven incorrect observations across the three declarations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc3a0618b5d57ffbf1db36fb63e2f7ba84ea00a06c14634710ab783c08fcb5ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f6199529f39943df76811fbca9a38f87d6c0994cdab72562dfb1e777157cf1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63215113068e999f23823fefcb759c2ff7b47e184acd4b3738d0fee58646d615`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17bee740a2fc685884aa297508418635602371b8cfeea2d0ea61822f029f40e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a629ffca6704537e1f5475b9322248deea877002023546e5701968d70f7797f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f7c77b5aa32d47314649310c9cf6c05060febe0f0ad5bab743243865ca50eb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `170a8c6e2d8626045df439286a7137fa2d11be893792d5d7ef591997d1a03079`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d1b8d063ae396eccad446d16121cacb0c2a6e08ccf7d2a2ace522c41efda144`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afcae8c1bfaba0531bc499d6edd99806e0c4b70e7d359ef41910be4c8e34252a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28dc738160494b8818ccbfc3e7a65091ce75acbb490ac04b5db8e091910bf85b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8ae95fa4789b19972e72da79df2708013682a1c5827109c6dcd1608e985c800`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a75e28a1323315af1a7d9ee7b09edad9020129dad2b5a7da02268b15b8a93e3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5744f8442403d76ce4587840569dd64bae2c100d26c7f9a9eac863ec18f74f5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b2e42d97743940b1ae8cb7623f20f608cf8f2555883527f7660514fb71a4621`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9859812addbf779c89ed5fe0484510130a0bc5331291466f4cf3f21911c5d70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95379ac871a23aa99c0a3e998763d8a30e270a660076788afafefe1bf7a50e29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18948b90b02125755156d9216a37166b0cc3b2cb46b1a55b493f440ef4bc7074`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec19a88a165ad045f854927dc7315636707bcb27055873a709ae6f40dfe989f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69ac1c038a748dc58efab4245683a4f1ca9bb7e56c59a8a7e729f2d598d529e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `562c04fa649d3f99c0a9cbf9c5fd4464fb7d1281430b9dcf8a1f44c703e8fa4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdf3bbdb0c22750ceb743f7daad0c9919031b06e678a159cd650793b669e2b12`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
