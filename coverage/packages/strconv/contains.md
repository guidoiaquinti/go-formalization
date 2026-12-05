# Independent review of `strconv.contains`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Strconv/ByteSearch.lean) · [Comparison](../../../difftest/strconv/byte-search/check.go)

Evidence SHA-256: `bec1e62180c05bd19ea13024a619aa38b7ecc9e47af99f6c521499cd1c8127dd`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a2ed92ad18df22b31613687e3504669232f63cd433a86c2b7bf0e3dd4c92b208`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8b40b65c3f150f86af840df00fde92f8aac3b7aa4e5d4dbf7bf5633532aa3324`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `23282f15aa272b10b860db25109a0bd3d7a636e1b37a8d2fbb94db8c8cadef77`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0f11ddaea56d90bfb16ed20f6d3356a409be94168865d482bdd98f68bba67054`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `18ae58d0096798fa9b0be501c8102f4fcf0eb523acf9c355d4e7280e0d1b54a9`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `999b8ecd7eaa64b11857950da25b1516436149fd5b8fd327e3b5b305a39691ad`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `5dd56258babb710b4d67d2704b1af0af01d071b9902e8364c7d94585442f53fa`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7d8ad4869c5f6d55f22822e86041912e881769b15c0ecd9d98a87b0e6f1cecef`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `6258e042702ce53a3c2d7a9af6061a70074676da9832c4a25451b465f3999ef1`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `bf3480c2aeefefb0748dddaf7de9151d4445eeacf24c93ceff4d0ebc29027e86`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c92d9b60e3e3b174dfa4798158ab82e504fb305a6ae23e6037109d1164154f38`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `fe726dc7f4fc8c9c8dea0b6462a360635d038a5ef07f6b4ece7ea81d4c999e83`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `ac3cdf9cc1f08270b057225b6638e7b7478b6f81b6581122320c1e215e8a7968`.

Pinned Go calls index and tests whether its result is nonnegative. The Lean proof reduces this to membership in the original byte list. The reviewer control rejected substituting a strictly positive index on two cases with a match at zero.

The direct native overlay and compiled Lean matched the oracle on 858 boundary cases and 60,000 samples with seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All six reviewer fixtures passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/strconv/byte-search/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
