# Independent review of `math/big.fmtE`

**Verdict: FAITHFUL**

Scientific output uses the stored nonempty exponent minus one, with at least two exponent digits and the supplied e or E marker. An empty mantissa ignores the stale exponent. Using the stored exponent directly changes five fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the decimal oracle on 4,860 fixed and 60,000 generated cases using seeds 17, 2718 and 65537. Both registered theorem pairs passed the scoped Lean kernel audit. Six independent literal cases checked exact Go and Lean bytes, including raw prefixes, marker case, large exponents, stale empty metadata, and nonpositive fractional precision. The restored executable passed after the injected faults.

Scope is normalized decimal digit storage, the recorded exponent and precision ranges, and visible output bytes. Buffer identity and unbounded precision are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-fmt-decimal/review
```
Evidence SHA-256: `ba722ea1b6bdd1542c30b0f1375b30cfb4e376ecb431fbf05a04f98710970530`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0c85934b9b49509838c1f47e57688f596f93a6703f01d8830fa9906011bb472e`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0c5bb1c876d985a6ab3e38328b54507168a8718f1c3dac53d89f704c52614710`.

I independently replayed 4,860 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `8dc7fac0acdb8a5016561870cedde9716bdcbcebb605613123f30f69f92cc22b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bced380c36ea60df3f94f745f77da865a69b0febab08b90bc789c37d435c36c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15ad89c3ce52ee117102c3a33fbf19b75477bb73f27648eeca22c1a194f0c4b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7266936f666ceaca6847551318523c6dd3f9715d12dd0f076f9fd2db164f220`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6d93366b4e6410e9dce58a2aaec7eb0624ff0b432b0e6ddf957ec460c2d3ce8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35cb818714668d0d5c59c15007356d1a1998cd92fab0a04df7a23194af01b55a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `137729f2c4f410a80f386a8b6eb1d48ab11dad4a543c068a1408363b7acdccdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06915a1c1b07c3de241db649519e54ce463bbc7a6fb226f4731630909aaba4f7`.
