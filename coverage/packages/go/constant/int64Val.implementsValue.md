# Independent review of `go/constant.int64Val.implementsValue`

**Verdict: FAITHFUL**

Reviewed author commit `6128f45` against pinned Go 1.27.0. The marker body is empty. Native coverage checks the receiver method set and executes the body. The axiom-free Lean identity theorem describes the observed receiver state. The literal control distinguishes signed scalar observations.

The author comparison passed 300 fixed and 60,000 sampled rows per marker at seeds 17, 2718 and 65537. Two independent literal fixtures reject nine incorrect observations across the batch. Native interface dispatch separately checks normal return and retained state for concrete payloads.

Run the [reviewer control](../../../../difftest/go/constant/value-markers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/value-markers/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ValueMarkers.lean) · [Comparison](../../../../difftest/go/constant/value-markers/check.go)

Evidence SHA-256: `a0c30bb5e8cc59199c152b26f2d0cc72304d3d0a8504037a89abca618d2cd551`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `81cc3b287ed86f6aac37b09ca46623ca226e497beaf96fd49696c312587bc176`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `b5439d4b2073191eb5f9edb01a4615d864ebece841c7ea3ebf64cfd94bfd4da7`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `0b16524140f2d0eb7cd44680ea6b4d7e27e2d02a873a6e35687467295e2ea63c`.

The marker body does not inspect the signed word. Lean preserves the modeled state, and the Go overlay calls the concrete method and compares the full word.

The current replay passed 300 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 2 fixed reviewer fixtures passed against Go and Lean. A changed signed word was rejected.

Previous fingerprint `66cb120e38f9d87fb212efe5943a552b08c25f3a407316c80f7ad6a18f547555`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43d9f871dbc9e69aaa196d0838d6d91adee53d16d5d0023b6e09df0baef57b74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a3a4f729f298414ba9f16e0667aecb4348be5a328fa82c089c5f41cf7cabc5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9da96f8711d59862d0e6eb91ef145909a952cb9e8906a48c81dcc0fd3a1528a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b69f369db91b308a630f44cfc03bf238efc27de4c878a344cdf31cbe5731333`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e90850b27ffeca88f4c2ac89db299cfe7f542a8a2f3a672786eed34426925d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4ebe11156b838e8a0df83060cd3f62edb04283e484564b999be1ed6a406a063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30da73f766b2cc80e238c952bfbffceac13a4c0c669b6e580e8f4b986164da5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cb39fb15b04baa0d9eb67d3ed5f159505a576a69ef6b0ace8b7cebe4544fb49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `745280279f541d888b5f094cddd9a61a9b9bd35eb63418bc3bf17e55d719bf6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ba7665de1d89b9bec140be55205357376656d2d67164b1b2f24c1305f64d798`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34ccd1538fcfa8bd1ed23708d8bbed2015f2c94cba89331ce966ca12d5569b24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02b53adfe54687b6f4c680d0e423bdb22d0db266335f41474069736ba0ab4fb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7efcae7b1c93e86ac46a3791c934d251219a94bed3220ce33b371e26b9a6b56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5667f55c3b2aec6802480f3732c57142259feadb53d047c9ef1ab23265ad752`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a9d959403e6c168f8834cd67f54a181715d58f23b22cdd5aa9b2044d7e827ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e94d607359280059aaba8f472d2ca4e0cef0d88a80995ae12158c11b83387e48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aeeda345182b7ca5c6bde7073204efe90d32fe80a34d024e63d677dd56a4b21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40ce4960bce1712c966e902ede0365c4301af5710922f76113bdd2ac2f89b2c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49b14c033a5b36ee9135c95ae4163aada0affbfa340f10e335332af3be232a33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e646779c5b5296450d7bf04250c319390112d64ab2dc75a884be72fe719c887`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bb4ceac2b959c5dd63a02c46e7d0698e5edd984bc1d8680786e49273e6bb6f9`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
