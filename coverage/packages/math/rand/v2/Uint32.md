# Independent review of `math/rand/v2.Uint32`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-word/check.go)

Evidence SHA-256: `da0e1936f011f459fbbc2d4d76378e8c4593ea63901987a93b135c53bb37e852`

## Independent review, 2026-11-28

The Go package function delegates to the installed global Rand and therefore selects the high 32 bits exactly once. Lean proves direct delegation. The native overlay installs a scripted source and observes callback failures and draw count as well as the returned value. Selecting the low 32 source bits fails 64 of 68 controls.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The comparison checked 1,152 boundaries and 60,000 samples. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `45262e97d89da7db0d8bf7a22ed64b0cd2556a5aec39838de3ed82676e0ba5a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5330a329231b3573c1d6117f20af3d828742a50e60612fee8904c593d1959cfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4edfa30443320d42b1af898b7eb8bb48bffe2f0a98f10fbb38812f6c0b2e0cd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `969502df98d5593e7a11e9118d5121cb8e1bcba2d3fbd8023b291796efd812a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9222f56d0b383f7c5ca8b31764014261b99885827a905ee47d0119ab05bac1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1576737250c8e6f599d804a61dd266f4e757fb01dbc05b24e1a5fa521189bd8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `770181d39954794a7b9db76e564dab7831b6bc29842901c2fdd08af2d3541f61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eb5492a29530027d6a13d2ae6fef6c79078dd2b0e50cd550c202b38a250a8c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `698b27a5245ead76e09510688bd6ebfbb4e6219bbffde640c237991c2b5b18ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35b0d8cd4f95b37ac46ee47b999e9a4cc556239736afc8ad206ede5efa6f6d92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bc1599b0c82cfa8b19ee2d4df1abd7b6ff507ffd9d4ff1a8025db3e6903c133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35afe3646a58e0f699fe662b093de7a273e185c9fba49a1d7c34270e1ac18292`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c6ea9a848f6653df0d0790037a7e5fc89c3f332e5879ff82cf1390b7c50e1a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f396cc8ce1846bc66127f77b57687ce997c26167e66c449364dfa380965683b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9c23fd739510749b893d8df515f8a011034f57b31e121e2b77e66d8189a0289`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31113b5d838c936c0a35b174ff0882c65c4bd389c58a5aba41777823537b2235`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa2cf11b525116efb222a1f93a0be599529c9d190f7879e270a0212c64f2bfd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b723a65f4b265b97f8fbab84261cffdbb459b18078ab98b6dd94648e7678ac03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db621622da38c97133f609e5797d86ff957cbc33e3167cafaf02fe118f2f0f1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a184f876bc0307db9e1368873b9d7e954164318e3b1fb97e0e571116a91b725`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc7529152783cc0aa72e562be5987069cbde720656a2f4cf773773096dcf7927`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dbe0bc2d08ace5f82b1a8e992c12236d83377ecf6bd0dd19af5fec44ffc9cea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cdfc7752683fae60850cc2f631f5264c17749fd32d16b1807ffe904c6fd1c1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da1025ba973c2bb19d5d885f44541e2330ad1f855061b110091becb8c389afca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9ffada3eb096efdea2e3aa318efdc3efaedbd09874ebd18708a30f55e63073b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edd962ee414fbdcf2225de118f85bc4f1e00918e63842eb4b6d679894cacc394`.

Selects bits 32 through 63. Choosing the low interval failed 64 one-hot inputs. Direct native calls with a temporary serial test source verified one draw, exact source panic identity, and a nil source failure before drawing. The overlay restores the global source after the observation. All 61,152 author cases and 68 independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../difftest/math/rand/v2/global-word/check.go)

The review checks the delegated result and source effects on native 64-bit Go. Runtime generator output, concurrent mutation of the global source, and native 32-bit verification are outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
