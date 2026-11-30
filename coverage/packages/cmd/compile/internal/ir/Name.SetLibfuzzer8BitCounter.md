# Independent review of `cmd/compile/internal/ir.Name.SetLibfuzzer8BitCounter`

**Verdict: FAITHFUL**

Reviewed author commit `4bf1b08` against Go 1.27.0. Sets or clears bit 12 of stored Name metadata and preserves every other bit. The direct native overlay checks that setters preserve the node operation, signed frame offset and all unrelated flag bits. The scoped Lean audit passed.

Pinned Go and Lean agree on all 131,072 word and replacement-bit combinations on darwin/arm64. Six independent fixtures reject eight incorrect observations. The reviewer also checks that repeated writes are idempotent and restoring the original bit restores the full flag word. Compilation and downstream interpretation are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/ir/name-aux-flags/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-aux-flags/review`.
Evidence SHA-256: `5433eeb6bf9eed4bada1917995fcd697346869d65321baacef4c891c2b0f0b7a`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `865e925131d1f56a662538737d33c81028685a7f9365ff677618719d6ab1421b`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `2d181d04733809abe9b7a3617058a79f06f33666f15f69c7797bcdf8d9d92bbc`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `6b726bc4ef56d3c6009d0b7f5f687cf7bbd9b55bd060f3d43982adb0c0052351`.

Go delegates to bitset16.set for bit 12. The Lean model sets or clears the same bit and preserves all other metadata bits. The Go fixture additionally checks the Name operation and frame offset.

Pinned Go and Lean agreed with the independent arithmetic oracle on all 131,072 word and replacement pairs on darwin/arm64. Six registered literal fixtures rejected eight changed pair observations. A supplemental exhaustive replay independently rejected the next-bit getter and the no-op setter on 65,536 rows each for every modeled flag.

Previous fingerprint `ba77d41e35bab4a76e1961a6e65bbc58ac0fe42e85b221bb305893e3d369f906`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
