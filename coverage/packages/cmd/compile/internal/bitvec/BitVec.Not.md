# Independent review of `cmd/compile/internal/bitvec.BitVec.Not`

**Verdict: FAITHFUL**

Reviewed author commit `e3e7767` against pinned Go 1.27.0. The 33-bit fixture detects an unmasked final word, and the 32-bit fixture detects loss of the high logical bit in the full word. The scoped Lean theorem passed the axiom audit.

Pinned Go, Lean and the independent oracle agree on 4,096 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Five independent literal fixtures reject eleven incorrect observations across the six declarations. The registered scope covers valid packed vectors and nonnegative search indices.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/bitvec/logical/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/bitvec/logical/review`.
Evidence SHA-256: `09e6ad9c7581cab41a2bb81bff716e5517b658a7f9e56384de0c592ced3b381f`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b37a3eaac4803e2f3e7fe60c60e581070465bf6660c7894c6a57c36bc54993df`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bc301d69c2a709371afafa35bbbd097710d2f5f78148bfa5d6374d576414d32b`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9638c59f4619da386558fc2967de31784f2dee822cf3548d12dfeb7ee109f6c2`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4bfc38a2d100ab028ce57e093d3d3023c6e88df3dd4dd6004d20ed8cea449490`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `11935f85136cfeb01718d811f6ddef0e82d47dcc8f1de6a4d07d56ff92a8ce11`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b9f58ea1fff31cced1498baf9f3a8a5bfeafc4da8c1af058f59fd5bc3982b645`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `6e796aff00642a364c1372250c24dda409bb9524ef406498df9a60d10bd2905c`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `47ee731fc88f12588b13ce7fb33968b66afe006e2d7fcce64c2d46d1a5d6a885`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `3b428892140c3c90970f1c08ac0335087029321950513bb4fe726aed8d6d13bd`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `a57fbc825da19264956c11cb10dc7b2dabe20a649488b9f9accec1e6ce020479`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `559452ccfa5a1dab7768620ad9b7a88f1fc5e94020c0dfeec4873b03701c72d6`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `6079fb206a45a11f65293bad6beacb3fe1610d2c8631d4158a86837a0b4e76c9`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `49065d4deede6fcb54af76df5f9d9df332e0a76d19a7bdc6f34cf0a70a8cf5b1`.

Go complements each packed word and masks the trailing padding in a partial final word. The Lean model matches those stages in the canonical representation.

Go 1.27.0 darwin/arm64 and compiled Lean agreed with the independent oracle on 4,096 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537. The shared control passed 5 fixed inputs and rejected 11 incorrect observations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63e3082e237b25b1b39bc3452565e6caa0a61111ba2600b3034850e1ed9ffad9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b23c3b38eb64996a519f8c0a65f8d3f43f29c4a8df230607bbca64f22a1640f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `355bf1017a1558a7df4a8e1ab24155671c9a51a9b2c393836c092968daf3cca2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a811eb0dffe5079fd48de0b97eff80c4aa396ab9dc774a486ebbbbd292c9cc7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d3915fac12fea00f09e4e99cd6c659568f5492ea6395c5980163bfb8a60fd36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1338b9c3eb2d7481a8f7948bed8ce6859557b0750110ab6e4e3c2296e33f9a83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `911362fa74e8fc94f677dbf51056d2f09c26d8c65935a697c1ae19157a6ccded`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f60e932b25660903609f0368738b79d35d153e304c51729dceba72077ee710c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfef718b55f6e2eec663328137338c807e5bcc624de74b6023a698f53b17287a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f966a43bc15a0a56b8c93e255f710ebb680541c834acb8804266c5ef08da5357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `550cc4badeef10255586a6de630f5a39299bf61b21de045cc718a06ad63e6a9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d1ced0b140897ff54280441b6fa3dc88afb381b05eed050bd7e2473c05ddf47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dba477508980590db3673043ca71468d77afd9ec2b51faade1ac563b9c77a356`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbab4f27046b9062dadcb99823bbd03d2a5e0f321e8dc2c4b0fa949fc50f5290`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0c82a1095d6af33b7201dfe345f2d4a48355996357c66dc0119bdc40edd4cb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77c85cbf96324a4b7a19c3293f1b2195c106e2fb2b2fb35e8c9cf40f9c75763b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fedf868eb92cdf3021e585f2b7ffd643ed2196d26e654f30424e4a77c18f04f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f065bdcb34bba9ee187d6b67fb1ece5f34c130c327d31585222dfdd5cffd670`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47dfa1a50b16108fa9621f0d5b3053637ebc6adf29b582dc557d861511d8e647`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9b88afd02257016357110a1e5f9b2128a968a81c694d75c443f54742b944914`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e9f724373fc75831be524fdec54da759861941fa01433c7cfc78544e793937c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
