# Independent review of `sort.siftDown`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/LocalSorts.lean) · [Comparison](../../../difftest/sort/local-sorts/check.go)

Evidence SHA-256: `cef3c597a269ec7041e88f7771ffc43d2b83676273ce44b521dd564f0e691eaa`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d7ad6b9781a5e92d37864e0ae89f4af2230b86e63d88b23329f9bfd7374a452b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `34b4401996a5a609a9c0570cbe7f4dd5ce24157dea1cfd490a67fe8eee3288fb`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c78401407c128322e7ef0435fbff5e64d48ea44e5b6b973e1c4a4c8e1b0f74df`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3c46fa92c3b7124bc551decb0ea0079198caa5d2c78a40067badcd21741bed42`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1acf35f44ac6e3455d6bacfef9d9022f5559a3272e626172262ddbc12d737203`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1d0da5e04088cb683dfb545e6bc230634ef57cdbc67251ec3eaea1f3afa9d8b3`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `e4969224b1158244a7fdcefe02912068fa19678b7c9921fdd174c589a4ea61ae`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0eeb5c87a9a24697ab79960b69730b0fb5f1c8ff5c0045c0042e61856d2d8018`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `a9e1430c812aef029b000691e97ae2a93f831effe6c06fec5527146c297ec1ea`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `57366450f7c2a19e018578063be684e8d8a3cbae96f65626ac9b053972ab0b6a`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c89b404f476cd1f89277cbaa2646d72bb32d12e98e0c7b106090a1fe012a9ee7`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `1577f9e328f12f1a55c2864850e43032a24ff1c2fd28d64e9b1ee139d12d74a3`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `89cec3a1d75390910a403c153fb32f9704265a853847a9197ecf3d4f6902227f`.

The source chooses the right child only for a strict larger value, then swaps downward only if the root is smaller. The model tests the same child geometry and retains the exact callbacks, including offset indices. The shared control passed 12 fixed traces and rejected six variant-specific mutants.

Pinned Go 1.27.0 and Lean agreed on 17,087 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `517b52713572a52257e33f58281f34ceecb3ba80f0655292ec4f2e2cce0d7d2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aff20af9537ab432f4c08d93dc24f7971e5f157322cc039806a7dd37da3bd95b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22fbd993cf65f954520a85b898bed1f09fe1aff7692714081cfdc169d158f000`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6933273f3544d01ca7ad53eb9c8058499af9a2b50d1ca4fc36bc7317cf9f32f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acf4569ae2206e799b9631c02362f971e0d9bac6302bf9713ce64af37255b0f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80bd9ac90265f476339cbab051dcbc0b711e0a46082c817abf66cca01290d5fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4229d10cb1d2d8b6b1b19978c754adeaefbc6fe82d0e5325cd490acdbbaba4dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b50b3374d1299c70211660eb420b0376c78e99f74c455e375ecd3485e4b6e9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a788182a18eedcb294dc8971664abea6929896743d931eb7d0ce1267f3e6919`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `656954fefa5f2c940da07de7ad434757b23a72b1fe40d7079ec6201eff6b980c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13ff1dad0798de30cdb6d40ecd7b381e8419dac2c4f773d7c66acff249149b3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00c937a5b4c157a8aa0294fad7abcee8107b7ead89bf3219e96e7cd379a2c2b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73cd8bbaac963c5dff0ca3fee4cc95eeb8c6dc4f8fffe7a9a20280613438fe94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b410f1bc0d123f5ec928d63c2175d7d2a63c6d61e002774071b986565cbb03ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29dbdf2ae0af70ab5cf835dcb91fea36f75712b02b279d942c8f765afcf9b1c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2561c84495b9e6aae584ac9c5389cdf15dc27d58885a31ea69551df6a91aedd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1550b671dec5d1d875eca57dc64f3ed7ea5946ddb9512156fa1f1790f2f4ca24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `044ab5caafeb88cccc946a2d8e22b5b5dcd23f134e9e0c9e9c2ed8522c1ef5d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `299e81791a9f397185f4939fdf32e584f11a708f6d497ea8535c61527198e3aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `289a3c44492c7c0845c3fcd599a6d255570f2bf2cb1bf354384ffb3e06eab62d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73fb0b956b6c4006d638f4d91452ee16ffdfd3bee131b5bf7be49e25c9868164`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea348bc9134f87bc75c0325bab2a7652206b0087550b81df25918d5c6e4b2ed0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `593c5125470968f166ad610a3528bc0ce94d863fb7121f559269a87c29e2debe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `907a146fbd14ffd6084a3b2dd7c33a0661a24c7e9720a283385275a949b0f155`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99740ebd2f64fbd9f51b84dddbd1f8a8e4478abbc5dadd152df8a3e70e59241f`.

I checked the exact pinned Go 1.27.0 declaration, the Lean state model and the private native overlay. The helper chooses the larger child, retaining the left child on ties, then compares the root with that child. The independent offset fixture records exact comparison arguments and rejects a right-child tie preference. The overlay records every Less and Swap callback and checks the final array against its independent oracle.

I ran `go run ./difftest/sort/local-sorts/review` on darwin/arm64. Twelve independent literal traces matched native Go and compiled Lean and rejected six variant-specific mutant traces. The author comparison passed 17,087 boundary cases and 60,000 samples with seeds 17, 2718 and 65537 for this declaration. [Reviewer control](../../../difftest/sort/local-sorts/review/main.go)

The scope covers valid half-open ranges, representable index arithmetic and indexed callbacks that return normally.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
