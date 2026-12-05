# Independent review of `sort.choosePivot_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/PivotHelpers.lean) · [Comparison](../../../difftest/sort/pivot-helpers/check.go)

Evidence SHA-256: `801619f4194017d5152e38ae39ca88edad7d990d8bbbcd53ea91d744045c74f8`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fb3f58dca3d31ea1de7f8d6218424a19f8a2255e2cf77699da4f179a9062b477`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a2d89398e5b903c935039d920324b2099ebc7100fea1f232a44fed735f518c96`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ad63359cbb82b1aec1a8c9cfc1604842d4f39847f3f3ac4a0a7730a13ab1671b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2ef1eab4bad584c25f488ecb4e3370f141dd6b59d93362f731ff23178f9aef42`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `465903291cbff7840bbb2b94c5596ba20d302b311af5975023d332b0ef92906c`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `97ed347f8593d3ae99d89cc4c6b5a77aa4e93f9e3e36e4b479c50668ef19bbe0`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `907c74277caa0b7500f99a4ce07cacb8085ed034e4090a61abccf5477c923073`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3e3b1d19563b58dc245b9124f708114cadbc6de4fde537811d345d35930b9a1f`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `9819b87fd967345c021590256714238ed3a00d5d46fd11bc9985271e52568066`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c1a240ed4844f8c95f6e00c46bdc563d28f9ed5920cca4e626ef62b64de80372`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `88c7092056c60bdeb519e05cb337a5378ce92b87f07b4ab8a6900b4fecb48f41`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `543081fa80151b485061b36eccc6b1338ebcafb382ab37f161832f5a01a064f2`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `03bef069412efa3449f836a736f7b6a522680c82ace293f43560180af29cc567`.

The source uses the static center below eight, a median through width 49 and a ninther from width 50. The Lean trace follows these branches and distinguishes zero and twelve recorded inversions for the sorted hints.

Pinned Go 1.27.0 and Lean matched on 4,480 fixed inputs and 60,000 sampled inputs across seeds 20, 2721, 65540 on darwin/arm64. Eleven fixed traces passed for both Go variants. The unchanged counter, omitted ninther and missing decreasing hint mutants failed 3, 2 and 1 observations respectively.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d932276b6a2f0026e76d285b5f604416cb5abff88cfb6aa3b26ddf366f28777d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b33d75fdb24752cc84373b5c652a27aa003c9b5aec20845b2fa4db805f6fc3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec8778995ef38244d994a1784fe3edd6f581246de1c3dfa5172aac1c06d88b15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fcb1de8b6602285d5c8e2cb4103d51af028452c7caed04ac04105b28e119aeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dfec6f4f197c5353030852ac936daab068a438895cc3364597e1d49cded4456`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5911563fece167ff43211a3947f1a34a011c79b415d378935bc763da609029d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fb7be618d06b6d28ae811295df0f28cde53aa7c8e45a79280db2620330d2a8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e76d46a393d8282f36c7690329f248633158786d846f1387c98f07b5930c18fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14df8427c2bde782e26955952acd4318529b2725f5686026a57ed8ecb5c6c379`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbc9e99a7774f203c2306649a9b6ad3f9de90ec39d847b4ccbadd84a01f32984`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a411af6155bd297350674aa09ce9910f6769670ef2ddcfefff1113da23197e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `360e802434fde09f6951ee5ec8253f72a16622afd00754f71a728cdcefb97532`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db979a53a931035b3f8c5d9d8d0d7e0533a1f63c96906246f194a42c5ab2ec4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65e290a0d9cb936d25b0a5e60923a90dae6b0a98795d4d6a36e19562f8e71d82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09d8e31eb5afff9e508ad9133ca2169b3438c222511b292084fc9eee71fcd3d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `284da69c92d095dab28bedb7e529ea3b61488edb399ce4efbbfa3316e76e6ec6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a803c64c9134a33a2417a0c30baf1eb3489f1f3182255ab37e918c4848321fa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `769df5aee3f1e48b2495bcb9016a808b91490043ca82b5a17b796d53685b2eb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bebc8a284ecb3af0a524c9f6657e3bef20028ff20d4b172d18e892eee83937b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0986028432e65ae51abc450b13811d952b3651716f144add1b44d60f58e598b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbae8b0cad1bf53de44efbd06a468dbd7ff6e354b52e86355fb6015221b7ab99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a6221d50f566ffc51e4d6ae032e958909af7bf766f3b208f40723dc2fbfcf3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b32359eab8ce6ec5a239593a283aa57e273b66de9a94c3978f442c21071e45cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `441d082c8fe8a78f55a5ee9a5215de827a55ebc4290d49b7cf442a458ed1aa1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06d726abca0b848579bcc269c1425eeb97a67ea8b195f541ccdcd720e2cdaacd`.

I read the pinned Go 1.27.0 declaration and checked the model, theorem claims and comparison. Spans below eight perform no comparisons. Spans from eight through 49 apply the three-index network. At 50 the three adjacent networks run before the final network. Zero and twelve swaps yield the increasing and decreasing hints respectively. The Go package overlay invokes the exact private symbol, records the ordered Less arguments, and rejects any call to Len or Swap. The comparison covers both callback implementations with scripted replies, including scripts that need not describe a consistent ordering.

I ran `go run ./difftest/sort/pivot-helpers/review` on darwin/arm64 with Go 1.27.0. Eleven independent literal traces matched both native implementations and compiled Lean. Leaving the swap counter unchanged failed three fixtures, one for each helper that takes a counter. Reusing the median-only path at span 50 failed two fixtures. Dropping the decreasing hint failed one. The author comparison independently enumerates 4,096 complete ninther scripts and samples each helper kind with 60,000 rows. [Reviewer control](../../../difftest/sort/pivot-helpers/review/main.go)

The scope is sequential access with valid index ranges, a non-nil comparator that returns normally, and a valid counter pointer where applicable. Counter wrap is modeled on signed 64-bit Go.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
