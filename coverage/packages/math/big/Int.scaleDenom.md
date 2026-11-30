# Independent review of `math/big.Int.scaleDenom`

**Verdict: FAITHFUL**

Scaling retains the numerator sign field including a zero magnitude, and an empty multiplier leaves the numerator magnitude intact. Clearing the sign changes four fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 4,096 fixed plus 60,000 sampled cases using seeds 17, 2718 and 65537. All four registered theorem pairs passed the scoped Lean kernel audit. Five independent literal fixtures passed against pinned Go and Lean. Native exercised disjoint destination and destination aliasing either operand on both multiplication helpers. The restored executable passed after the fault checks.

Scope is normalized magnitude storage and independently supplied sign fields, including unreduced rational values and empty magnitudes. Distinct objects whose raw slices overlap and allocation behavior are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-internals/review
```
Evidence SHA-256: `1ed0b338dd542f999d86d21ab51884cc88be66ffb9137af2cea7ba12d028ebfa`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `af95b5f009e314d4bd8c78214ee3d34a6e251d93c78ac22ce452855becf57ea9`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `eafc82fcf1cb019238dc07f5b095ccdc0199dca50947621ecd5144c707a9b12b`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c538eb5463b5084cc4df141b9ea49148a83532829a5905f9afc34174669852cc`.

I independently replayed 4,096 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `6c8869a32914c9aa07c62d1c8b13558fe26cc4fbe4d4140a63cad89ff45567f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bbf5c49698a54a7fef83071722ea683fe7935ebbb3be7b4c394a428179aa6ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b63f6d111a22d00d54096ec36ee561109af224f21bd06cebcfb7e1ac6ab2084d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07e34b1cb877736dff62c8d3634fcd5627cc4171767ce82044ec8f0e0304a3b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6341f9603c75575899055f7cb965b076ee272b4cbc22fc2c3d972258e0edad90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2485da83b976e6d197d0b0562a6eb6be533359f4d1e546c7aebd675fc83919d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55c5ce3ed08d7d827e7feb882abe73df2c1dab484bcc34e26bafed21b4c7650c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0539fa5fb33de41f43b3ac9c75d903e2424bab051eb6ad4c52d4e02ebeef000`.
