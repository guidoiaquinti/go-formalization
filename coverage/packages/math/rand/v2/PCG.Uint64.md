# Independent review of `math/rand/v2.PCG.Uint64`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/PCG.lean) · [Comparison](../../../../../difftest/math/rand/v2/pcg/check.go)

Evidence SHA-256: `458f0bbbb385d1e39009a81428c883ac3fbbef8dffdbe2539e481fa34feb5d6d`

## Independent review, 2026-11-28

Go advances one state then applies two XOR shifts and the pinned wrapping multiplications to produce the returned word. Lean proves the returned state transition and the differential checks the exact mixed output. Returning the advanced high word before mixing fails all seven controls. The comparison covers 8,450 boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `1f6cc9665b299573e494d596252531ca48208faae82ea615deb4a78b63633991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5ee1304b2eb0dda3831c2ffd154457085305ac80913984773e9a0fac602ab70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a13842f9a84d0bd095e9f25cd4d9f4316da74db49fc5df57bc3c42e049f6502`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1685e1c7b80b8f095a804563a85417920fbea1b6bc01060016d759200e9186e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92bca7de5687b5491f0f0e832fc67d6e125f047d85de5a23383588f6433d6007`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9585abfde2f24fda58a03842665016952297699f89acda56648e1c0ac6892f4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f09b8f0792795a494f0be804b45963d1b65d054944d3f83cc3d1b0957c5611b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93cdccff08aca2a860f9a1b4adb2c6357dd696191b33e8920752c37bb05f179e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3431ade257992baec6dd37dc3abcd1fbf818eddc172a0327b1d47e2594734bf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdc07de83f156045c8435b2f4ecf6a9ca48e0b1ccdc9ed430a1c8b4146c46c6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6343b35842f7191752b16b05c0a2199940540db9849534af6597e37d6d7ff056`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4763accef4a39873da9307d757a5e259fe6821fec578595680d40a532371018`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a6dd880b7b3b2eedb1642ae969b2054652e1ece74bacac09a7c4d982073e361`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `098f5f1ae59e0df7487c70772b1d00cd6546df3ad27baa678629af48f69b6bd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57ff61b4291b383d8b9bf147cdd14e29e80aab76018e836e5e1cd6873cd12f99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec420c746a50147b4202bc8f0db4e0d34aa3634e4ceb1b18a4c15b56f3291edb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05206130c04f654f4b1d6e19d1fe19bb5da80da3925c764b10e627e59f9f8dfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c87d14482c5603ea1488efec75cb280a75ed59a2925bef4de2c7c1059f5a5ffb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23f684d0e75554edbebcdf592af6496e31ed2439d3bb575f374f3c6fe25ae4e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f4977cc50087cc1f6a22b61c1d92b945b90431c7d631bbed50cc5d01ae4346d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53bb09042b43746924eced6dadd2240fbfa08ee4c7ed16c4fda5070c1c8c97d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d0e347b9b9c39651759661e21559d3698110f33fcdca68e38b325bb679cca91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a84efb015be0c9ef832b86d41b2475d0f672ea4e0097ebaecce52601940c60e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a487c8f3bdbf157a09c5eb1013bb244c49a466585c00919c0591a2fdce6cc09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f992fde94c0df1197e5a19f36513111252cec97dd3b7f75e1b60c1d2db9d46a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88bb65e9036a1c724ccfe3b43851a7ce1412c95e4ae63a0eac242f29d1e3b193`.

Two successive outputs use each newly advanced state. The independent full integer state and arithmetic form of the DXSM output mixer match both outputs and the exact final receiver state. The pinned replay passed all 68,450 author fixtures, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/PCG.lean) · [Comparison](../../../../difftest/math/rand/v2/pcg/check.go)

Seven independent native and Lean cases passed, including a deliberate low-limb carry, exact capacity transitions, and valid and malformed wire encodings. Exact allocator capacity is outside the append claim. [Reviewer control](../../../../difftest/math/rand/v2/pcg/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
