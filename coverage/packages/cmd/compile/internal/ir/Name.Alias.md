# Independent review of `cmd/compile/internal/ir.Name.Alias`

**Verdict: FAITHFUL**

Reviewed author commit `4bf1b08` against Go 1.27.0. Reads bit 14 of stored Name metadata. The direct native overlay checks that setters preserve the node operation, signed frame offset and all unrelated flag bits. The scoped Lean audit passed.

Pinned Go and Lean agree on all 131,072 word and replacement-bit combinations on darwin/arm64. Six independent fixtures reject eight incorrect observations. The reviewer also checks that repeated writes are idempotent and restoring the original bit restores the full flag word. Compilation and downstream interpretation are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-aux-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-aux-flags/review`.
Evidence SHA-256: `34e130241b132c47ed8968963791ced75bced264147e47e2ad3aaa146e8871b8`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `6cabbae90ee0cfccb90d84784e9f929f51d0feb0becc45ea2758713f1d7181e6`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `2189dfd44324c41f58da21967394d82b356f26cb8a836ebf6147c3161aab2faa`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `a89f89c4eafc9cbd43b8eec09cd1be0d2ba9f2ff08c89760357ca00d5b261799`.

Go tests bit 14 of the stored flag word. The Lean mask theorem reads the same bit; the Go fixture checks it separately from the updated word in the paired observation.

Pinned Go and Lean agreed with the independent arithmetic oracle on all 131,072 word and replacement pairs on darwin/arm64. Six registered literal fixtures rejected eight changed pair observations. A supplemental exhaustive replay independently rejected the next-bit getter and the no-op setter on 65,536 rows each for every modeled flag.

Previous fingerprint `93e88ccebd817dd095ec2adf9b09a16f72cf3fcb8a5a8ba5e7924c3569ae890f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
