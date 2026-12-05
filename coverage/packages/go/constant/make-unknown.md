# Independent review of `go/constant.MakeUnknown`

**Verdict: FAITHFUL**

Reviewed author commit `c483761` against Go 1.27.0 `src/go/constant/value.go`. Returns the concrete empty unknownVal value. The model's constructor theorem checks its false BoolVal result, and the native overlay checks its dynamic type.

Author evidence matched 150 fixed and 60,000 seeded rows at seeds 17, 2718 and 65537. Nine independent literal fixtures matched pinned Go and compiled Lean. The control rejected returning a nil Value on 9 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/scalars/review` from the repository root after building `godiff-go-constant-scalars`. The replay used native 64-bit int codes.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Scalars.lean) · [Comparison](../../../../difftest/go/constant/scalars/check.go)

Evidence SHA-256: `8e4ad68f5b528e4bbb3d02a0972425ed704eef788ef9dbdcfcbe3232bfbe390e`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `2512c5597384fd247413c49ba85002c1b04d50be535fed1dfaa89a9e9b46cc64`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `3c1fa8e1f15dc3e0204e2ad10df546684b76ffa20ae51585768f19cf58b7ba87`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `bc8dc336c31c54f2d848ade4d0ff42f9e7a9c91cbd0f8a49d60273e66e1fd59d`.

The constructor returns the concrete unknown value. The model links that value to the false BoolVal result and the Go overlay also checks its concrete type.

The current replay passed 150 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Returning a nil Value changed all nine controls.

Previous fingerprint `91fe5ae9bedf609272695b852384d37ec1ae0ea270210353b65a6c3ea47a288f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fae5c20724565082c0bf53569dd8cfb75b5c034f12e34bf5e30ede57a1af0526`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a626c75b2d63d06e9208d512f87f0f48ccd02e8f71280ec65406bcc4906a5f94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d255ba3138f21f5baca4b4544fff4d9c5902530a4bddf4bfaf5f2fdbec3248e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ff83991b1b7c566bf4e92d1abec096d7e1f8418f139d255a6e92439eea73506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3db547d1e2175753552d433e7c806740b85ab839120b04eaaeba514ba4f40011`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a279a99f1981fb87b89b584201f369ced39cd6609b4dea6a40bdf1a4770257e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01c390513d73ca9a36653df5d67ffe4c6a2b2143d45f8ddb46818cd18a6ab403`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72b4f539ce1e9c752fe0c4455b8dc5deb3fabddca40978a59b872c8e1d3124b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7059e01dcad3bdeafed68008c437186f1a9932e4ef1c0054c5a1b13c9bf1a27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a99e3087ca4cacd5409c14775bc8c3b74e3ef4599d2ec9cb660be50ab5984a8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbe8c1cb635b86f3fa216194ac58ff0ab19e27e99a98e8c7967e11fa4662e276`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64e9bc1ea858a9b7ba02fa922f0d2d128843d3f128c8704b4add678f7f21f699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee34a812c8e9eaddb124537c42661eb5b784b8535df7803e3b68906271a1b779`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88e840c7e95aa03b12b75694d2b06eab579133ef15b03e377bf1bf08b33b961c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6663b06d8a87ae56120a37ab78ddf0a593a7072de6227e9c558e73d8af6a584f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0671ec6eb2e9307e4efc0fdbca0feef01c41c621865a452c5be4105a0ee4f4af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbfa81f5406b399037e87b7f02c0e740bfff678ec48d6912f400760cce9e31ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e8dfea416ca1d9c544b63dc41931805ae8e7e39e28f316c7269e5f7098602be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `181d36d9b17d63ef628823b6069dc4f53842a9699202a1ce8cec8ae02dd558e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6966ec22a5a9f1e66fea84383e520aef26bfd88c0a35912d08b6c3eb70aacb40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `144bcab0bf9d9827236577bd9e2c565501ec91c0f2b71c6383c6c6a04a19f1c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `019edf0b3eba03b43a59745c2a90eec1d27b1d8d3a5b8e3ad12a682490b158b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `758b91af91e8f9a32d132922c56474cd92c95a872e439be3b4cdf66ca6ac26c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4a729420384921e8697889a08db6fdacf397f8be00a7a06f8d3bb6fa5b35092`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de4d1b9e82694a456d74362a662c94ed8c3b4419599aaea4eef39a4dc4603032`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
