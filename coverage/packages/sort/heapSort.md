# Independent review of `sort.heapSort`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/LocalSorts.lean) · [Comparison](../../../difftest/sort/local-sorts/check.go)

Evidence SHA-256: `fe36745333f85b99f220f5d4c8cc90a949ccdf84f97f231b38d8743f5d4d49c3`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3bfdd17cfccdf4095507a5134ee6f5805b7a0df156fff499a97666ae51192d6c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fe9edecef9099b6457c26215aca4a4ab10b4cf4c0ebe8491cd267728f705efcb`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9f0b40e21f480d3b864a50a2c1e36c82b91ca232b368ec30680a82f2ae6f1523`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e46e5db13a5737750978298978c2b030f4a7f51a975b3d9c32531adc18024621`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5b4b1f0d12c69e0fe1e324483c0e5a60d2d7c01205f8a738066126c1ab5085ff`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8fed7595918801e71d91b9369e0bef998400566840f793a6a056a10c430b1334`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `922aaf80a5ea7529943ee7299b9403b7e84c78e0aafbbe9d3667e25ae2b06138`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3896593effbe74260cae825fddfefebb58619406f1f60501ffeb65c06af45892`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `4aaeedb5c175479df963c1939353b05ff3fbcb1ddd87f5dce940dd1be9468f82`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `b5a8ea4f13331e6cb79edc680ee7a33691ef90dcc6ba8c8562cc2526b9dae8d3`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `4de0428b69923f9017c247d2ef10e2fe9f1ca3bac324cbac9d0eb86756ca18c1`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `248965da575cd41f4d336c6ac183d0980b2cada45ac1ce6db2446019bcbd3e3e`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `d98d065bcac4d44fde6d2fd6cff79c14086a8006b281ceac70133a178bd09ae9`.

Go builds the heap from descending internal indices and exchanges the root with each decreasing end. The trace includes the final self-swap of the root for a nonempty range. The shared control passed 12 fixed traces and rejected six variant-specific mutants.

Pinned Go 1.27.0 and Lean agreed on 6,653 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb167b8a5866163ff2df30fd1abb3105b0bdec34cb89e2d1448e7e009ba41530`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2303aa40c4ab7f8701ac69aa6784110c7b39aa5cb4e1acdaec60fd0ff42d4e06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `627999620c9ab53811e57cfe3ff0ef2059ea25d0bb3120f4b8ccc2bd56600d57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16072a38d159aec846371b5c7880a596a493aadcd9bc93ee4c27bce82454028c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `847e9be0338f24dc1c180ee221ac53acd1c06594f25c6cfea923bc28755fe2c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6298b28ce2c01bbc1255c9a4065f1a7c5c3333c49785529d95a71c96b554c4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `384d6efc6a6fdb82cb8f71d85977f489488fdfbf0b7b1ab75ac99c951a58b097`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a258ba8df61b197bb1f586e18b0b4be1ca620e8a4e1c55892cb80844c2d40bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b70a7074209de31d2007144555c973d61f621d23851c259c403f460f66fb38bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82bbbffcee59efbd4da09b4ed5d2c069e81d32a7e342977ce840b7cbadc97d4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab6ff899c074b88ed4d961555233f3c62fedf8c24e8434b45c99666c324b2cef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fc23db7fdda0b6bd4b84a24cc84bb5aa29bdd57e132c5f5b20dcb57b65e9e73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92d59b279eab5a3727884150e4c52fc35fe7b8e2aeace3abde7b92bd58ec2695`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6fe35cb57a6c2aab1eca600083a05f44f20df2b3715e1341a9c4af21a693c74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ea596ad69a2a5a464d3d05eb3dbdeec96fed1a5ada520ef3d19f2eab266d4f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a71d2f1b7185e9385970837d823accd4b95fd273204d004e0f028a25a63dc55d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b121e01a78d968b3f1bfb80ce7efd19ca902e151749452837bc412823b14c3f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deea71adcf1ce0891c0b98d45c8f247875845c755bc0604489026c2c7a9d3d45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbea29ee52d04934b25a1db3ed9db1b934c3343028850ff00004a3ebd87cb457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6fbcad9206f930226643810404f1b4d1f0e9442bc84ab753f96fe2881e56260`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3864dccc804d7189489500184b813ec6c72602e0bcab0bab1b26bc5be631dc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd7dc2819fce4e1e42a0e40a858df823fd9466aba2c7ab44382513449d72e809`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66bfbebd6c7135d3519604565b255432ad5b7548a847e075b41a95c9149feb5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be4ae2b19a4514424a8bed8778e57e8db09dd078d644d28204ff9647a35b5e44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aadd66d9dbbd5a735e4efbd9b294f466d2f0a494e4a930fa2b7a2e93f677e81`.

I checked the exact pinned Go 1.27.0 declaration, the Lean state model and the private native overlay. The helper builds a max heap, then swaps the root with each decreasing right endpoint and sifts. The last self-swap is observable even though skipping it would preserve the final array. The overlay records every Less and Swap callback and checks the final array against its independent oracle.

I ran `go run ./difftest/sort/local-sorts/review` on darwin/arm64. Twelve independent literal traces matched native Go and compiled Lean and rejected six variant-specific mutant traces. The author comparison passed 6,653 boundary cases and 60,000 samples with seeds 17, 2718 and 65537 for this declaration. [Reviewer control](../../../difftest/sort/local-sorts/review/main.go)

The scope covers valid half-open ranges, representable index arithmetic and indexed callbacks that return normally.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
