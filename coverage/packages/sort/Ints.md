# Independent review of `sort.Ints`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/TypedSorts.lean) · [Comparison](../../../difftest/sort/typed-sorts/check.go)

Evidence SHA-256: `b1ca8be87637da2e8b976b6bebd2293a854033532052dae4cc5253fc8e6d9bea`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0eec54d4fb9ce0094928f38f41f1e9ae0e360075082ea55dad289864e0b4259c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7fc9fb47a636bacb4705dbd4dc380b4d4621116dc238c96a96fdd826ebc4e403`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `876e1f82dc978e4e13552e0333f1644dabc892f11a2fcfdee121defc189a34e1`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `446d6634b827fc73aecf9d43ee288169c4ddc9db06cdd6ded36f046f16a40569`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `124480677394e80168c2c0aa4783ba54ebbafc009e6ff3ab45546c4d90c83291`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `19c93de817d29ce8b26516151f653be885e4bcf418754952a73345b1236defaf`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `2f9ffc0d2f572fa313567553c70ebfdc6ad4ea715df5c156a03b6e4e3890473a`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a442060a29337dc691d5a3334e0ebf7bfd1cf4179de45c2972375fbd54c2b8ab`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `6e26922ba9a77e7defe4d6c77663813929a912efd47ccb80516756624b383e85`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `7025e66986b24ac68a2d2d57a198585c7c316e5cc3b1e28acd989c8c7849dc1c`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `a13edf5d12fdced26b1b1e848df47211a7f23c0fce1c5a4df5e2d1ae47c201f7`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `6a44f74d17f493f810f6e9e06fa4b93ed50d13081692600b995f0a0fc73ed51f`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `3899c63f9cedd341f68cb4017bdbed2ae855ad3a3c9a7ef5d6d8bc17e32779e4`.

Pinned Go delegates to slices.Sort over signed integers. The model reuses the pinned sort path and the independent control rejects comparing the values as unsigned.

Pinned Go 1.27.0 and Lean agreed on 102 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed nine fixed cases across these declarations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f17838a5f608bf7a1c37a7e0b59f94914ae1b52bbe07b3241b5aee8a9c5e3962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47037042e57e3a4bb689f7db3a9738482369cb362c9e74799beec67f79eebc89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7a1acf12f4a835865059a2352c58864a4028044c3e37a404f85379e293d4ad8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aed9371edd6a87d2ba8284cd8d2818e6d4e796ff04416d902550db27df51cfd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cd58721d482809a953e80d52825a671263d6e857a6ce8077714ef36225865b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68131557a9d8e294ca2db73f93779927c164fe2aa084aba7bb903dc6c4880cdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b133a3808ddcec877dc3fdce046a89be95a75b38c328ebafe0d9b5cff221ce3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e6dd5f5e096eec849f5aa863f9c582fbc1a0d856c4e7cbb68fb797ce242ab1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `090485cf3d26e2759e0c87ddb175f9ad9d01e9ec7c8867978d2a04616777c23e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `547e73a60bce6469b17c74a1b80296ce7fd186f26b6cfedb45435d3787148010`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc32dac59fac8e618813e1311593e55466b04a94c13a08939e5a984e501184ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82bc6a6e6581497c2a6a8fb6f2401e5a1f553ce9cee9b3f01104a3d0916bc868`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cdbd06861fc56d8cb97d5ea168fe2f182fa96655c8f951563e0f7755746d925`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41952ade8d63a571a655770d6a7360c5c78314004259a30d0e137ff6863e8bc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39f8568c4df5938260a8850c7e67d974f4419cf3caf7d5ab941f67ba81d9eb9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89874433bdac862454d70bfc3e7d75a6a6007f982f37b53bbbc70a7ddc486980`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `319fcbbb2a4f2cd20ac3bda7ff87b32d7ebe04c5faa64039e49044eb9527e531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0d8b749e3451a5be75ee8bda63e9711e0500b3579e193b576dc31387c3bdc1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a78e466e06926005123d44d5ce6195982e357889ffa8e74ffb2b0fdc5d6f7ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fb8e4c3464ac281a8576e44508b2c2bfdb77c3a7a7fa7328dce28c67eb32b8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b473f751a9ff1995eef038f3efc8de8772212652693c904a906c5a7ef1cf98b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1f3c09a16c428df7aa0a7c413af5efc8acf88baa4e7f89169c19dff2c2179b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `502ad68fe6e9cff2cddef800d85d7639a0af095fa9008c23210f866475114a68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90d4854448cfb13b91e8576f277e5c33488e2e0b13f449c7b8463bee1ae2031c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6491f3291308a94bd2cd60034f88bc20e962345b2a5e592cb055fd099ceb01d5`.

I checked evidence commit `a6a654e` against Go 1.27.0. The public wrapper calls slices.Sort on signed native ints. The signed extrema fixture detects sorting by unsigned word order.

I ran `go run ./difftest/sort/typed-sorts` and replayed 102 boundaries and 20,000 cases each at seeds 17, 2718, and 65537 against pinned native Go and compiled Lean on darwin/arm64. Nine additional literal cases passed both implementations with `go run ./difftest/sort/typed-sorts/review` across the six declarations. Exact float output observations preserve payload bits and reflect the pinned permutation. They make no stability guarantee for other inputs or versions. [Independent control](../../../difftest/sort/typed-sorts/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
