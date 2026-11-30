# Independent review of `cmd/compile/internal/ir.Name.SetAlias`

**Verdict: FAITHFUL**

Reviewed author commit `4bf1b08` against Go 1.27.0. Sets or clears bit 14 of stored Name metadata and preserves every other bit. The direct native overlay checks that setters preserve the node operation, signed frame offset and all unrelated flag bits. The scoped Lean audit passed.

Pinned Go and Lean agree on all 131,072 word and replacement-bit combinations on darwin/arm64. Six independent fixtures reject eight incorrect observations. The reviewer also checks that repeated writes are idempotent and restoring the original bit restores the full flag word. Compilation and downstream interpretation are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-aux-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-aux-flags/review`.
Evidence SHA-256: `b928ead6fbd91d8cee70b12a5fd3437e9ae99cf1c740de4fde695cc4ecdc2ad6`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `5aa53b3d042a76978fa402c3e8b522e925f8e770802673bf03a7bf2c5c1278e5`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `5b67eec6bae4c8863a2bc51d1363666e12e399d34ded48577a2fe09acd1a2400`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `9f2ae16d95b29c18aaf0fa4e4b107851bbad437564507afe118077cb5625e2d9`.

Go delegates to bitset16.set for bit 14. The Lean model sets or clears the same bit and preserves all other metadata bits. The Go fixture additionally checks the Name operation and frame offset.

Pinned Go and Lean agreed with the independent arithmetic oracle on all 131,072 word and replacement pairs on darwin/arm64. Six registered literal fixtures rejected eight changed pair observations. A supplemental exhaustive replay independently rejected the next-bit getter and the no-op setter on 65,536 rows each for every modeled flag.

Previous fingerprint `db31e314779f2815ed87f1c6a8041f6c309fe0e2a824d62c6d61da6d8ebd6c4a`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
