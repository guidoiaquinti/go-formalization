# Independent review of `cmd/compile/internal/ir.Name.Readonly`

**Verdict: FAITHFUL**

Reviewed author commit `4bf1b08` against Go 1.27.0. Reads bit 0 of stored Name metadata. The direct native overlay checks that setters preserve the node operation, signed frame offset and all unrelated flag bits. The scoped Lean audit passed.

Pinned Go and Lean agree on all 131,072 word and replacement-bit combinations on darwin/arm64. Six independent fixtures reject eight incorrect observations. The reviewer also checks that repeated writes are idempotent and restoring the original bit restores the full flag word. Compilation and downstream interpretation are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-aux-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-aux-flags/review`.
Evidence SHA-256: `fbda3f838fdf560405401f1b7cf6a826fbe0d947f981724da8556e6914c37bb3`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `fc884b021fffb9cc7c0951918fff0893cfdb943884884352cffe54d6445548f4`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `09a85956eb72be56c2fccd226e553a1018443e6965c897f78bc73d7ed8d90d8b`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `8ed2af84d38c92fa6ff02578a90879b302c49ab96dbd9761f444e19a62174f06`.

Go tests bit 0 of the stored flag word. The Lean mask theorem reads the same bit; the Go fixture checks it separately from the updated word in the paired observation.

Pinned Go and Lean agreed with the independent arithmetic oracle on all 131,072 word and replacement pairs on darwin/arm64. Six registered literal fixtures rejected eight changed pair observations. A supplemental exhaustive replay independently rejected the next-bit getter and the no-op setter on 65,536 rows each for every modeled flag.

Previous fingerprint `a40d0e61db1efa32a9875ea9e577c24e26e9e27da8e66244c2866d5bbaa9e4c0`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
