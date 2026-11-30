# Independent review of `cmd/compile/internal/ir.Name.SetNeedzero`

**Verdict: FAITHFUL**

Reviewed author commit `4bf1b08` against Go 1.27.0. Sets or clears bit 2 of stored Name metadata and preserves every other bit. The direct native overlay checks that setters preserve the node operation, signed frame offset and all unrelated flag bits. The scoped Lean audit passed.

Pinned Go and Lean agree on all 131,072 word and replacement-bit combinations on darwin/arm64. Six independent fixtures reject eight incorrect observations. The reviewer also checks that repeated writes are idempotent and restoring the original bit restores the full flag word. Compilation and downstream interpretation are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-aux-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-aux-flags/review`.
Evidence SHA-256: `f33cba6508dea1e5b9cd73b91113c27bec45c13ad8b9e5ca49c685e97aa9fc81`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `a1af699d39edee135ee278a8c8382dad140add004addba9c4de86f372a793dbe`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `f111f1dc0a7c339e23685bad00951a76b5cdff45eea59f09c1708784e87b0d7c`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `b7612094a7404a28b6cc13ad5b80d013b1584300e041b2d394b62c66a0bc4030`.

Go delegates to bitset16.set for bit 2. The Lean model sets or clears the same bit and preserves all other metadata bits. The Go fixture additionally checks the Name operation and frame offset.

Pinned Go and Lean agreed with the independent arithmetic oracle on all 131,072 word and replacement pairs on darwin/arm64. Six registered literal fixtures rejected eight changed pair observations. A supplemental exhaustive replay independently rejected the next-bit getter and the no-op setter on 65,536 rows each for every modeled flag.

Previous fingerprint `88ebf4ba388692f964597dfbf7e8bd17c8cf9563fd06d84d5d3edcf21329c676`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
