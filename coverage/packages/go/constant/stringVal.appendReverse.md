# Independent review of `go/constant.stringVal.appendReverse`

**Verdict: FAITHFUL**

Reviewed author commit `ee01fa5` against pinned Go 1.27.0. The Go loop descends the left spine after visiting each right subtree and appends to the incoming slice. The independent fixture requires the original prefix ahead of the reversed leaves.

Pinned native Go and Lean matched 1,824 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures rejected six incorrect outcomes. The Lean scope takes delegated quote results and successful component renderings as inputs. The native overlay checks concrete quoting, lazy flattening and slice reuse within the registered scope.

Run the [reviewer control](../../../../difftest/go/constant/display/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/display/review`.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Display.lean) · [Comparison](../../../../difftest/go/constant/display/check.go)

Evidence SHA-256: `80ff92e561fd6bf01acd3f837ffeda65e659164b14f57969ad50671f1f783ba4`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `1e60de6eec6a5bfbe08d6520ddafc9ce3f2f638c270351649d64a79f66b1d910`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `9c9d84ec42daaeb462c44a541ee544e17ab805cce42450481e160ec9d0af8d76`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `b75debfd20773f4d498c53d3996f467fa975c8ce9f30694ccbcb912f9c839fb5`.

The source descends right first, then iterates left while appending to the incoming list. Lean reproduces the piece order and prefix, while the overlay checks spare-capacity reuse and unchanged tree state.

The current replay passed 1,824 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. Moving the incoming prefix to the end failed the prefix control.

Previous fingerprint `76e4140ab6e37822a00522a57aac3a39e0f15a364b0e19841d22420fe8e88e41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c11b80dfd5120688ace6ee963eb3c5ad751db2c05ec79c442640057250f6b49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03167f0936ea7e645e6314478b566de37295af02202cc3c5a098e503b92fd19e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87ac88d6becae57149099caa2caee56494e0fb85ed36f9553474db41917d2d66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f9ac2be2df94ff0294c5d5713ccba37388a67c9ec718440b49351e7d6323525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72bad570b1a1f9c7833a2be29d7eee366cc5b01f7c2641fc4f7e66a91a1a5689`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c08870a4f96372423a2163e3650b3b7fccb6522f4be17de14e9cca46823a788b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b18ab1b19485e7792f231623a89a715dba1c44277fbd5a4c1b09a482482f39f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f34c442094ad77b356f4047f657493c7fbd930be67ee2ac85f704b80dcfe6dd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86904bcfb3f47bc5735d6e2f2fd044aa968c88a760eaaae9c7cbc5a7300feb90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca925b9362f4c1c0ea97a67fded78cab7be35787b24309354e97bde152847d7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da3fdb556f82810e3b3a99a4d5da5efd3fb13d65eda1009344726430ddfb6afd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2b3e55aee26e5af58aa22915b3cd9e5445c4543ccc6c52c5e11e03ee4e93ac0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47406453d0b5a1b25e88a94066c08c1a55a6dadce979d22afc25605bae2bd816`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e072fc5757d29e02fbc70efb3df20d312059f87386582046490011c47533e3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `931100eb1cd1e0d34052f0a6a11ffc70c9d6ca1af1a15590fed1413b556b7401`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fd1f3c6809a85d8bb2562c95ccaa3faa0b67628559a84b11367cc3400956862`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79a9d2d7ff179eb1256fa9f2341a41cd9a5a6e7d970d2bdfe7a3030d2b75cce8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `199297e1db6673ab24d873bf894391fab1c08594ff1492507dde3fca409f80a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da7c0c1ea6862800bbf7e130604fceacd81b45f3efbf86f55f85fa964bc5b488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b4304fdeb3766a2fe5d5a4f989f57763b1ad2b87af0de93c20eaa479ac0da90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b33d91716713adbd6932283a9b69f490c5309a653613a70081187f77464b4fe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bf6a4f72b7af761214d014b416ec2a2bb3701430cb7164d389e5c8ad790985b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33a92f1aae3420916b53653f87a5a7dcc20f1a62926edb6381dda4edca7d8c75`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
