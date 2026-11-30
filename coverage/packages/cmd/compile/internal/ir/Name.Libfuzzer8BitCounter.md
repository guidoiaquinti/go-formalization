# Independent review of `cmd/compile/internal/ir.Name.Libfuzzer8BitCounter`

**Verdict: FAITHFUL**

Reviewed author commit `4bf1b08` against Go 1.27.0. Reads bit 12 of stored Name metadata. The direct native overlay checks that setters preserve the node operation, signed frame offset and all unrelated flag bits. The scoped Lean audit passed.

Pinned Go and Lean agree on all 131,072 word and replacement-bit combinations on darwin/arm64. Six independent fixtures reject eight incorrect observations. The reviewer also checks that repeated writes are idempotent and restoring the original bit restores the full flag word. Compilation and downstream interpretation are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-aux-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-aux-flags/review`.
Evidence SHA-256: `9adf411bcacfaf80dc3f5426aaaf2f3bd490be3c7817209614e7d3ef9dd63f34`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `c65a618af02c33a9b44fe939e3184ca072779ab83a9fda8c8a2585b2616a2dbe`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `0f90557853c2f7bbfc73d97e14b45c6eae2f9bcf9d16daebf7bf313eb8f3c90e`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `0628c4199b004329d93cc1b3049d32c7a2ba8490c4e5658b396a9912316967b7`.

Go tests bit 12 of the stored flag word. The Lean mask theorem reads the same bit; the Go fixture checks it separately from the updated word in the paired observation.

Pinned Go and Lean agreed with the independent arithmetic oracle on all 131,072 word and replacement pairs on darwin/arm64. Six registered literal fixtures rejected eight changed pair observations. A supplemental exhaustive replay independently rejected the next-bit getter and the no-op setter on 65,536 rows each for every modeled flag.

Previous fingerprint `4ddb644ebc87911d8ba820997add41332a3f1174ce3716f2466fe52908d43555`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
