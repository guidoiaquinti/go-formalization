# Independent review of `sort.isNaN`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The kernel equates self-inequality with NaN encodings, and native checks span both signs, every exponent and varied mantissas without altering the input encoding.

Evidence SHA-256: `27c329d926f0d4cc7cb065b0053392cfc16db90ff12846c5a2821d3bacbf9d66`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/TypedSorts.lean) · [Comparison](../../../difftest/sort/typed-sorts/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5f6aeeaf1e3ef72d755ef279a8e1305f544f78c1e8093daf1a2000f21270ad30`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ffe01ebe9bfa7fb3f49b58c88a9fee6516e557f4914c40e9fb626ae3328edb01`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bfb2dadd552d06358eddc2e6d737cfaec83ab72c17ec28563157dd52fa75de1c`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8592c091dc2e1cebb60c186cf61a98f66a60c8ac144b4cc658d4859be6bb7a04`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c28454bf60e087eac1074d3117e76340f8f37827cb4529768611a4af72771087`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `86ef1a8bd1210b1193be53a7bdf631736c56c7e301da2333cd59bd8459639707`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `731f8b1e682fb6b42218a928303c0d972538bfd28867b9931b199dd9965eb84d`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `fc3bdac4f38e5120d83c171e856713e0b5342b05fc9567d0b7274c11558fd05d`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `ad22eecaf949b92128866fbb7a55f200d5f00639333e3f796aff8458d6319517`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `17cfed30c48fe29d7da971928e964761921b8239232faf0b4ecc8ba72f8caeaf`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `8e82b3eddcbec5f475ab407606b760b8fc1b29a6e34dc3d13d1b55cb7a81fe21`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `2f685548c7aa1dcbe2ec7914940ecd2d4f90cf52c2853d4c5114aa9d27f2c6d8`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `5da1eb45cdf639c6d516a535892065cfa2ec1e8ae4f583ccf8ae53b30a244c67`.

The source uses IEEE binary64 self-inequality. The Lean theorem identifies the all-ones exponent and nonzero mantissa, and the control rejects classifying infinity as NaN.

Pinned Go 1.27.0 and Lean agreed on 16,384 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed nine fixed cases across these declarations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e1cc0f7155122ea5a933fb1f3fa5f0190eded58c70cd2f85e57b331c80944eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `912521354c3d0909c4a796dbf9971a2bda3ab9b6c06de5a7a0ef945b0e67cd8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7f2190a9fa671f2468fdf8ec0aa5e4688aa5b93e9568d0a51c7c2944ebcc1a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee3172cef9c7b87c78816d79e23f79de9f41cc8b181a8a95f32c2c31a6a01168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b50433f7a33f5f170d898581816ce6557efa5e9a089c803249343b7d8dfbc18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a168b35c23d5d6f6296ead257324a16c51d263dfc143cf1df5668986fc86ee7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5511dca27e1527b13c48e39f3a5b021bac4b24350f38ad9ee9af541e6b9a169`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91112d78a39b5ad572d0b2f3e50a0dbeaabb344028046bef6101f8f7fefb65de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e07bc7f4de37fe2898adac421c92dfbe7824b6a6bde6641e4788368d5d5c385`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e542aba2fa0249dff122455ccd80da48d9092bc71ea07adc68e036e7366cb198`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c748eb23d314a74e6ba11debf43bfc84efd683c23bacdaf74da0e841698d0cf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a50313cec05664f39abb47d0f82152e86505725999d99170cacc99f7f0b9eafe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4acb303d1f545bd0dc0ea33068d6c2b8b6ae7b07cd5ba7b0bf1d7dadaf70d80e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `331dbfbf2a406126c7465fe90f3c2d50210ed323914bcd5febc131adab40be2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae05d362a9522e4e931370201e855811b5b362c3bd7a33de0a6e0102e7fe941b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d931aa8ce6b1e43324dd7dee68b6c5d7e45db7daa04d9924ebbc95dd044d3c8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0ebc75e74614dce3b43fa63e01419da9bfbe18b1a09b06c5c139a84fed79eca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14eb2ba32dac1ff7853e3897cfb188b9e83e4e88e705b13a112c400afe35d614`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `854fff428940dccafc9562f6d656d139cf85bead86fe422128de8a8c07d5dec3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba5a3569ba66d47a8434101cb0eabf5b326eac1b62da87f6d619930f8ee7df8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1748d533b16686b461cfc4c02d954f94c33320474d8a63934b67d7b0aa8477e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43b66c5b863cbe579c550e4630f2dba42aed96a535c11b9b713942eb32b01d4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c16931ee44b1aa131996e280d70a8fd631c2494c935c9312fd5bc504cc16bcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdd594014e35b4ef5b290925fb7695d3e5fa8fe3be70430d31461dce620df48c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcfbb8eafab93c4ffbbe51fd6dd0970a5117c062ae958fa1cc5305ca280cdf87`.

I checked evidence commit `a6a654e` against Go 1.27.0. The private function compares the float with itself. A binary64 value differs from itself exactly when the exponent is all ones and the fraction is nonzero. The fixed negative infinity witness rejects the exponent-only mutation, while positive and negative signaling NaNs and negative zero separate sign and payload effects.

I ran `go run ./difftest/sort/typed-sorts` and replayed 16,384 boundaries and 20,000 cases each at seeds 17, 2718, and 65537 against pinned native Go and compiled Lean on darwin/arm64. Nine additional literal cases passed both implementations with `go run ./difftest/sort/typed-sorts/review` across the six declarations. Exact float output observations preserve payload bits and reflect the pinned permutation. They make no stability guarantee for other inputs or versions. [Independent control](../../../difftest/sort/typed-sorts/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 16,384 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/TypedSorts.lean) · [Comparison](../../../difftest/sort/typed-sorts/check.go) · [Control](../../../difftest/sort/typed-sorts/review/main.go)

The same-package comparison exercises the unexported declaration. The control detected the exponent-only implementation on its infinity witness.

Previous evidence SHA-256 `09c6025d751ca6d6e87c06be3cd2431f70576281ac3ea4438bd25c0adbc20a87`.

Previous evidence digest `d431d32f15782789d2a89355976666b84c7289b404a34fbd6c3c4ceaa033bc7c`.
