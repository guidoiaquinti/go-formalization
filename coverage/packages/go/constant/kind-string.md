# Independent review of `go/constant.Kind.String`

**Verdict: FAITHFUL**

Reviewed author commit `c483761` against Go 1.27.0 `src/go/constant/kind_string.go`. Uses the generated name offsets for codes zero through five, and a signed decimal fallback outside that interval. Theorems check the table and negative fallback. Direct tests cover the above-table branch and the native minimum and maximum.

Author evidence matched 150 fixed and 60,000 seeded rows at seeds 17, 2718 and 65537. Nine independent literal fixtures matched pinned Go and compiled Lean. The control rejected always returning the Unknown name on 8 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/scalars/review` from the repository root after building `godiff-go-constant-scalars`. The replay used native 64-bit int codes.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Scalars.lean) · [Comparison](../../../../difftest/go/constant/scalars/check.go)

Evidence SHA-256: `9bfb42f5f492e12d94a78dc515d387ab49ed7215e55eb28b714a4a72fb3ca48a`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `2432d790e557faa070ab2bc29ebdfeb33dd319bee9bce3cbf2f9e55498ac145a`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `aca5b30875c27f5550223aa7b1115bf01db13b8fd9e5dcf1b60d77616d5a4e5a`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `81f8f65dc986587a266b2a19b55963e5dc6873338feefed9d82040828eaafd34`.

The model reproduces the six offsets into the generated name table and the signed decimal fallback. Lean proves all six names and the negative-code branch. The Go check uses native int, including MinInt.

The current replay passed 150 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Always returning Unknown changed eight controls.

Previous fingerprint `9edbc9307df3bb70dca9c7ada616a4e48687d2de1379af438c34e15d3c2161d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a51c2b84eaee3b9a1dbc510188d8b1efddde6da497fd131da7955670a02ea400`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed57041a6dff846afdfc4053504798568d32e9719453e04e0fddfdbd6587f258`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8997aa3945e30ac4e7a8fb8a684295f07dac271bbcc62679df137cade3daf55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd82cbf2c798f0dff029f064ae1230db1d2f2c00acd26fc8e43d2619058720a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3001d5f6b605c9350fef3683cd4b3e3033f0e5d290bf803a78756845d77a36fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0218f178c316b3aaf9c270c43071edb7bbde20e8e6a2dc68ff8f4316ebde2b8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b9d8eb4347fb49302602dd303da60669d2dfa276d0e2187e399def73fea11ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61ed194cc24614d52e1a7e0aab45250b65d36ae3757534af75c686a11804048b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91bab17b195d559e0bfabab7599b8c2bc8f6a4abb7faf6e8fb59a93e82cf9152`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb7566d1ea85016ed5c74ac694ee5a688cd7534890040ef14f1862c620209f4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15a58467853005ca3f33088a25db567df77210c83c33a8ac9926ff51a67be540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f8e20c7569186c5a25618befcd1234bfe0d16af7efa4311ac6c8a2baf62cbec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f17c56ea821e53793cc154bbebe441d4be5739bbb29fdc739f00d103b6a141f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca7cfa3f980823daae94638c61bdbd3e7b05f26027878e29f8e379de0989bd5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0f12044095aa23cb6be6d2b4505248f96ab31bbe8e147019cf3ffe3c57926b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6192988fcfac273dd15675fc315f95c12f31878f29660e06f8d32e24e7516b46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5824858d3a18a6caae822c4ce5732c8a10ea2740fa1cad34b564ecfba2151158`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd84c00a85bb9f02a068cfdce902ade14efc97f505dfeb7e8743ed650ff80ee3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d35ea8cf0ed2a9a3ce724725c262fa0397df14534332d222988db7838f3462c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cf2d8dca772791d642a4c2a8e96ceb3d57e188c9671ca157a93a76626699c0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5384805ff1cdcc5538091f89d57a96eb45c8b03ca85db540dc7dcf7fe59394ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `823cec4a812695df3ce13cf6a1ce29721f441642f2f7bf84ab20b8aff582f835`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98176f9bec407c31688ca9f149c7e608c8674dda18769945775c5648d655efb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f1523f5f462d1c4e4365ece81c3981abdae91e2ed3ac6a5b9dd887acb16e6a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a028c4351bb5d6c4b4c2073560086b6be8672508107ebca80e86c02f61ed5e9d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
