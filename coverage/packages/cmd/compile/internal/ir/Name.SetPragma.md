# Independent review of `cmd/compile/internal/ir.Name.SetPragma`

**Verdict: FAITHFUL**

Reviewed author commit `6fe481d` against pinned Go 1.27.0. The setter replaces the pragma word and leaves the builtin operation, offset and OTYPE node operation intact. The registered projection or replacement theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 147 fixed and 65,536 field combinations, with offsets sampled at seeds 17, 2718, 65537 and 104729. Four independent literal fixtures reject nine incorrect observations. They distinguish a nil receiver, separate same-valued receivers, unsigned high bits and independent field changes. The native replay covers raw metadata on darwin/arm64. Later compiler behavior consuming those metadata fields remains outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-fields/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-fields/review`.
Evidence SHA-256: `0d13655ff2ff5ce826c7d2074814c2db3b99807f86c891d856864d1364b530e1`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `b4e38f1dedf66dc20c303efb6f46c34345367a1800f6094dfd2a820d871de411`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `23f920879da5f067134495ebe56ea55ba3323c3c5e2f4b00b266f992afdaf905`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `e208f7c10c0fab1126ee99227e137bb95a6f2237510058b4f19fc83d96bfa3a3`.

The method assigns the raw pragma word. Lean proves the new field state and Go checks other fields remain unchanged, including the original node operator.

The replay passed 147 fixed rows and 65,536 further rows spanning the pragma and operation widths, with offsets sampled using seeds 17, 2718, 65537 and 104729. Four literal controls passed on darwin/arm64 and rejected nine changed observations.

Previous fingerprint `1cca6bd7164d49f7e45dc8a4a78732a8695b02fe9bc8688fa04a60129cda81c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bc3d4e903305e3e8b4d8f3ea0b5917500393317bf6120f21776a0b257cf1a93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0eada7ff5f77300708e0424c615fcd7727e8d4b97beb2bbc81d32d6811f6654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a95e77d5cb88f59a13d4d9fdbebe03a931031303ea2171172657db58fe17471c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eb4e24d05c7b4fe108e877f18433807ffec09fdff30d2e284fe453e08553a60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfa230d17e00d0419ad46270e4e567734bca9fa81eda54849a133e269775a3e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5df56b67a2699d3aa62053d260f750d9345326d460738da12c8ca11e06b3daa`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
