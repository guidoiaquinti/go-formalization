# Independent review of `go/constant.int64Val.String`

**Verdict: FAITHFUL**

The source delegates to signed base-ten conversion. The model and native controls cover the minimum and maximum signed words and preserve the minus sign. The theorem checks the full minimum decimal string.

The author scope covers signed int64 words and canonical arbitrary-precision integers. Nil internal pointers are exercised for rendering only. Storage and allocation internals are outside scope. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 336 fixed cases and 60,000 seeded cases at seeds 17, 2718 and 65537 on darwin/arm64. Eleven independent controls passed, including signed width transitions, multiword rendering and the final accepted and first rejected magnitude bit lengths.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/integer-render/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/IntegerRender.lean) · [Comparison](../../../../difftest/go/constant/integer-render/check.go)

Evidence SHA-256: `8557974756a0ad6e72f568b8585b03356614a19e42a00c2e889d11a85896f06e`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `99e048d0181abefeb2acee41405a57c4d0276e59705308f7253e31b7a8947e78`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `5e0f3dd31d20c7c86d3ac216cb71aa4b03c47b0601006ccb103c3b725b2a779a`.

The Go method formats the signed int64 in base ten. Lean renders the word’s signed value; the native check exercises both endpoints.

The current replay passed 336 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 11 fixed reviewer fixtures passed against Go and Lean. Unsigned formatting failed the minimum-word fixture.

Previous fingerprint `d111e70b6833320fc174822ca6e30055f9f250354f200e010d526a34c8c6f56b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63b7ebf5833cbdd478d29d1772b002253a4857d4aa836dbcfc565a14d910cade`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3042e9b75e1da87d0b0674dae7cf5a1dd9be04a485efc2bedfad04131d6125ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e5a50bc6e3e73552ab870a1c0181c8bf541fb1b1c912e4ed71979227f649d93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abeee6d2b6e5db3068d78063ff766a73b749873294ede8217763b0164c0c0307`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3498e6c02d7d088c545b55392b323adc4cbd6088c920ae930e97cd92084cf853`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `618f230fc51f905b8a5766dc7dcd957bdbca8a8e2d65779160eb3904a7e7fbb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88d1d8dd5299c2b2ea2b93a30c64798ee894438d9767f400ccdc7b5961e845e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a0a620b6d9802645ff1cd96057d2547eb3dc3a891afd0380a5dc65a045332d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b38b2ff94dec7c38a3fcd8108c641a02446bdda628e754b71311a53fd80afd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13777ed5e2026e105c99005c437c16c3c182ee01cd3f802ee2ba194b3f4ca168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8ce2a22ad6bdd4f7c122e60abdb67de1c79251538be6708670e0d6b3998d335`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ec1f9c406bb50ea997de2075c22b8ba0c058c69a45f1d43cb78f042469572cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a937a600d9981a36e3ee4bed6fcb23a1a533c61fbc343c7d277da039c827fb8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddf2271b6965fba302bbb57d25668d10bbfd969aa5b13df616df5c7fc16ff092`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65c3b64cf325baf5cc93e2022b9880d809c68375feb1d2278a6807bd41de9f40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2020e748121f265792a0cefdb51e41e0c3ca9c8ab5602d99406e52c5b743cb98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06201b830c18e400c0b8a32bafb722c9c4813b9418a315bf74c3a14018caaa14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51b4621987d1746b7636844910a08aa6f21036bdf8d538340c2520db7bfe1299`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36690a1c96c9cdefda9c19bf1d68995de0cf95a9f89b764178d21c37c832bac8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67844d0f7c88231d3ce64dce71bac44f642f99deec1e102deb429f27da45a995`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c4631c662b41ed9898227975a71ca5f3dece0f44b9b92858437ac706e7b5605`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `013f98ff9b88222223c3b21006e5768c52289f9cb494abac8b13bc338d6df7ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a601f45f6ade4b1cc418feec69f0d2d023803daf8bbab7e142e1ced69a4a17b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82736d47b75a1b61cb7de003e19a5892ddc530cdc1d0b6bfc98bfafa5fe5d4ee`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
