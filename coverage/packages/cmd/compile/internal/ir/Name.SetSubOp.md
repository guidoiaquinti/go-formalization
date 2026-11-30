# Independent review of `cmd/compile/internal/ir.Name.SetSubOp`

**Verdict: FAITHFUL**

Reviewed author commit `6fe481d` against pinned Go 1.27.0. The setter replaces the builtin operation byte and leaves the offset, pragma and OTYPE node operation intact. The registered projection or replacement theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 147 fixed and 65,536 field combinations, with offsets sampled at seeds 17, 2718, 65537 and 104729. Four independent literal fixtures reject nine incorrect observations. They distinguish a nil receiver, separate same-valued receivers, unsigned high bits and independent field changes. The native replay covers raw metadata on darwin/arm64. Later compiler behavior consuming those metadata fields remains outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-fields/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-fields/review`.
Evidence SHA-256: `d4166807c51feb74ef5276c8db6249b9f45ad53bca54a58e94bf6f0b873ec362`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `188509365e085412e1d2b608699c599dcf61a51cc6641c250dc4d326708bf80b`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `b36447d19384b885e76e91d53d1a925552e04eb9a892071f0a24ea1be1a351b6`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `897b24e4277c555f77affa9caf281d4a597f2aa37646739b69ca60751da066ae`.

The method replaces BuiltinOp only. Lean proves the reconstructed record, and the Go check ensures the unchanged frame offset, pragma and node operator.

The replay passed 147 fixed rows and 65,536 further rows spanning the pragma and operation widths, with offsets sampled using seeds 17, 2718, 65537 and 104729. Four literal controls passed on darwin/arm64 and rejected nine changed observations.

Previous fingerprint `19f090d297eaa6462464eb4152e9fcb31a3b49aea98c39f7fc30524395410a4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b6426d6b34aa41b339979357e53c450a49d3218000fae30680119f44673e857`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2957ff8a1368d5b85cfe1ddbb0451c930cc782308f321cdd2147c9b08c11b162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e307b723942623320b40927ad085b517c8df6661ffa1fc715dc56356191ebf1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83680f8000861b33e27a1fca4b6549b6e6cc7d572cd5ecbf0a3c17f72c97bb95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3c3ff5caa2ece1a55cc3f588913d6dec71c0c76ad768618dc6d332f61e24e90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac167abd800d4f104c1ec9d94de89a9d090e2101f1fef526a9d24963c7829c30`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
