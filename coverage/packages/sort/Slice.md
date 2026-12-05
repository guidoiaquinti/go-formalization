# Independent review of `sort.Slice`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/SortEntrypoints.lean) · [Comparison](../../../difftest/sort/sort-entrypoints/check.go)

Evidence SHA-256: `e598fe8d135b92535a488c94b29b734d27821ba9c6f19e8108459db53fea2ddc`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `32895f4292dcf18bd548936d026de70d84e02e38daab6d77e6090a8715693491`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `127cc3d10c83b560918d882c18e6bc73d572a65100befe0a5ac009ab9fa0af84`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cac65b2e40be237afeac677bced2dce5ffabdbc8d620e96c74b60320f6776524`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5014d99deb8a338421015494c697a24f988cf9e93fd1577f1b146379aee0129b`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6789179a6a69aabe39932c3a745c4a2799654cbdd2ed663efebf2d081a7821d7`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9dc85c1bc659abb8c1adce371aab549f9c9fd3a42ee2a12b40c683a52e559a0d`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d843fae5754da538be22434e74cf5fc679c3bd91a5d537044051f3d1f89e3b67`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9bab898d168a7b0ea8aa4439d50ff59568ff14fab50b88d559ce691eca6b624f`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `495b36024c902995a256a908f12158c6acf2fa0e92c0f90218a65654fc6302f9`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `af4d98c741c7c386815c42232ad01e119797508f20f2935d7d69a95085e7c65b`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `5b1579874d68bfbc1a638e8de8369d57e6bf2f0c834de4c324b283117dd54bba`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `402b299db385b4dfd7c5e4ab64047b1a2a2d7d4076d3da936fd487050bcaf36c`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `cd683b0ba0e34b5cc6e306107c8b461793f430bc3d9f5921953ab69d62e3b143`.

Go creates the reflected swapper before dispatching to pdqsort. In the scoped integer cases the model preserves the exact less-call order and records non-slice rejection and nil comparator failure.

Pinned Go 1.27.0 and Lean matched on 57 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. The shared control matched ten independent observations and rejected three mutant outcomes.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd0f246c79b9f143b92b9d9c988a21605ca4e63d63c3fee6de628531f9df155a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1805bda75c5f4b2ff57fa29c55534e749ab25479a41efd657d76414b89d47e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `086882ab2344839b057a5ca33ca579588670b4f26d71417e01ee85817dee359c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92232b896b9dfaaa403d8e8e343e24ef9fe688870f7c75246630ca2e37bcb5a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c45343a8f96234b5dd317f9858d59cc589863fe8646a87c2f97326a34e5eb642`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `203eb394afa1cb7da137e6019d0438fd56eb6f836839eff0371f425bc789c12e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef8e9050374ea956483545b5f6477a654fd9b4dc63c9f1a1afe129b47798b7e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `739ce3b1093bf86aa6cf6fbf62a08fbaa25d63b2012fb98fda6d0722e2654cf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ff7c858f50af5ac708c5490c94cefd7ed21cda1b709b3f458781def14a05868`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1af64653b96433fb7e8f8f788cbf031779d09855cf663af7301e0ffa6258014`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d16dfd61e0e6c8c0cb1489c700c08bf206f0950f8982a9a93d03d506dde20805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00d26731c6bddb6267fb8f12b1895e5572a2f1af3d62536ee14dca90e1ad6a74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e8606df5a5664b36b14e929f4a5850eb31102ae9861355755d825b91b51005d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85832bcb4efe8b73775530d9808907dac2b40e483f028f85adc7fb35b227fff0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6b33efad975e1c42eaec4bc9c98b602e0f2c3fe9394552146a3edc70a21a6ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ecc27dc1a3f61505dc88d253137a0c229df4162315f50f48407559c5ca5586a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82d835841177a5c3776523cc8e674f73c0e504cf8132bda86bcf3251274ebbc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c995db38769c25899e56edfaaed0958ec879ef0fa1eb69bf924052c12926f6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffaf60b8ff3ea0b283d8502a901dbc8c4f615a187adcceee5fe79e53f67e17fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `533863e3207811f5f2510072d9767243ba050551136362260976ebe8a7f3c5de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f316faaa6a653d8132e3f510e727caeef4ea0ea3ae987c4a3a0006f088e8fb36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14a54efc38d1bab2f25b7ea5e95b1795b243b84b7b6001239b1e094576868f1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a08cbf90e1cb448784a9cb144fcd2c3f46802b4529f496bbd52dda6fe3874de5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a2967071a66316af51cd9dd64e54363e821201c5e8c2cdde59d74743062797a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cfdb486335d02393df18dcd9aaa01b9d1f884b831e1dd67aea66b17e43097d9`.

I checked the pinned Go 1.27.0 public entry point and corresponding Lean model. Obtains the reflected swapper before sorting. A nil interface or nonslice panics during reflection, and a nil comparison function only panics if reached. A singleton never calls Less. The native comparisons invoke the exported declarations directly and separately compare the resulting values to an independently sorted copy.

I ran `go run ./difftest/sort/sort-entrypoints/review` on darwin/arm64. Ten literal observations matched pinned Go and compiled Lean. Recomputing Len, skipping IntSlice mutation, and calling a nil Less on a singleton were rejected. The author comparison for this declaration passed 57 boundaries and 60,000 seeded cases (17, 2718 and 65537). [Reviewer control](../../../difftest/sort/sort-entrypoints/review/main.go)

The tested outputs use signed integer storage and reflected integer slice types. General callback effects and arbitrary element layouts are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
