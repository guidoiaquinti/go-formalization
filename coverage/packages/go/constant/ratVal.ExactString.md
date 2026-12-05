# Independent review of `go/constant.ratVal.ExactString`

**Verdict: FAITHFUL**

Reviewed author commit `e5ea889` against pinned Go 1.27.0. Independent literals distinguish normalized integral output without /1 from fractional output with signed numerator. The native driver uses normalized int64 numerators and bounded denominators.

The native overlay and Lean comparison agree on 2,688 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independently chosen fixtures reject thirteen incorrect observations shared across the six declarations. The Lean theorem proves the stated local equation, while the comparison checks the other branches within the registered scope.

Run the [reviewer control](../../../../difftest/go/constant/fraction-parts/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/fraction-parts/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/FractionParts.lean) · [Comparison](../../../../difftest/go/constant/fraction-parts/check.go)

Evidence SHA-256: `82cb60736102b676e8cc1e3423b0a02751256ce0fbd8c75e7ed9cdf2c7bc1c17`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `99a42f42da605a079547a337f3917bf2536f2ed8c994bcabc2cefb56f280b9e2`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `68207fb02fca24cab1ed1913862b4c2898d08e27ec000fcca880e34513614f7a`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `77dfd1f657f5dfb060ce33607bd56d2c0b8a22cde165efe111d4b926214398c7`.

Go renders the numerator alone when the canonical denominator is one. Otherwise it uses the full rational form. Lean models precisely these textual branches.

The current replay passed 2,688 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Appending slash-one to an integer or dropping a denominator failed fixed controls.

Previous fingerprint `bee60841481c795ee571c3ea430cb7614591a49ded9736777397628bd63e267a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6bc304ca94393a58cd8a93861513d38f1e15291583e4864faba430550ce83f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3bc020d2dc2c710272c9d83a10d9b3975c82041bd5e54db59354d4032d3efb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4ccd88341b19f323ded6499c097207ac71844d057bea50144a7249346fa6510`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddf2fe044045d8e4520d0c253f5c5bc676fd7976d41d4c230282144452acc3a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `084d38afa483754594c94138670ab10401b348e471f22dea8ce9e08d4fe6e6ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5442f2c3e4e6b1c8b0f2ffdc60d5e95330081b96d8b2ed50e456f055b40d59b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fc184a7173ffd731d5a0b5502ca607e2194aa3aca6991d513b9e387a4ab5f32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe1c74c1252d661467cfe0592213096df15cd70283fc5c00b5e50f52c6697eda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71081905191dbaf78e210a34d44f65a2f7b5ccadf373ff55cbb2a00d357f2f43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90109c58c226d2e909802bfd4ce6de10be02125b9b2e4f06c268d27e89d7c241`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f24381f2967aee655ec0a0ad40f3affde73088d91619cfbbeb393750f6fcd9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c61fde1d38fc3b092415b07852aeafaae5e125b752a80f9b3dda2b06eb77230d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e82bec2f8ad20dbd61bece7af8e50c296e6a438d4e4b46cb0d55a677ac6d7854`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9bde10ee994f39ad37cf489dbfe399778f81f5b6fec9941344b9e365a14afb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dea96f265fdc8dcd83922ac6a48d2a73496bb1a7e389e5cbb21af815e418613`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0039d74713ca3134f762711dee41b888e3ec98f257669a4b9e945711ff9ba170`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0af40f7d19a0b5e46723cb031092176497862861092814bc96cef1f4043bd85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4b962014f5fc178a23c03dc9aadc07b84c110e4a13781b498ba5aa78926894f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9c9e05e6d53a5dc7eb6f283e012383e61c7668c7348b75930e3790b65e7fb87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a309f873007b0d4ea8cdc0a02ebe785a97af1d1e50d5a1d64ca7f5d4a6c86c16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89d28b29ba5626790615c985a88f6b9dbfb06297e8a957a4887092f2c6f0e8e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f084050dce503958eba71aca9fbfa9f1b9617ec39fd55b9444fd206da21d60f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
