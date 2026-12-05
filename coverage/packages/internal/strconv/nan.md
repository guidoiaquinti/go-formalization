# Independent review of `internal/strconv.nan`

**Verdict: FAITHFUL**

Reviewed author commit `2606a78` against pinned Go 1.27.0. The default binary64 NaN word includes the low payload bit.

Pinned Go and Lean matched 2,880 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent cases rejected seven incorrect results. The check exercised the private Go functions through a same-package overlay, using noinline wrappers for the raw conversions.

Run the [reviewer control](../../../../difftest/internal/strconv/float-deps/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/strconv/float-deps/review`.

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Strconv/FloatDeps.lean) · [Comparison](../../../../difftest/internal/strconv/float-deps/check.go)

Evidence SHA-256: `d2df57dd43635846254f6b1596177792a36eddb9779946eeb18f8f8c3265cff6`

## Independent review, 2026-11-28

The control verifies the exact binary64 quiet NaN word, including its low payload bit. The differential compared 2,880 fixed and 60,000 sampled rows. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `2001d4c991586a0684e5f6b0e13a20de284fa6435205201916e997809d360e0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58d14aea747245008bfaf61fe92213948d82837c95df1b50d68281f1cae164c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26e8ab08a4fec45de95300bdbc2da4f6b096b7569a0770798b3cce8a41ef7dfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebbf42ccd447013b4eb89de34c5f7677ad3c8f5e97c85ec4bb78836171a31503`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85b181dc65d8c810b55f3fad77762ec8a8ea1cae9ce33fc89fca8dcbccd755af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03bfc44bdd5892dd452b7660a636ec6e0c8163c85cf71c7716e25161084de77f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb986f13857d24525cf67fa4a9a978824f49c29d51391ffe5d3af24c38855f6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `967cd462ba4e3907bc37fbfd8056d9e1c2f0213f08780b81d2cea001b19c06c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3bcb27f6e7d0a6e16fa818f3c65d5335e50cffaeca37ceb23b836bae3247849`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0418a71fe1ba7d3a483d518924511841461f196c6919e7b25efbc3f2720366f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bb1070602fb6a5dfd4f4379382bc250cea974a58fee65a896ee50b3f8f9f7b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a63e57bb600633405ed5bcb8be3f9c8e7f9abbfd1355ff197c911d5bebb9e90b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac0d4434e75a02a2727f4be07625cc0b3ac526fb9a7d90807567776291784b57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4564d281fba7a84e5ff9981cc7772031316720e05a71c422caea6dc62ec0828`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e005a8c783b54de09fbcc68f4a0941063bc904061b880225f913c28fbb82c533`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7453e737941e2cb12d476f09c5cfb19371f378ca892dbfabf836719b83e6546b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0d8cf987b68b13059f094ee5f0354096312eb75e9ea8f10ef2baaa39a2c6e41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ed8bc95789fbb55423815a0a5124810008ef61ba3d02888c1633e5d5ededea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e971ce7f0fa025d378d3d0fdf3faf838d5c555a40595614659add9b379c09188`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7cda8e6a81d08a7ae91e88e3249d7f9d9f046ab7c8e5d81b25ef9c00ec46b96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5529efd9b555f5bcbe108972571909ed3ed5494b495842b219cb7272156ee904`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c26c780fe4ffab02523340a8e75a4f0354bf12d6e55613669d9ba4e051d845c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15101e4a48ed1bc09138f765944110ddc69e6a50ab07611d23c5e30ff6242422`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
