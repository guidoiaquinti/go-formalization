# Independent review of `strconv.index`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Strconv/ByteSearch.lean) · [Comparison](../../../difftest/strconv/byte-search/check.go)

Evidence SHA-256: `69e60a2952fe8a5c247b025c182944262cdf7c5f89c05427207cfe3115ad87c4`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `094d402fce33eab83ca9ce92f749b5706238238aca8d8675440b6421df35ccfd`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cab621593896dca478cc00e21367cd58753c1446683b0795df009c22c2847b09`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `99ca589360911536fc8173c21a140dbec22c92ee0be504a689d33cc2e1374e9d`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b302d957feae55c4174a133c479e0d61ed2c90abdbc44fd19f80b82946059f42`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3423eea53852196519f1ae61f056d5ec7ae86c83fa288713a055dd9d4a1a005c`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `12903aac4b43ff1d6b33c67bb914893d0bac1a3a3fb2ec4787149aef2048b4fc`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `391cd3b120ae13dd4a4e45c7388b44d165f2c326727a75801cf6eacae4336c1a`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d37b87b97f922faeb1c07419a554b2075c53cf55357bd044eecacfe9819c1b5e`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `56ada4badf630aa981d7e072f4db3dcab0e2d08589bfac979f98e231c5456595`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c8fb3b1016dc8ea53c7668dfec3137e5998722a58c64326fc0552702561d79ba`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c0bb70a9fd29e85f7729bf40b95d5c859e645b167ccfe17f8b26ef8507c1991e`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `f23678ecf96ae5c947506e08bfd205a18279c46540d0099b1eccf08132fef53c`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `846f234d0e6d9832195a71f46b5c3bfa48d3e8d05105a74ec60a167abb9f2420`.

Pinned Go delegates to the configured native bytealg.IndexByteString implementation. The Lean wrapper reuses the byte search model and proves the first matching index characterization and absence. A separate bytewise oracle checks the same result on raw strings, including malformed UTF-8. The last-index mutant failed two fixed cases with repeated matches.

The direct native overlay and compiled Lean matched the oracle on 858 boundary cases and 60,000 samples with seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All six reviewer fixtures passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/strconv/byte-search/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
