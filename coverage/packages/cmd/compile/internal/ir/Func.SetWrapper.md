# Independent review of `cmd/compile/internal/ir.Func.SetWrapper`

**Verdict: FAITHFUL**

Inspected the setter mask in pinned Go 1.27.0 `src/cmd/compile/internal/ir/func.go` and the set and clear operations in `bitset.go`. Sets or clears bit 1 of stored Func metadata and preserves every other bit. The registered mask identity passed the scoped Lean kernel audit.

The Darwin/arm64 replay passed all 131,072 combinations of a 16-bit stored word and Boolean for this setter against the native same-package call and compiled Lean. The native harness confirms the node operation also stays unchanged. The independent control sets the target bit in a word with only its high bit set and clears the target bit in an all-ones word. Native repetition also confirms idempotence. Both Go and Lean passed both literal transitions. A no-op mutation and an overwrite that discarded unrelated bits each failed both transitions.

Coverage is limited to stored flag state on a nonnil receiver. Downstream compilation effects are outside scope.

```sh
(cd lean && lake build godiff-compiler-ir-func-flag-setters)
export GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off
go run ./difftest/cmd/compile/internal/ir/func-flag-setters/check.go
go run ./difftest/cmd/compile/internal/ir/func-flag-setters/review/main.go
```

Evidence SHA-256: `921d1c8a2c515971eb8c0614a770ece232543a9e196fdb1dcd06a9f3cc4af69e`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `51b38308afdf56eeb1304e85e5713306f45747403119f39d27aa4be847f52f16`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `8ce92c64cbec60ef485346cfd5a96cc64205798092bab7767df4ed3412183870`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `fa763c422dd4fe605ae687a0e28ea55aeb882fe85a757b64c3c61153de3457aa`.

Go calls bitset16.set with bit 1, setting by OR and clearing by AND-NOT. The Lean mask theorem uses the same bit and preserves the other 15 bits. The same-package Go fixture checks the full word and unchanged node operation.

Pinned Go and Lean agreed with the independent arithmetic oracle on all 131,072 word and replacement pairs on darwin/arm64. The two literal controls for each setter both rejected an update that did nothing and an update that overwrote unrelated bits.

Previous fingerprint `5e540ce418644db2a6d2579b142392fa16b375ef932309cf8cc6a07e8e3ef417`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
