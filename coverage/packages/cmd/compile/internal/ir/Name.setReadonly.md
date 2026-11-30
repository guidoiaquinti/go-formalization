# Independent review of `cmd/compile/internal/ir.Name.setReadonly`

**Verdict: FAITHFUL**

Reviewed author commit `4bf1b08` against Go 1.27.0. Sets or clears bit 0 of stored Name metadata and preserves every other bit. The direct native overlay checks that setters preserve the node operation, signed frame offset and all unrelated flag bits. The scoped Lean audit passed.

Pinned Go and Lean agree on all 131,072 word and replacement-bit combinations on darwin/arm64. Six independent fixtures reject eight incorrect observations. The reviewer also checks that repeated writes are idempotent and restoring the original bit restores the full flag word. Compilation and downstream interpretation are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-aux-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-aux-flags/review`.
Evidence SHA-256: `8ba652db73bc343d54cbadbbce15ddf82339d746b397d12a26aeaffcab3833b1`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `7747bfa06cc70336f7dd92b750f05ad479270f0fe3060a33745320a72587bd62`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `e58e9de4a98d942814870abac783b91eca3a9f3d3107bf92ab03c52a96aa5672`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `12fecfd505b0ac27c0f1e7879387042e02f89940d5eb6c6907cc23c6f4b112d0`.

Go delegates to bitset16.set for bit 0. The Lean model sets or clears the same bit and preserves all other metadata bits. The Go fixture additionally checks the Name operation and frame offset.

Pinned Go and Lean agreed with the independent arithmetic oracle on all 131,072 word and replacement pairs on darwin/arm64. Six registered literal fixtures rejected eight changed pair observations. A supplemental exhaustive replay independently rejected the next-bit getter and the no-op setter on 65,536 rows each for every modeled flag.

Previous fingerprint `5e98e08513deae1f503652fc714803890331cf77694a5fee613d5c544c4db73b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
