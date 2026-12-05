# Independent review of `sort.medianAdjacent_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/PivotHelpers.lean) · [Comparison](../../../difftest/sort/pivot-helpers/check.go)

Evidence SHA-256: `5bf481fec9c29158f785e6a607acf4a291e8ece599b11546af2ab36065371cc0`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `278af04c4f42b207f1ffd199fae5a0e1c58b037214c9b0701ceefe0ec2653b4f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `415f043e072a4280825f14d7de7453a14422175d11b15e66868b8f9ec1d4d924`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c9b7657a51bbc38b3293ac914b1f013e1184d8ce6e48c7941aa686fc4570c711`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `969d226cf0438e997aa3fd49995d0b56b08baa629cec1da7d543d096d1fce5df`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `461a8f822cf3f066598180279afb8cd121ac771b3d886dfab8e2c8c3b3bf6e98`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0fc7bf5ad6fac5492ef164720d7eeb2887caa630b42e358ffc16774b5e34b816`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `65e440080cd98c18b116e33092b62048a0aca362df217e8a75f0b5aab5e8abbc`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `cbe641f581bf5791bb920b13f946100f541bb891648ec834156379233a9bc0d0`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `e9720ad0deab4e9161852a60d3c8eb8eaa3f2eb7c142f9e0f94f1ff4eabbf7f5`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `5828bfde6f1604d75789cfb8cfb53f9549911a9f18ff1e6b0b0dce2908fd4d2e`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `bf71e563140222fae8da2dd166b9a47a9a81f4970a9448b5ea2533ae64bfe99f`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `ed5d2c51257fba76785694a12ab07f3a20f11bc1237a883c1af2a997290ef82b`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `d0784e3a1929668e186b29c5ccfae1f152160276f16814aa3cd3f8ec9c95101d`.

The source calls the same median network around the central index. Lean uses the left neighbor, center and right neighbor within the recorded range.

Pinned Go 1.27.0 and Lean matched on 240 fixed inputs and 60,000 sampled inputs across seeds 19, 2720, 65539 on darwin/arm64. Eleven fixed traces passed for both Go variants. The unchanged counter, omitted ninther and missing decreasing hint mutants failed 3, 2 and 1 observations respectively.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c8d3b1aeec70384b389d0791829f8441df73d23dc423ec4175b677e41efab48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8d3cc4be62f8c610670cf23d07655e8ec077dbcaf3a5eea90abe7865899ffdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff983f35c369ca7fc522610ab30a555010f1967a8833487107932fa155001315`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dbc56483d19c948ea4504174fa2890b9d6af3ef44e7f53aea5928d478b541c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0c5914b7f4ac73fa430b012b6a92ef2e739b40c699608ef7ef5f05498000c06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f70630a5e7ad2a979e0c41992d39884f752e7f5ae9c1e548e364976bf9a13362`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `582dd765d262f464fa63646a50646ef82da8fc5a5b3b3b3c01374cbda963b772`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d3a4e383385b1d5a32466583165705005517b3bad4d37c734f1bb23910c13e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `499e9e2ae3c440008e9f0d68b309d1ef2a2ed4c3e0af2a7e6f994730be4f06ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ccd5656dc0d6b659477bf143a524db9199c0bf415df3862a9238fd4dd99c7e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f0c3069cd7724a44d90fc1df4eacee043cf70d8ea068c43b31d3b55a3c33a8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac4e5e410b4e13599e08b772ba49aa4921a4a4c20f010c413bd072a20444f2bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `319daf31ee29e7d24ec527205622fdfbdb3abe251fce15f47be3b1b8ac94c511`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87b7c142d994e5f4ec4297aa2eeb1eaeecd46172232d9b52c7aac1ff49a7b478`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1186aeda8a9f68b73bd3a3bc0ba08d5b2fe89c41f3858350545551615ab69cc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4866656ed285f7aab08d9182ea6267a959a81e4cfc7e3af6ea2646cb0d875091`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92ade56d61c0748b379b1c3ecf0f69324545021eec5c004031f475796d3a0f6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38d39003af42892c39bf850c5eae4d9adf6fadf91637a775661f2dd24aa8e413`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fae1e017f33c8fbd39b3bbf2f515f1e6b8337d59583515930ede152f43cae71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c6df82199879cc2fb97cbac303deedc3301f978b00a799470a48c79ae99734a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26c3407537f253ce3389d343ca3e5aaeb857e774c5b668632af000c5993b581a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a7a6d9698269f01f14a94df2275a36940944e33cf3fa0378b9eccd91171006f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ba11da3d27d0640cf26e97ebabb51827ee934dde9e718e8b32fa8b1c48650e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a2894ff6692727d0fdbebc22e69f363383f18fc95d86f3747f2f690c750966d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2fafd00c24b3b1011aed9fca65eb14cd390a0199739e2a221bc1c9b3756b273`.

I read the pinned Go 1.27.0 declaration and checked the model, theorem claims and comparison. The network receives the predecessor, center and successor indices, and updates the counter through the same three comparisons. The Go package overlay invokes the exact private symbol, records the ordered Less arguments, and rejects any call to Len or Swap. The comparison covers both callback implementations with scripted replies, including scripts that need not describe a consistent ordering.

I ran `go run ./difftest/sort/pivot-helpers/review` on darwin/arm64 with Go 1.27.0. Eleven independent literal traces matched both native implementations and compiled Lean. Leaving the swap counter unchanged failed three fixtures, one for each helper that takes a counter. Reusing the median-only path at span 50 failed two fixtures. Dropping the decreasing hint failed one. The author comparison independently enumerates 4,096 complete ninther scripts and samples each helper kind with 60,000 rows. [Reviewer control](../../../difftest/sort/pivot-helpers/review/main.go)

The scope is sequential access with valid index ranges, a non-nil comparator that returns normally, and a valid counter pointer where applicable. Counter wrap is modeled on signed 64-bit Go.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
