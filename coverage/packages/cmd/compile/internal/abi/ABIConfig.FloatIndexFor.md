# Independent review of `cmd/compile/internal/abi.ABIConfig.FloatIndexFor`

**Verdict: FAITHFUL**

Reviewed author commit `43af242` against pinned Go 1.27.0. The fixtures exercise a register before, at, and after the integer register boundary. The scoped Lean equation passed the kernel axiom audit.

Pinned Go and Lean agree on 1,620 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Three independent literal fixtures reject fifteen incorrect observations across the twelve declarations. The scope covers initialized and bounded metadata, assigned offsets and the registered alignments.

Run the [reviewer control](../../../../../../difftest/cmd/compile/abi-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/abi-metadata/review`.
Evidence SHA-256: `fe6aee2f5b584e99503602c0619743747c26589a8a6cf54ecb69ff1dd130a11e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f63ec99aeb9d2078f693ba9bfdb0dc44d35e4dc9336d9b195971d66a1cc82d30`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `316221a6497d9e8425dfa6c650b49c16fbd9942df7e5b3500b4fd551225a038a`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b3ffdb9ebc07f58d6c1c7ceaf803ce96ef86e3fb1f710a51e5afef86a2bde83f`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c0ff7b991f1654e6ddcdcfb3545cf017392a9e4f51a31a9ab2c8efc1c0bc2a1f`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b9d1ab85dcbdad871926cd6c86dd41004a2787f35fbaf86dec76a4ee53ab10d9`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `43e83e8387010c2bc3428d9169f8ea45a9c5cd6cd691b58c2bbf170b415d6814`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `fcc755b10dd0ec52e43be054a00a4a881caca8ad25c2d2c5d42dff8d8f5bf0e2`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `32db24cd8d6aef01c03360488eb5d0459a640be8e435a2d2ab2c7b501cbf38e4`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `d5730aff8e17b265fc32a24f3370aaf5e3432c2b5bb82e0809b1296cff9edf3c`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `4b329260557e46878ff6902c4ad215726a801c13ac3c26eb8303f5cfbb73c242`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `75f654f7601bd9db99ef8e813d1b051578f1b6bad075dee5ae7dc4487b8f4db8`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `0b2af7ebc1c409ec1271231148f66911a5a0d52dcdb13adf33aadb121503203e`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `efc9fd7ee383f0d246c7a37a44d7af4e4dbd085c51612d0fd20727c9919aff3b`.

Go subtracts the integer register count after widening. The result can be negative for an integer-register index, matching the Lean subtraction.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 1,620 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed inputs and rejected 15 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `299f340cc2a75532465ed16950d6ba1d0a8c81a9ce6873af30ae72851b5d1d6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `487cc502bdf46a8d4e5591737518c3512977ad1383ac0449b16c487469e76d70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb53258f4afe1972b6a046c1f7c0908c0d6e0013a343041ee20dcb28cfb2c595`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c364182d32a5ad6ee90730e6cd3ee414ad943544f1b2755ddade9c0fe1854053`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `424a7913015248ca50c146f917a37207ffa83665de09af9e595b5f89ec476451`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f81ac532638c19cea3d74c62759775f1dac7e446c89f7c670cade5e8b53ef82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7b6f4c68ebd325cee427c28ec53f1b759d82e0b3d6662850546941fc1a71e56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f945ae41346d4cdf8ebd92547e7aaba9221c14197c6ffedca0bc8b3d58841dfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c646663af8aba258200a874669d3572ce999ca5f7e2d56242ee2a490d59d2f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9cc6ddda40a8a16fee8a0ff768d9693b256668922322c6e64be8aaea62f9b93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bba1df1f9f436cafd26a9b53167f182dad4aa4f84d8300d4b542f3617d8f4b96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4216ef06550d0c4769967f00dca536870ed734ada83227a2717f44be7af5220f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e746c6dcf9ffc047bbec5171e73c4ed82404212b8637845829941afeadf7c20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4791e80312cefda92dbf58e54c94fc94fb18a514b6e339635f79f63587c13d4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40d6ce4bbbed94872fb468c3d25482345de1446b0c85d919e44d53a199be6333`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61a87b0f649c93c2a2780b25c8296449816043272b1bd9a372f6ff8eaec1cdc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6248bcf268d5b508aaa59dca032e65f88e647614247868ee903943d6a433e918`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70589e308bd102b4c9bd52c4343a7f73159d5917e68515d9f24557fe735b3975`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d73112ae05282802cd08f4d03953b69d4eec885fd7e2f2459539a19b2aac153`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd1df35ff4373b8e482e45a635875558c22e87529da35e02a69b31ee5e8a0b70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5985c17967024960b9f4ffaf4739ab7256eb6759598726a8986e4ff4c149cc54`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
