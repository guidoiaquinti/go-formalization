# Independent review of `go/constant.BoolVal`

**Verdict: FAITHFUL**

Reviewed author commit `c483761` against Go 1.27.0 `src/go/constant/value.go`. Reads the concrete Boolean payload, returns false for Unknown and panics for other values. Native fixtures check nil, String and Int panic text. The Lean model takes the fmt-rendered argument as an input.

Author evidence matched 150 fixed and 60,000 seeded rows at seeds 17, 2718 and 65537. Nine independent literal fixtures matched pinned Go and compiled Lean. The control rejected returning false for every operand on 5 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/scalars/review` from the repository root after building `godiff-go-constant-scalars`. The replay used native 64-bit int codes.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Scalars.lean) · [Comparison](../../../../difftest/go/constant/scalars/check.go)

Evidence SHA-256: `be46280863fdbddfcedd39a43ba8f3a793ac05e25ae7faf931d88c635a12c6f9`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `9822c18b6da9ab7adb559e4b1050557725ff5976bfb7ada0899d3eab1231371b`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `41f5d16782597fb12db6271b34d5e8be0e956f90e334807b434e4f4194dc98c6`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `ceefa3d85ae5ba140b48c4d2de4863916971c088a67bf8bf43b450c958cb320c`.

The type switch returns the concrete boolean, gives false for Unknown and panics for other types. The model receives an already rendered wrong-type value and preserves the suffix. The overlay exercises nil, a string and signed integers.

The current replay passed 150 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Always returning false changed five controls.

Previous fingerprint `1ad8fbc540c0e2e09a187fd998486a1703823ca105b665463ad5d191c5c5fb66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5767e9b407a572e477b7919e58b682487026c33a05f556114333a78325ee1cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfdbac6ac779b5e0aa80ba601f3e74f4b266a3f109d9824e99674913d1818ede`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4089d02b1761cac22e1f8d059eb21d981d11f64ab8bf9ab84a2cea782532183d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `591871cc44375b06ddb193a721b78d6b2aa4679d571b0d70d213c322c9133487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4c71e4151c049700d68d529915edd3474ee37f7e56ac7a8ad927a9e17cf3fb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69890c0555d35a3568bee73031dcd72717b23e0e4e8d5cafc615635ddcc65fba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5bde77aafedf7e33f36f6998eda3ba5b6a55cabab6eeb078638bec436afd3c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04505653e9b1669b6c18666dea0fbc1ffaf754e33f1e220df6b95a77316fccf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e22824861dd856324206c6a3718ee633a7d444233810ff3a26401cbbeaec36b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c269e99a69a98933ce8c5b8e6f1c15a0fe680b3b956d90974526ecfc19934162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ac4b89aab0a599fc1e895ca576b1b552a5547bab43f1903778a38ba33a622e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8d3dc7f6342b40d7459cf395d73479acb2c41d8c3317ea8a5e56011f7e853f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7a7b3169325d8d51627c66636dea31e0cc784a6d2021642d5c040dc97c997f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2010b762be8b874a54e7765979e840ae6ebe76ea401c3f0316182baf4de0c5f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6785dd6a8156d68a8e0d45519fcaeb49fc426bc39ac08d3253789ae99648a72f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `550d6f8aad588b35df7871967218a263f07df82211270cb2eff46341985075db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dbce4f70f1733517d25f456a1d491db65eb80f4ace8e5569a95b3cbbd0c8dde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcdec866fc30dbc3d94dbddd92a4235919f968f409edfa8495f67f90eaa7e2f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `347b1a3ba3e08ae1628a2ac8221ca609f2653fdb75039a576b9fb54344eee469`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aee0c59295483ba442ef1dcfb3b5a1e2871711f67037719320595edda80331c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8be2206f2a4d8e162f46c8d5b0317ff2c14bbb79ca08db8632d7f306a595d693`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1ee567975644dd07b0dd7a6185bd7daa6be2c008ba0ce45ffc2aa1e9174cb5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18de46814dd60844abdcb5f538571a8c2d233b644f5b2c439a4f8551300f5554`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c858a99ea087b785d168ef2c883ef1c854bfccf50f6e70e08fe25f4b5cc2ec9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a25c3146a56d9c7d2310cd6174fde0e122a51c00b2aa6ca0a46c195f503dde9`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
