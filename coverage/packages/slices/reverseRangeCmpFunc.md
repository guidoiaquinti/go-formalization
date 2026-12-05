# Independent review of `slices.reverseRangeCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/ReverseRange.lean) · [Comparison](../../../difftest/slices/reverse-range/check.go)

Evidence SHA-256: `74efddbe9f57482c8572b4f87b3f69a9d8b07dd8ae83dac2d3962632500b316d`

## Independent review, 2026-11-28

The comparator variant uses the same half-open swaps without calling its comparator. The shared control rejects an inclusive upper bound in both observed outputs and the native fixture checks the untouched backing. Differential samples used seeds 17, 2718 and 65537. The registered control passed with pinned Go 1.27.0 on darwin/arm64.

The previous digest was `aba055e613ddd9a09e50bc8df5cae2080fd5fb5b4933e36c9931822d02bd39f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b693b25f40e28b9b8a5173146d77500a0684d60d7accd73f6de54c14f34ae80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19646a4cbb25c048171b2b116ec5fead714d60dece90bb665f5e3a16f50cccc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `508cf2f2869a629c1d19bca47a14894c0d3ca9d9645d336a0dc1879e1711edd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c2b1aa90b2084999dacc310b5b1275379637177a48873665752b4c59f058444`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `822d16acd8b91e1f4b159e7b728bdc9a8de3b074c9d97be035a56e39c6a503a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f490825aec3106d2ae621a112b8e97a63533c7f3921e3476065858b291c3a6ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e21138549908e9c5132883058a86d099eff7d4ff3495bc71816c8f31c9574d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2685ca6bff684beaaf6a27e165eb8ca0a11622fb3afdd0adc21000270a4c520d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf2aedbd1cac504cde95429e67295d7760ccf6317a727f19c355bb7f44fa9626`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61787893f94e8e5647813015cb21afede3f67812cd51139fba46b5667a2e7dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6875b8699e381a735637edb07fc50df676c208dcd9d7874f27d9a7cf35e8c30e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b494e59151724b3a4fc61d28538dee4485dafe0b42a72b8800058000a2e106b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8730a9dd831973d7acd7e4cdfefc77f8dbb9ac8e7b6811465cfabf1cb16a376`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b148808424811a5de78de081c97ba428898592cddacb112c93c941dd20a7012f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e14f5ce52caa24b08d6265d2ca350c1bb26de7048f149fed013d9d9bb2092d5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abc4c424bb99f611cf63264868ce72fbc68d912cd2300f338494afb16396a4aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e97d931deca4f73b0b8f900c956540aa1304648fec2b0f1b0d5f09452c4bd543`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edce5ec5f8488c7b850b8c85fd1380223386ccf451c08c64e45d18004658d06f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d461c4a6ceed257f04bc29332e7abdb808cfab5efcd03c7f2d8bc862aafdf66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f95003948758a4e0a457d47876addc07fa8662622f1abc440d7b9f63c2ebd8ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f379e1aad304cf65352400a8e52b75f976518e5d148e37c7c3ed6996161ef93c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef9db6866d893d9321e5dacaf7a3430b9f10d8c59b6d06c938adf1151787eceb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bcb5791a86826ccab4e8c30848f06965d9e6827b923446f0ed8546cdda33b76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5e07dcc1036fa70db81f959de9d0b638a5c4278b9c849670f4efc1e5bca364c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9bf740994fd8a299e93ca2bd6284f272f06a2ba1eac65a289cf095d641c2aff`.

I reviewed evidence commit `33f8c9f` against the Go 1.27.0 implementation. The pinned loop swaps positions starting at `a` and `b - 1` and advances inward. For legal half-open ranges its swaps give precisely the reflected subrange in Lean. The prefix and suffix preserve every other cell, including spare backing cells. The optional backing representation preserves nil and nonnil empty slices. The comparator implementation has the same swaps and never evaluates its comparator. Lean proves the two modeled variants agree and that changing the comparator leaves the result unchanged.

My replay passed 574 boundary rows and 20,000 per seed 17, 2718, and 65537 against the pinned private Go declarations and Lean. Six independent literal fixtures also passed both, covering odd and even interior reversals, an exclusive endpoint with populated spare storage, singleton and empty ranges, nilness, and a panic-on-call comparator. Those fixtures distinguish inclusive endpoints and full-slice reversal. The registered scope covers legal bounds and sequential access, with native comparisons instantiated at `int`. [Independent control](../../../difftest/slices/reverse-range/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
