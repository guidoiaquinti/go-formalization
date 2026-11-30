# Independent review of `cmd/compile/internal/ir.Func.SetOpenCodedDeferDisallowed`

**Verdict: FAITHFUL**

Inspected the setter mask in pinned Go 1.27.0 `src/cmd/compile/internal/ir/func.go` and the set and clear operations in `bitset.go`. Sets or clears bit 8 of stored Func metadata and preserves every other bit. The registered mask identity passed the scoped Lean kernel audit.

The Darwin/arm64 replay passed all 131,072 combinations of a 16-bit stored word and Boolean for this setter against the native same-package call and compiled Lean. The native harness confirms the node operation also stays unchanged. The independent control sets the target bit in a word with only its high bit set and clears the target bit in an all-ones word. Native repetition also confirms idempotence. Both Go and Lean passed both literal transitions. A no-op mutation and an overwrite that discarded unrelated bits each failed both transitions.

Coverage is limited to stored flag state on a nonnil receiver. Downstream compilation effects are outside scope.

```sh
(cd lean && lake build godiff-compiler-ir-func-flag-setters)
export GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off
go run ./difftest/cmd/compile/internal/ir/func-flag-setters/check.go
go run ./difftest/cmd/compile/internal/ir/func-flag-setters/review/main.go
```

Evidence SHA-256: `38ee1913a4cfe41de82ad058bd467a7911372cf52947fc06a53d4e96b8940c29`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `6bda4af40e38fe261a9795738ee418eeb5867138a9377f7787888b6e593ec768`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `a9227de4b8ac6e55493dac2b83de238182a7dfbd9910c79c0256b37af3950ad2`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `4224687af33f408cbf2961e45ff808c24185d8a4d5b95193caae34a4fcd2a784`.

Go calls bitset16.set with bit 8, setting by OR and clearing by AND-NOT. The Lean mask theorem uses the same bit and preserves the other 15 bits. The same-package Go fixture checks the full word and unchanged node operation.

Pinned Go and Lean agreed with the independent arithmetic oracle on all 131,072 word and replacement pairs on darwin/arm64. The two literal controls for each setter both rejected an update that did nothing and an update that overwrote unrelated bits.

Previous fingerprint `77b0c34c061a4510f0a087a7e29927e74f010e0d83a96e86a8520a2b2fac79d8`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
