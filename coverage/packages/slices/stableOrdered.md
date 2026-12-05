# Independent review of `slices.stableOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Stable.lean) · [Comparison](../../../difftest/slices/stable/check.go)

Evidence SHA-256: `04bdf7df20a61df06c86fdcf2c8ddc53b3060c92014c024e6b46429b38c1c911`

## Independent review, 2026-11-28

The source runs insertion sorts and then merge passes over the requested prefix. The ordered control distinguishes sorting the full backing, which moves the sentinel from outside the prefix. Differential samples used seeds 17, 2718 and 65537. The registered control passed with pinned Go 1.27.0 on darwin/arm64.

The previous digest was `a679fc2a18b86d8b32b3753a2a82d489a17b2868e226d8d60c941850fe397faf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b9147d045e0abd904c13e0d8ed7c74d7ca4e82bc00eaf127fe8b88a328120c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7eb4f5919cd11a5b18aab96be16f8e4e36107a7503d4d131ad3aa993ba3a060`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04a3e33e32402341d78e94353d8843a26b7b6d8edce5019b5abb57ac604436a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c111bd72777e7a82c72bdea1d0868c4d227b16abc9f9892b55e0f9bf54ff89f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbba6a4e6a44e4fd7532e23f707b51072c871fce41c95ab9dea91983c7863547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cb4aa9d8b5117609e12f55839af45ff6753be2a6acbe4511d9ad7eba87a7bda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd331458f49b9d4d18d0e0511663e74a3df6121608fc36c1a945bd73c13f261f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa0803632d80f290697acac09ad9e3414c89bee5b62efeb6bb672e7c841c6fba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `607acf1684a5414900b20858ece320b26f43cd8d7383c26ac06ca1dee4cdf941`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7032dbdc6bf8a4c2556f073280140da7f650bcd36afad0739818ac1887cb9717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72ddbbd461438b578e35c7148faaab945921052ca339209fab54f740e2c9045a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d916b2fca1f04ba074b2fa00ac0c296bded0a44e33fb2a208bb10e5d4dba1be0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e61409a852a7bc3023002eedcc8cc0e23e9e471af5077453acf7674f1a1bf2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4508aad44c14e61bbfe8a85c377998a80b24b4e4540a7c3f90c2777aacd94aa1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efdb2b9be2d3d631e6525a25bb69bfb4a424cf12874eacff468d8e06fac2638d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `125993f8546633f85c8bdac37f5b6b71fd59ca12889218e2fb9df361cf0f9a55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fee540180018f1759154b0a0369896b0d39a04e557a9ed7ac16b449868545513`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `953bfa0dc0b599789f9e48eb00dfae66e0819d1b3249bce1033faeeb45e4f37f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `125babaddbae60265b801ac9023ab5c046e25001fdab1036103c12397b3c4115`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4824de9de1fea12fead44ae375c157d769759da35f233fffaa810bce1b05b3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `449e30fab5bf9a1c7a1fbd30dc9879d3724b2956b4a3c8a45140c6dafb103b41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50e2d619190827c9063495df9d20eb0617586d8232b650f101d1af942890a5e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea3179abdf12dbf00af86771c293f95a1bf86bebf58a0599c6ca8faea3ee8f0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a13bfdec598e8c7a04c435460b1c4c60d0c70baeea623cea136757a7bbd5985`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a642256fa317d820e78340d1648cba84d5227c763737049ec9e7b2bf1483725`.

The ordered helper sorted the reported prefix using the original signed values. A suffix sentinel remained unchanged, and fixed replay distinguished natural numeric comparison from grouping by the tag key. All 62,162 author cases for this declaration matched pinned native Go and Lean, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Slices/Stable.lean) · [Comparison](../../../difftest/slices/stable/check.go)

Six paired native and Lean controls rejected six altered outcomes for stability, prior mutations on panic and nil callback timing. The registered scope uses valid bounded ranges and signed values with comparison-invisible tags for stable identity tests. Arbitrary callback side effects are outside scope. [Reviewer control](../../../difftest/slices/stable/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
