# Independent review of `internal/bytealg.MakeNoZero`

**Verdict: HOLLOW**

The registered theorems establish nonnil empty geometry at zero, negative-length rejection, and one rounding example at nine bytes. A general theorem must establish nonnil successful geometry and pinned class rounding throughout the small-length domain and rejection of positive lengths above the pinned runtime bound.

The registered comparison and reviewer control passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The verdict records a theorem-coverage gap in the current evidence.

Evidence SHA-256: `fc8e03fadff8ac67e1f2590ce0d7aa074ba05d4de0f93f555bf6b3a911b4ec30`

## Previous review history

Previous verdict was FAITHFUL.

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/RuntimeMemory.lean) · [Comparison](../../../../difftest/internal/bytealg/runtime-memory/check.go)

Previous evidence digest `bf10b871a5473b7a1237bf1a36b15d3a1bb99bf2812a69764d3f5841fc0a934f`.

## Independent review, 2026-11-28

The linked Go body checks unsigned length against maxAlloc before obtaining a no-pointer rounded allocation and slicing it to the requested length. Lean's modeled scope is geometry through 512 bytes and invalid lengths. It proves empty nonnil geometry, negative rejection and the nine-to-sixteen rounding witness. The direct overlay observes len, cap and nilness and initializes the allocation before checking its storage. The native comparison checks 5,125 boundaries and 60,000 cases. Returning exact requested capacity fails four control cases.

The normalized package replay passed eight differential drivers and eight reviewer controls with Go 1.27.0 on darwin/arm64. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `c86a56993a7574d47264c38e85d87e525d5f3b1ea89808333ad49e7d500ce3f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b388bedb9d9efc2345b1072b86e4d02b39fd178355482cd016c981d914c90134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `942ea44b6455d1bf2021be343b139b67654e7d99d12ba077d5e5eb9543aad04d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff6e9d3c492aaaee535c73f3e66bb73b94ad541511bec2c8d21e104f77ca1a33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd9a23e70a84ebd843509174958f8bd99fa870f573a2c75c4c5c5dce883bb939`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aff442facc2fe4b0903a4c70349e3f7d2583481a62b30bd26e6d2d595315c251`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05650ab29da3c1c1469985dac8013e14e916a116f45de8ba91b6a97ae0ead24e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf8afc4eb6247b83f18f92f376742a41d66b8869cce7531f4934bec0c41f0848`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `602ece8ce71b144cdba1ad9bc1ccd9139ffd95eac09866f57e0f6d77e2537ebe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60fa77c06777942fb133ee1a51559b31e631267aeceadabc06edb447a88bdcb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ce20ef3de867436de0232f2a0ac69cd6c3d3cf412c06b5cda9d861f86d7b8d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90abf5a4e9ffd797a86b27a5a6f854525067c3f4f2590bb1e110be494bbbcf1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d0b7821a7f5d58024ff10fe512f8a52198c00f5d5362eb18b664010cbe29685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0c346b01ed31a5e451b0e7fa607d4a267cfeb9c678799229ef633d83dc834f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46db1fc99e0219702c73a1a140d4599dbd49a833b2242131d815217acff25ddb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3565c38a15657d25798f3fdc0ebfcfa812a0e84a402e98c3a9d21508dc33370a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97de403bc0dc3d387d0285b217340fa0cb44fbd7da4c51f602705b94ec974103`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a07a9a10b1c02ea95aa830a8c184b8c8970b811f3d55cc1ae1cd0f1dbbeed78d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65941577410b2bfaca615fa5c5086e7abd44cae135f43eb62e31f440b0ae6ce8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd1db674dbadbbe70a3bf78d532c3d980a76b765c192017e5bdba45597c42737`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddf5384901da0ea517c694195b269cb652b83f86243a9c19f3fb6d22226eb2cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `902eab4611c54cfdf0773cdffc3b1dc1cb083d9770bcfbd6ac412da77b854eb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d99aa376088d249e325d79d9d519f790967aa22ba07c803cec229badae04dc16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a78b91f04767d847bf2e1179f046960f40d2d5d5eaade620f028c89c8ab1a676`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abfc42b6d545b8f2122192db48c3a682ebe7f5f9367c947f154afc99690b51c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c53220baf6b63763f6bfd4676eee429c5de10711217cf4fa16052952949761d9`.

Go 1.27.0 links the declaration to `runtime.bytealg_MakeNoZero`. The implementation checks the length after unsigned conversion, rounds small valid requests to the pinned allocator classes and reslices to the requested length. The zero allocation produces a nonnil empty slice. The Lean model represents that geometry and the explicit length failure. The runtime threshold is parameterized in the model. Native tests use the ordinary local 64-bit allocation profile and only request successful small allocations or values known to exceed the length bound.

The author tested 5,125 boundary cases and 60,000 samples using seeds 17, 2718 and 65537. Nine independent native and Lean fixtures check nilness at zero, length and capacity at allocator boundaries, and negative and maximum machine-int panic cases. Replacing rounded capacity with exact length fails four controls. The native bridge writes each capacity byte before inspecting its value.

Initial contents, resource-dependent failures and other successful allocation sizes remain outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
