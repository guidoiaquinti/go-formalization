# Independent review of `go/constant.stringVal.ExactString`

**Verdict: FAITHFUL**

Reviewed author commit `ee01fa5` against pinned Go 1.27.0. The long fixture keeps the complete quoted spelling. Native checks verify lazy flattening and the literal malformed-byte fixture distinguishes raw invalid UTF-8 from the quote spelling.

Pinned native Go and Lean matched 1,824 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures rejected six incorrect outcomes. The Lean scope takes delegated quote results and successful component renderings as inputs. The native overlay checks concrete quoting, lazy flattening and slice reuse within the registered scope.

Run the [reviewer control](../../../../difftest/go/constant/display/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/display/review`.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Display.lean) · [Comparison](../../../../difftest/go/constant/display/check.go)

Evidence SHA-256: `3726137c78ad718ea80fb922a77dbcfffc3f5a7bc6e364c88c6eb08a33bd8a59`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `da00dc52cc1e142645f39227705e4dc052b9f0c0b802915f31791463b441364e`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `fce50d6263cceb10a6972d566e34cd0baf3fdfa6212c588b8a9a2066c8c936b8`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `f2b736b33700ca476984bdc12eaf3256a3366770502e1d153170b5ba9ce8116b`.

The pinned method quotes the flattened string without truncation. Lean preserves the delegated quote and the overlay calls the same private receiver type directly.

The current replay passed 1,824 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. Shortening the quote failed the long fixture.

Previous fingerprint `9c8653ccbc49258b5428cad971dbece4387af3f9bd8c0485f0533f2ff7059aff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55b7b09a621e827067a6a6269cbcda96570088fc03091db2f3124933f95d798f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01675652d10e56c095d8aa2f1a7808e9d425f78df29e81f231ea73e6323d6635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7f786cfd7b8e5c3efc2a7870cbf765e55a3e3f5e87ed3e5f8c56e2e3af71580`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddd9e4f1e1baf3149db2e2041115d1d63526244a1b698ef8c101fb7f003fb8e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f87d6c5705c0c67db834a7b163fd018b670412c029313c2ba24ecdb81970e85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42768d17cd4b47e8c94bc421fc5c347ae243b82e145d409e544aa41054462f25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b86ee386da248c293f38170e6e0bd52d1a8835df6b9eae938f3af0e1e228ab34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dbd1261b9762a04efa7c7ae4f55f4ff4d2a0ae57aca5ab144ee01305b1bca50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a7c0ad1598ea6abfea355ab9c96203e0264a2715945262747b3aa9f6d940569`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8619f3b0d23e0b1fe2ea22532d02ae44d4b1d781000e7c9b5d5eee3b6c49f2ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59597b018688cca42cde7eddf1c2dd30dd62062b9009b43db29282503beec05a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71fc510d5e9b7b1dd539cc5692934803cc3b167de4d614bdded4eac85353a85d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c2e5d41b142f87ddd1c99c7332aac8390f7d7110a7f37fecfc2ccd137162648`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e3157fd456139e76f67b3b8dcf7c4d864701df7b93206e3ec3c2a7231fc34b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ee336ea7f39328584f83f676d8463ffa080b6fbc8563fecb8e93c26dee30e0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d9e5e435bfddbda6fc5efb67428e55b98af4f08140aef3d0c1483e552b0cd5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c544be6abc6256d99485a5b1ddcc873e3852fbe525b822764f30ffe5c1e836de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6615067d0108f381fcbc84a9fa4c3be33de8629458b29a5575725b34dc6fb8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6f02e3f3526555c706d20fc6d0ec9a50598dd693d2b1b44e345ad64bcf0c5d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a433d6c0f92b682b9f8def0874ebb6682ad256c67f25e4f6961617c98daaacd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0edecacec26df205a7f136f5f385c1a44a588eaec962d119968245a9b5d157d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f33ed71dbdbe4d615c75c1b34f3e69c73471e1e1ea5837297c2085b61f0199c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a838b074407dbeb94f57bd332bf47008a18b58e96b0dc738f44d1435b1163dbb`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
