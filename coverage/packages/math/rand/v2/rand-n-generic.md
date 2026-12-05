# Independent review of `math/rand/v2.Rand.N`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/bounded/check.go)

Evidence SHA-256: `9d2ede8a519f51934073a4d24fc65ea25ae3938b22c83ca73f3270b59bbdb190`

## Independent review, 2026-11-28

Go validates the integer type value before promoting a positive bound to the common uint64 reduction, then converts back to the same type. Lean accounts for target signedness and width. The overlay exercises defined int8 and uint16 instantiations, including post-narrowing invalid bounds. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish accepting the first rejected draw, retrying a draw exactly on threshold, and miscounting a source panic. They also distinguish failing to validate a zero bound before pulling the source.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `4233c5f49f629bbf6a11f2833f4f8a76776ca0b273d0f783b781745ec929cba4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f931dc89c82bfd14bed11b122700fdaae4628492772ffb2898eda474f28ff524`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `866008fd7ecf092807d01edc8a82df4461e9d43bb2222f6f90c97bc499993fbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dea1e9b78ce89ef76561401c360eb9f9ef7035f2c2af7a65a00b94d3a3615fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41b4f208fe338b2b6a739b2bfb4ce3a94d18876d8a803d36ea1ef3eae2c8075c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44deed06a48814e333496e735b8d9888f45e30df8974cf04dcefab1318fda322`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `892c1a8c182df424c24ca0292ad855630aaaa3e9f6587664903ad554e40b1cbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f289aa30cfbdb01eedfef1655892ccd6af48ba14237e0f6a4413b31f6204ed9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cce2f3a039efd6219b562b9af9d62bf25aea8f7f7714332be01a7679b9c42ba2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d70c4f193e4c7b17635c60dcff6bb08e0a310310ac833d7e56e6c70aaf235d8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f557aaf16085b279f4180dd3c1622374f97b8a96219623c0447a5bd1e4668d14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e60d3cb552da0820cd40d03332d874b158e1cf4bb94cf5035004707f66571eee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aea7c2c2766133b34773ead7b639a959dae9446024506aa81b451b2466da04b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7df2aee72e20f3129e72be82fb1cb112a6fda07aa242dd18f9c63ecdc8b1ff61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab120503078cab3f99b42ac7af2e0b4c8de0b1bd63b42cf108b5429ea0e1e8fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3cbb5ff324c305930e11cf52c5d36ccfe60dbde3f352bbf188e806d83f9bc88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c99364d2e0a718b770e64f9e044b8d96119007726cc6c7f0804a0e4d3ca42d2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb01ae91d35f8f4bfcf20b8fb8636429b338e99b69a951cf292218f6c0d16d6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `626d372d10b6f8ad09434c7241dce8efc11329e531fa36b866246835b2a6193b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `089473f0491bb5bfb4461387cfec28d1311db3163e21ef20ba9fee2b7a325f62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51415a318b45b6ea2c57af7725f3855eeca52dbe4a184da9ebd695e763541210`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc93d0212f7d4aa84643c57dd1d7f8f8efc2c03893d360a28fce1e8a19d2df1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `251ab1e35a1ec434d84955ba53c9c00ff265f261e4c3f0e82489bce75b13e188`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `125904ec7ae26ee46c234318adffc5f7f819dda8babfe4d2ee25a21cf8c20277`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e9a74062fad9b38bf25a4e3abca5c2a7a585cb5d8fc56f64632193d39cf2cb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `392f89aceb14264a356b9433f020a5b5d2a94344dc2baf8c388a64aab16bc2e1`.

The control exercises a defined signed int8 type and uint16. Conversion to each width precedes checking zero or a signed negative bound. Rejected input makes no source call. Pinned Go, Lean and an independent big-integer oracle agreed on 61,536 author cases per native instantiation at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../difftest/math/rand/v2/bounded/check.go)

Eight independent native and Lean fixtures passed. The shared control rejects skipping rejection, rejecting at equality, undercounting the exhausting draw, and treating checked zero as a valid one-draw bound. The review used native 64-bit Go. [Reviewer control](../../../../difftest/math/rand/v2/bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
