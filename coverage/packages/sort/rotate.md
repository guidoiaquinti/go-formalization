# Independent review of `sort.rotate`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/RangeMoves.lean) · [Comparison](../../../difftest/sort/range-moves/check.go)

Evidence SHA-256: `a04b53a2ab3117557cad9254d5893eb18417f56a5cc20a8f6d1f31e4aa4a83eb`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bc8d4312590c8945e6def154c1909988491ee975a061cb511878d19959d97cb7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0aefd2f12b34061e71ed1da2e9864bd407b49cb93bd5a03a9704b9520e76ba90`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0f42309c47a9d6ac3ee62a6a4612ba27fe571e5ce86da9f3ad84a1a753abedbe`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8e2742ae5993556405e1c59cdb5e28fae77f5bd042305ddee06ea58326cbdf80`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `455194aaf60afaab8e11178cb4f8f391cac3ff3d6ac19daad4af71414b68e553`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `167bf2c974a9ea1d7c5c11654b1eda1faeb94921008bae94b338c646ced993fb`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a59aec4601eb25d64d72f03334102d26b735a9079347a6db76abeb6cad038362`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `1377e452167faa4ae72638e4de4b1978d53d4d6c364f6b5d2ddb63e799a2b346`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `4d6b2df0e7e59d2ed9bd2db4d5a7e5e5e89fed41681325b7daea15ebe91611b6`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `d437368312fdbdf059bda674771be27a4309efec63f4380307d0c2cfdb9557c8`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `999f63108275637b5817f1d402020d3701532b91b7b0357eac22070f24942b30`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `28adc5b44731be748ed55d6b426db7528235c230ad6099e48f69e9c1d50d1138`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `ebd4a97524a4f41e7dee0a2b32dd81194e1c9f1bb6a32766535a54fc2fc2cb9f`.

The source repeatedly exchanges the shorter block and reduces the longer remainder, finishing with equal lengths. The Lean trace follows those steps and bounds the count. A single empty block is outside the recorded source precondition.

Pinned Go 1.27.0 and Lean matched on 1,092 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. Six mutations were rejected across 16 fixed trace observations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a30db8dcdae695152389b54c04f25d3726fa04b01d2110db3f7a0353b4206553`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f4d4311cad0563bcfc7b40578763149598699b939c09cda9fc1ccd3c5bf3f38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `622b2aab30e87b941b5141db8763d4e6850d3586b48c74143c669c088e324d22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f45d9fc527f3c931932a03732e567a482bc9869aceed9b99cd9fd5fbfc560e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e04cf3b3af2b9920675b25bccba20d828425a59c70f0ef3665197791e8b6738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `052b1c8a4614d701f82da576d2ebbf05aaa7f1ab9c8d64f5e3e864610f6b51c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `432271e534fb8f76eee014566506f8da5e18de9cb042d3e915e1bd857a581c35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `745466fe50c2cb2443df6cd0cab9055cf07aabf8c78586f92261806cd21ab891`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a52eb5712dda97b11bb58f55e55de8093a1c131a9d4987a0a6a786e072957b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87012d9b368c08d70f7c05437d2cd86015b37f5451abe4b6b86d70d8dd0638b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba6d3f7144eb33a1c10573441eb39338035f6bc50f0970d94084fb42a77a4143`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebb5de79f2b7ba60832b746c5d643ea195fd7f26a3f4282e75bf0235a3809d5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13435ebdafac790cbcf2035e70047257efa2f1cf04d8f5798b6938de44aac575`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc49ee36c5476ae37d1a80229f5f11e90cdb94c98dfc2af8a39963c9fc54c383`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82ebbde109f257ecd40fb280ce41065225beb12e0d755855b7997d1e88e4ade5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53cc4483e8d97fccb88a363d046d6c32d4008d7f34f328dd1d11d544ae7d7856`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b19e96c73f608225350c2fd0a2f07e045ce847230aae41ea1fd7fd8c56f430b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72c8fc4c890e3a97fdc5f90a3aab592a5de52b45e2c36a7400058eafb22e1aa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10adb9baff7b2020e78488c54b4fcdf576ee99f76f71616e4ecb97fe15902baa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47d51a60b6279306c81a9445b37819791c09ee6162d38bdf2921eb6340254d39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `946e9db2b3fa77cd4b498e24479ef323e8ac115253fa5dc88598858e0f8fbca2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `781566c450b4ff4ccbd8a58869fbfb2f82cac992ec140bc06bda2d9209118c40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `317156a13c1795d5cadf6baa34bb4be2924982ada0e0676f582d77a7d46db415`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfd19362e117d912bee5db5093dfe4e64594d1ef881fccdd06fcec0d7e241ccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8049cc25c6adaf4644284dd2fdc0fc0af11f241bd897dee6bd36b4758da9cade`.

I checked the Go 1.27.0 private implementation against the Lean trace model and the independent permutation oracle. The block-swap sequence reduces the longer side, then swaps the two equal residual blocks. Both unequal orientations, equal blocks and the all-empty case are checked. Triple reversal yields the expected rotated data but fails the callback trace. The native overlay calls the exact declaration, records every Swap, and panics if Len or Less is called.

The author replay passed 1,092 exhaustive geometries through width 12 and 60,000 seeded cases (17, 2718 and 65537) for this declaration. I ran `go run ./difftest/sort/range-moves/review` on darwin/arm64. Sixteen independent literal traces matched native Go and Lean. All six variant-specific mutants were rejected. [Reviewer control](../../../difftest/sort/range-moves/review/main.go)

Scope is valid index geometry with nonpanicking callbacks. Rotation requires two nonempty blocks or the all-empty case. Exactly one empty block is outside the pinned caller domain.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
