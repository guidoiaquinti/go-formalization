# Independent review of `cmd/compile/internal/ir.Name.OpenDeferSlot`

**Verdict: FAITHFUL**

Reviewed author commit `4bf1b08` against Go 1.27.0. Reads bit 11 of stored Name metadata. The direct native overlay checks that setters preserve the node operation, signed frame offset and all unrelated flag bits. The scoped Lean audit passed.

Pinned Go and Lean agree on all 131,072 word and replacement-bit combinations on darwin/arm64. Six independent fixtures reject eight incorrect observations. The reviewer also checks that repeated writes are idempotent and restoring the original bit restores the full flag word. Compilation and downstream interpretation are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-aux-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-aux-flags/review`.
Evidence SHA-256: `98b2fba8b79d70ec885b87bc7f67fe536f7d1913a70671adba45817d24f8acdb`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `14be9cf40073bcbee5f0a51abad6c51632ee673acca6be8ce711e1d54d98cf2b`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `bbcddecb05248cc4e1569dc439566c3df44c31068cf511790fdde626c5671a20`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `701d00f0fa10fa635ae91838339432fc55da94e01abe15fd926a98b98d69c316`.

Go tests bit 11 of the stored flag word. The Lean mask theorem reads the same bit; the Go fixture checks it separately from the updated word in the paired observation.

Pinned Go and Lean agreed with the independent arithmetic oracle on all 131,072 word and replacement pairs on darwin/arm64. Six registered literal fixtures rejected eight changed pair observations. A supplemental exhaustive replay independently rejected the next-bit getter and the no-op setter on 65,536 rows each for every modeled flag.

Previous fingerprint `a02da157297f60096396304035970f8110ad596c392063c07cf967d3df7c5fe0`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
