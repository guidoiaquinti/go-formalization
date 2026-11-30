# Independent review of `cmd/compile/internal/ir.Name.IsOutputParamInRegisters`

**Verdict: FAITHFUL**

Reviewed author commit `4bf1b08` against Go 1.27.0. Reads bit 7 of stored Name metadata. The direct native overlay checks that setters preserve the node operation, signed frame offset and all unrelated flag bits. The scoped Lean audit passed.

Pinned Go and Lean agree on all 131,072 word and replacement-bit combinations on darwin/arm64. Six independent fixtures reject eight incorrect observations. The reviewer also checks that repeated writes are idempotent and restoring the original bit restores the full flag word. Compilation and downstream interpretation are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-aux-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-aux-flags/review`.
Evidence SHA-256: `523ac24d5f27f37f76752c7d93d04885c58ecf65b149f512ed9c692448ea4c8c`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `5a6376d81c5181d1aff2932fe4d60ec393ec43fd86fe3a02e3321d8ffc0adfa8`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `937950359ae6bb7b644636a327247e22125a40a1baf9a96981da2a0d97da2a61`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `bb40f9fd8e5b64ae607e3c15292a1070339d364d554daf148580941075d5f655`.

Go tests bit 7 of the stored flag word. The Lean mask theorem reads the same bit; the Go fixture checks it separately from the updated word in the paired observation.

Pinned Go and Lean agreed with the independent arithmetic oracle on all 131,072 word and replacement pairs on darwin/arm64. Six registered literal fixtures rejected eight changed pair observations. A supplemental exhaustive replay independently rejected the next-bit getter and the no-op setter on 65,536 rows each for every modeled flag.

Previous fingerprint `c6941dbc5e361294b870e5a649645fd1518431e77e3f0a1e8fcb64225f0c03e4`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
