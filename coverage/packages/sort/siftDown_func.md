# Independent review of `sort.siftDown_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/LocalSorts.lean) · [Comparison](../../../difftest/sort/local-sorts/check.go)

Evidence SHA-256: `3cce0d58a910e0f73bf9feadb69c493de9cb70dc84584e070ed19d37c1f6ba48`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1edf6b882777894dd81beb5df0e041d87bf14ae4e3c54eb6a536adce28a0affd`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bbf5958393dae4098c9aa3465a2894da09eae7c3829abc06017c2ce434adf124`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `331ccfb8872a1f22697b19d3506e0105c1f430b57a76df2d85de9e365336c95f`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b467099779308c85777838903c51b8b0a2e6862c931ea9a3830ab86022531f72`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `914e47ff3fb80a91fb13d33fb26206e3f1c6666735aa2050d905ffd22412d349`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3badfb24b5b7c26f50589c65dae36df36a5992ec2e42d256f9ad8d168ec2b61f`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `15534f87f7569a540944d29278cdd48a3b1724360556648134518e7e62fdfa9b`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b6fbdfcac52142956ce8ab57a3719996b2c1ba8b862d0da015fa9362d7e414a5`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `c5045de6cb6b2d8076500edd8a0439ff09202fe6a00a265b06b65c206afe7ff9`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `adec887a4dc8b32afb01bbd38eb56d0265ebb525711713537842bf10bd4bd609`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `39695f2420a0da8e7ff6e5b3e49a4a0fe3588954427a500b2cf7ce1f95ab7661`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `304dab01de84207aa4e7951db138b8f09d3387ec58137a6d6e6427daaff6a26e`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `bd333722ab9a977826ecc8c10068c0df5468184e3a3963a0ae639664fa2f3da4`.

The source chooses the right child only for a strict larger value, then swaps downward only if the root is smaller. The model tests the same child geometry and retains the exact callbacks, including offset indices. The shared control passed 12 fixed traces and rejected six variant-specific mutants.

Pinned Go 1.27.0 and Lean agreed on 17,087 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc666be8dff17f2e68da90b6719b30c5751d62d6f6722fee814bc93158a04a2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7404b5ccedf07d1294d53c18020e7835517e51939732c32272748e8ef419da5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c2f4f733e87862b70a17b8001864514c3ffec20031735b9927c3f0db42337da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `135dc4dccb872079d4af9bb7a6bd5020522f99f736ce69b6bb21ea878d528fb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4acb75d04009c9f3811607e6c29fb649b1659173f30e4abe981615541741bead`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff41015feec3c748ec94ed9bd078b81b71172d8728ac148157ce068729511d55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd765f7a58039a45af02a948f133fde7ea412cd8f36bceae86613b844ea7fec7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `557cee769bf5a18cbae1e72b286efb69d7bf21c19aca1ed218e81bbb746797b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23c87900971f96679218691641cf1ab7333696e63a5a5a42014c26aab9f90120`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93a0be8824509a03d2486b1e370d06b2a29b14cc2f6294a1135e0adc20842379`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72c265c7e05f161340e690ec6fe4f1d4f0bcd5e4336f9e70a3b677841c934d40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b67b91d852910576cb87ecd82f273ea25f65c2690e08198e356cab40185e2ca8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `458a24319c0e0f3f4a7543e69e2eed214c243ecedace9106ab2b6009d1d8e28a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b5dee455df50ea05dbe2368b61157b2d985470394708736abd09a772a9cfbb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `479c5bdba9f94d5911cd269b14a4cc6bd8ba19a989b03d21e2380d69878683f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0941989394712c27e644a779c39c40428ab0ce398fec0234eb5d776d58af3e8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f653d0636e06566a83aec1393440e73116cf586460f60a7d9e63718b6de3b24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7488ba0e41446d6403f4aaeae4de2565abf895d6984d3e9d84006afdb88875f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2290c7279d0e2a77455ae1f67c1f5c7396b3ec4da19cbf99a1e7dcd48741858`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7281561112c7b0f4b318d7dd34c3abd4781ea53458da8b2ac9084a55b6df0ebe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c13c51710623339d4c6a12486bb2721e4fb775e2ef9c99d65df929ecc4046fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e01b1191b02732057f8680dd0e27063807e5e971f996ccb0b294e58e3c7ffb39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea9a6c5f2e07086d441746b432bf28244475bca94f7c162af33dbcff08e680a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b807e7fa9af5ac92505531ae704966e1585b466a8d0126ffb41d7b1a869741b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a02d8421ccb335e24a7be16d00edd65b23d68aa92a90b2e7b131d904b540db12`.

I checked the exact pinned Go 1.27.0 declaration, the Lean state model and the private native overlay. The helper chooses the larger child, retaining the left child on ties, then compares the root with that child. The independent offset fixture records exact comparison arguments and rejects a right-child tie preference. The overlay records every Less and Swap callback and checks the final array against its independent oracle.

I ran `go run ./difftest/sort/local-sorts/review` on darwin/arm64. Twelve independent literal traces matched native Go and compiled Lean and rejected six variant-specific mutant traces. The author comparison passed 17,087 boundary cases and 60,000 samples with seeds 17, 2718 and 65537 for this declaration. [Reviewer control](../../../difftest/sort/local-sorts/review/main.go)

The scope covers valid half-open ranges, representable index arithmetic and indexed callbacks that return normally.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
