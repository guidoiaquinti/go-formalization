# Independent review of `slices.Sort`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/PublicSort.lean) · [Comparison](../../../difftest/slices/public-sort/check.go)

Evidence SHA-256: `928180b1fd1eaaf700cbe7d267d2d1879ae26d8ff3fb829208b78c3058feab2e`

## Independent review, 2026-11-28

The native Go float fixture captures exact positions of distinct NaN encodings and signed zeros. The new control executes a raw floating-point comparator that treats NaNs as equal to every value and rejects its different result. Differential samples used seeds 17, 2718 and 65537. The registered control passed with pinned Go 1.27.0 on darwin/arm64.

The previous digest was `fdb64be94b7afe194f162903215a1bb91b2a7704669fb1e29d67077c896709e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a83ac4b19d19c5253440d0e35f6f25b0fb99a170cb69d30e7f2e2cdab5ef68eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa4a9ea985703e6f8822a9daec1fba353bacbccf94eedc22319a0aeb64bd02a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee22ad0778d759377ef028bddfc88af68909c5eb1211c97d98efebbb36fdf46f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c2ee95828ea33a551750f6c391878c21c9728c2bc62aeaaacccf675a763d9be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b2b7d94e1c319e5de169c35ab13de7bf456917f55338fc6eef75a2c3c386da5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f4ad9ba45539399a68f72faad150e3dd4b282eb42aa067c9672672edf2c78d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec910a02be3699242d1ed1c34234dafe0936f51fe651d4f6eb7c0353dbda8f90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12d5b5947461230dff68498545193cfe4636eb44e654180235c7d72000fff93a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ffe52a1cacfc5d53f5402c17edab9a1901610701a86f0b4f2debdbe8412a56c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce6b24d47c27a33fac1827dd5818b77551f7ca2ff8979bd22f862e1ba4eb38a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a1eb4ecbd41a8d4006cdc738f9b07b28f4b4ed27826f79856c06c5da840957c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `718cbb783de369566db61dc5b020ce593869c2cec5ffa042a917ed6fa59acfc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `152bd917033059667ea058e73a73297f8c83e687fa889fe87d3c7d2c4f04f36b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fe29853f875ede787883d13455075a4a46cd55414fce356595d8f67aba2234d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `968f4fc7d4c2baa3fc2e39d7b9264624a14197d68d72278351822b067b5207be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c551b89fb08aa725fb3d09884c17f21db6cf46aa470f11b83d39b92589b7b4c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1746368e361e0d7c35e3ca4314fe4c0e9bacf94f9eae99f238fc1acac0712377`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0988b61fb1c530c57f5d9f9e510097e24687c338ce59b6b9b0b020b4e4f8a16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `275fd8a40a6cdb7e20a55736c86e4b7f5b2b0a99ede9830539539f847e149a35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3603b12e0c406f1351a7f56fbcc21ac9f10338d160cd755fee7318e6b1c3fac1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0477acab45738bf283ada41705b87ac0c5094007547e8e35641777d0aa290a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96d1e55eb2efed83e990a4ddfd4ad0b571149ad5781d7ad01a5584aa685d2770`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95d6b109405f9a8e4347b84eea949392e0b78367df8f3159216aaf1a1398f39d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37a29af40115789b5cf6832356fd9f84e615bc1073c625774b11ed2a14db3c73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e0a054552a89422fae68386dd5a2c5b573d150dbaf71eeff57f418287be3e67`.

The direct binary64 control checked exact signaling and quiet NaN payload order, numerical order, and distinct signed zero encodings. It rejects dropping, canonicalizing or sorting NaN words by unsigned bit pattern. Pinned native Go and Lean agreed on 66,563 author cases for this declaration, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Slices/PublicSort.lean) · [Comparison](../../../difftest/slices/public-sort/check.go)

The reviewer replay adds four hand-computed Lean rows and separate direct pinned Go controls. The scope covers finite int64 and binary64 inputs, scripted comparisons and finite iterators. Arbitrary callback mutation, reentrancy and exact allocation capacity are outside scope. [Reviewer control](../../../difftest/slices/public-sort/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
