# Independent review of `go/constant.stringVal.implementsValue`

**Verdict: FAITHFUL**

Reviewed author commit `6128f45` against pinned Go 1.27.0. The marker body is empty. Native coverage checks the receiver method set and executes the body. The axiom-free Lean identity theorem describes the observed receiver state. The typed-nil pointer returns normally. The extra native control preserves both child pointers and both raw leaf strings of a lazy tree.

The author comparison passed 300 fixed and 60,000 sampled rows per marker at seeds 17, 2718 and 65537. Two independent literal fixtures reject nine incorrect observations across the batch. Native interface dispatch separately checks normal return and retained state for concrete payloads.

Run the [reviewer control](../../../../difftest/go/constant/value-markers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/value-markers/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ValueMarkers.lean) · [Comparison](../../../../difftest/go/constant/value-markers/check.go)

Evidence SHA-256: `aa53f107d6002c6a5dcc9d81e8bd324839e474787240e8b8789248eef5a17ad2`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `f8cd99d833b4b5840f6ad72971b1492e3f91196dd9b96b3136886a4e6f5412e6`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `de9a541f70fcba18bfb03ef78fae6e1032988098892b708b7dd8f4af23fa7861`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `5bf113ad77d58cf65a4bfa422eaac4db320093381e4fcfdb9f039bd1d518f7a9`.

The marker has a pointer receiver but does not dereference it. The overlay checks raw-byte leaf state and typed nil, and Lean preserves the corresponding optional state.

The current replay passed 300 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 2 fixed reviewer fixtures passed against Go and Lean. Clearing the string or replacing the typed-nil observation failed fixed controls.

Previous fingerprint `9f0e2f8d4abe554390243afbb34560481144ca3e41c8158044bce2900404fe54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fba24117fde480a424ee1b39144c5eadc16e064105d05c6ccb61a731d8ac262`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8a1c2a8fb97e8f40115a9e2b0adf5a1c0f9a6c5eb42d779dcfdef404d17c1ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b76691985d71b056c206132f05830777775f35bdace6e0c73d39c837d30ad886`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c9d39fefa69d571ffb857d34fa14551785b59f8409d33a0836822c09c70f212`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc6de574b9f374b00089e2ca03225519e9dd4b6192d12257d236043bc0ef8902`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73dfb4a34986f32957370230352dca0f45fe888c634b03731dfa77c2ad193770`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8216bf3793984f8e8ad526494fb2f1b8ebf34149532fbd39761690e6b617a5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c00af7c7b0c985f0b0dcef2483ddfa86e6e96383af741e667b40f4bab1aa95af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2daa150df975d29dabb96145e1691b7db81f820206171b3f99fe9cfd73bca0e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4175fd10f54c1d79d96df24222b8f52e72b50bdf67d917e0ca22576ae15144e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d924869e3a7e7a78ffb152862d47b7a84922d34c1b7c257e3df8a60ff4ea0126`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fa773de0a1b429fc4cd8c79b694616a01cf84ae4b6061c75ccbaf097e4dae23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `276600b71c8a715459f144c5b97b23630703ba3d5b5a59fd3d1316554571d8bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0d64bb225088854841bc2b06b7184181ca0aa86710d397d42a51b07ed281c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1f4a5c05385eb12ccfe7d55f712db0d9958dad2ac4a4dda3ec516b5babdc164`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a6c1e6cb8282240281be778c92a9ae0fe1b27acfd3a279c85e5d232d2a5c312`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44bceeccf09862b9ee99e88184a283931bf1de8f9e811972313d61a7b959d0c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d2e193137437d4215d05b15ae52f9717675b483312a6c29331326609f5d0c30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec1eea673981b305add1919313c714db6ffe8abf856e5a9766c75431b243ec24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9de8a990ab74b0de5f4a0d855003d971ea752794a8f01da26f589c6ab18364ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6cedc3bd4fa5edf7192a93fb1d58ba02989c4e82426e288087e4555750b63ee`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
