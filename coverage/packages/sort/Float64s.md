# Independent review of `sort.Float64s`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/TypedSorts.lean) · [Comparison](../../../difftest/sort/typed-sorts/check.go)

Evidence SHA-256: `9d36e378cd010b11f655ea3b67eabfd7ddfbecaafeea0225c799a4e536f35c37`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `907202f3bd1c63abf84aa53c30f319e816267f7952072130f1433f84e6013035`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a0cbfbe57b71a942392eae784ed6895cc6ed372879901dae426405a5ba5cedf2`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ffaa2c30e59d3b5dfc3e97200ff5a2c76305b0ff56e3da8370c4a090ec48014e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ae9bd26ca6861bbe07aef178bc934a9d5e7cd6d249f87b3408416ef2e5c62e94`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3dda090f92852404aedda1773456dec1b2929918eddd754c47236f359795f5d4`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e93ab3966351687f5d23019c8510a9d6dd3374052d57a37074ecb821d0c2356f`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `946d5cef170a47d98c5bfa4a96a52b80c98111ad7a53647ac0026ac4c0ac574c`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `cb5398d709dc60c82ae393be56fc354af78628ef9aba996262bbb3c756ced8a8`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `a146b16933d24633ba11dc67e4b93dd885f4dd82f6dd32ada9044615a9897922`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `e115fd8572237ea4677979121a19aaf893371b170b3cc16fd0cdc6128e5c4cc1`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `913fbfef73e4cf32c40b22c929cf762ba7a99bbc2266d73d4dee2447c654d9f4`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `2f668cf1813e86840aaa837b7aedbb09ff1cb1fa758077470927b02995eac4c5`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `c8b9ba2e00a2e266286dba035ffb25790100f5e63c04372ecf48a26e5348e972`.

Pinned Go delegates to slices.Sort in NaN-first numeric order. The model retains every binary64 encoding, and differential comparison checks the exact pinned permutation without claiming stability. The control rejects strict signed-zero ordering and a raw numeric comparison without NaN handling.

Pinned Go 1.27.0 and Lean agreed on 102 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed nine fixed cases across these declarations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4d8958df805d0fea414326353b3ccf44588aa260814c5d26ff87b503f257310`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5860e6d5b135cdf0c70122de56ca9171f59071c241f91771029e9bdd5d302a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9923334046aefae10322622de7e62f1e861da06aee396b234c37582df01101ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19fda882d8b7d5e804505273693965113b9e0e6de376df73eaac37e43a180618`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6c281d30fecbf51c1c9922a9a1ef7e257d13db010c13695280f21fae7621e2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2eab9c7d2f699b93fc68ac86a9a6d555b5b6d58a8282faca01cc27d7e80484f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dcab74d7efe349d868ddee3d45a9347e0286d46f1e599fc7b52303b07d9a5b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c30733c5a1f10f31b57d0ce0d122fb6744c36f0a0ae001370febb03446c5fd39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfe3e3be68109b1a48678e0e4c979ce32e6576468856b077e5a861064c8512c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `076c2b217d4df2c1297ef496c691fed585bb9662fb584a8c9a7045f2a5427996`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fe3a53ade0e992ee0ea7f01921c20de06933b35fc7970e65ba218572cc30fb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be84a0dbb183f9734698de12f72f1bf9246d447ca49971b13374101f35aaa672`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc4b5218e4d0dbb03a5ca809376115b3cc996978587b93905912955f03893764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d59fa0c48b227f71161cb8d6a8d75a84b146653acce7135f51ac6710bc66c00c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cdd092f3a88ae29cbffe5990c0681666219dd1700129b7d822b64fda2aba00c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75b59d5313a7b08b7550751dba61cd05609cb54c974f701ef45120668cab04a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1808f99d862f0033d60bc8d0da15387b5c99a3dfa93e82272709cbc732414c44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f19d7da152e6a493f4864bd7c82b877cfbefa3f9a20f640f221645eda2d7a9b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `decda6fc22872c8698d6005fd4efac1e7f9e3454ddc6fac39cd737cb163c5a84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b34c4e0e4273b8f73da6e5c83eada0bcbbe49cd49e3dd78ac3b3cd2e079c4867`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99461ac83f333ccf0b10bb5a992144f2f6a9b9c095a4ad434b066084534fd793`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12238189cfa6fa813f77ae27780d484ffba1884782c58ed40817810736323913`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24d1e656687383c4b23434a0ef733c6ec840aa3a22266f08c366b2105f623f2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2e25da3b139a0658cc27f074d1f55e170efabe4bf7e7f60dd83cd72b5e46e49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d735a7c4355d36a350622de3067586f9eb4f0ad014e3ddd3dbeaff0632231eeb`.

I checked evidence commit `a6a654e` against Go 1.27.0. The generic slices entry and Interface method use the same order with NaNs first. The model ranks all NaNs alike and both zero encodings alike, then replays swaps on original words. The independent short fixture checks exact NaN payload placement and both zero signs, with signed subnormals and infinities. It detects plain floating comparison and a rank splitting the two zero encodings.

I ran `go run ./difftest/sort/typed-sorts` and replayed 102 boundaries and 20,000 cases each at seeds 17, 2718, and 65537 against pinned native Go and compiled Lean on darwin/arm64. Nine additional literal cases passed both implementations with `go run ./difftest/sort/typed-sorts/review` across the six declarations. Exact float output observations preserve payload bits and reflect the pinned permutation. They make no stability guarantee for other inputs or versions. [Independent control](../../../difftest/sort/typed-sorts/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
