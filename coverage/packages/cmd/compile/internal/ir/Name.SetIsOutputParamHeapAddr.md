# Independent review of `cmd/compile/internal/ir.Name.SetIsOutputParamHeapAddr`

**Verdict: FAITHFUL**

Reviewed author commit `4bf1b08` against Go 1.27.0. Sets or clears bit 6 of stored Name metadata and preserves every other bit. The direct native overlay checks that setters preserve the node operation, signed frame offset and all unrelated flag bits. The scoped Lean audit passed.

Pinned Go and Lean agree on all 131,072 word and replacement-bit combinations on darwin/arm64. Six independent fixtures reject eight incorrect observations. The reviewer also checks that repeated writes are idempotent and restoring the original bit restores the full flag word. Compilation and downstream interpretation are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-aux-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-aux-flags/review`.
Evidence SHA-256: `5393386a6643164d8618e64717dd801eb2c88f796d5cf30b68b6ab26e0e30e78`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `928a714749b141dd5526c1c70522ac5dc49fa62f4e8aa24271b7fd836b32ae8a`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `4647b953d51edd3642f3086b6b3305c267746654ca209bc17cfb59783cc315dd`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `046bc45f8d77789574f9cf5651bf8fa95c0ccc894a7be72e7e20e5fa1d774cde`.

Go delegates to bitset16.set for bit 6. The Lean model sets or clears the same bit and preserves all other metadata bits. The Go fixture additionally checks the Name operation and frame offset.

Pinned Go and Lean agreed with the independent arithmetic oracle on all 131,072 word and replacement pairs on darwin/arm64. Six registered literal fixtures rejected eight changed pair observations. A supplemental exhaustive replay independently rejected the next-bit getter and the no-op setter on 65,536 rows each for every modeled flag.

Previous fingerprint `7d8fa5f6776bea21b0fced7744ff038d1ce18076359bb24aae634d8515fdae7c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
