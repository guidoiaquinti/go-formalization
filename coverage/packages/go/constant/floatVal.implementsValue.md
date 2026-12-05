# Independent review of `go/constant.floatVal.implementsValue`

**Verdict: FAITHFUL**

Reviewed author commit `6128f45` against pinned Go 1.27.0. The marker body is empty. Native coverage checks the receiver method set and executes the body. The axiom-free Lean identity theorem describes the observed receiver state. The literal control checks both the finite payload and its precision. A separate native interface control also preserves a negative infinity at precision 96.

The author comparison passed 300 fixed and 60,000 sampled rows per marker at seeds 17, 2718 and 65537. Two independent literal fixtures reject nine incorrect observations across the batch. Native interface dispatch separately checks normal return and retained state for concrete payloads.

Run the [reviewer control](../../../../difftest/go/constant/value-markers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/value-markers/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ValueMarkers.lean) · [Comparison](../../../../difftest/go/constant/value-markers/check.go)

Evidence SHA-256: `5420eb5d33645111dfb8607fa4ca0707e537cdf9967b25346f39bc14634f9bb6`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `52e66196a815c78af35d0677ce31a9d659d34487db277c765c68d6b4a99ca1e5`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `ea56a49f5992248fb7d84ebd6cb0b0d609a1302d404d378a18f2cd92bdd2cacd`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `addcd4be4b7f9ec3632c672600248bf85fcb872b24ea8a3840a8a318cd2e0c77`.

The marker leaves the wrapped float unchanged. The Go snapshot includes its working precision as well as the supplied integer value.

The current replay passed 300 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 2 fixed reviewer fixtures passed against Go and Lean. Replacing the observed precision failed a fixture.

Previous fingerprint `3336ea8376b91861c480a2fb1ead35d9124bc1ae30115b8ab8076af10e8eb98c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed06cb5412ac31a4872c12962ebc55bbb3ed6da156a422cf40403f124d36ca3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6130f2768fab9de35841b3270209ef7cea89ac9d01bda1c9fe254be516a2be44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa1b7c0dd5f98ff13e5548047c8b3a96b987966c3a27235263d9ccccd8305c66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7890382e51df468403851ce6f826e6b355100d8e7b3cf44cb0b221ff5d29ee2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `689f27b76d1784e142d5b05700466202c10cf87dbba0662b7883a4c02cf13e0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98aff35b1e6bf3b2aba12ec6f01699e5c9505d5da976f30ca1587c861cfe0bee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1499a6da00430fcf999b5a9f9dee5bd6605aed2f6c34ad5fc84870d3f13021d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e800fd7b91a249d898649281e282c021fede57901774a1026210421292860790`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff2da70221383acbf1713798c3b80bc85afdb4b639f13ae314662548c8508c1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `039243283b1b37051394dd02b196737c6da305af5ad0e23f1c2063a8561c0c74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e5d8764bad9e559e12a783292e52e8cd6d7d648746e5a2383907e6edc841e86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f3f826ce67851d20e20bd0090bbf17cbc526ea21cd5c583c10722eb97a5d322`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee1db4e07b9afdc6754414678f35cf70cf5010093d3d4702289266083bf03f6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b779fc8dc63eeb70c02858ca14c79ee9b283a02eea717da37eaf0c9ee875d8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b47fa9c22f7ee4833337a22b47042d1b02f1c633cdcb67215b9535405829e29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `820cc3dda5b178f02b3f4946e1327db1a5cc9488c6c292dae511d43b79cadbf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f076067574682f4aff917453426d32bb9cc8efa80062adb72b97cabbabcdebc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e80fb846373b7243caed1895f5c2a05d41afe5f96ee0249ef98334dcfb4b3801`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7137f9af986f79b9fcfa3821d68f251e4e842479405cb0cf4a5b7aed22e7d75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e78d109822c6ba8136dd55d3cdc5703b07931afb3125abc6318a7b0641c7514a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a496212338cffc02d197e4e8cc9a476570a6d07b615de29b20dbbea65c102289`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
