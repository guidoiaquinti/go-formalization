# Independent review of `cmd/compile/internal/ir.Func.SetClosureResultsLost`

**Verdict: FAITHFUL**

Inspected the setter mask in pinned Go 1.27.0 `src/cmd/compile/internal/ir/func.go` and the set and clear operations in `bitset.go`. Sets or clears bit 9 of stored Func metadata and preserves every other bit. The registered mask identity passed the scoped Lean kernel audit.

The Darwin/arm64 replay passed all 131,072 combinations of a 16-bit stored word and Boolean for this setter against the native same-package call and compiled Lean. The native harness confirms the node operation also stays unchanged. The independent control sets the target bit in a word with only its high bit set and clears the target bit in an all-ones word. Native repetition also confirms idempotence. Both Go and Lean passed both literal transitions. A no-op mutation and an overwrite that discarded unrelated bits each failed both transitions.

Coverage is limited to stored flag state on a nonnil receiver. Downstream compilation effects are outside scope.

```sh
(cd lean && lake build godiff-compiler-ir-func-flag-setters)
export GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off
go run ./difftest/cmd/compile/internal/ir/func-flag-setters/check.go
go run ./difftest/cmd/compile/internal/ir/func-flag-setters/review/main.go
```

Evidence SHA-256: `51d3307fab8650109bb2903bfcf41f959ced82d5724e2116db8c3b4e2dba0d78`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `dbaceb33ec3f03723b625e2a94fc148149ffd8bfd7166829007b4eb4e5f445aa`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `d25a6fb66bfc66ec692f03d14a64b05adea5e124fe4caa44aa766fca2b30f62c`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `ae2ba09af0645346ffd8782a675a06e964bfa85aec93903344ce88223705d8de`.

Go calls bitset16.set with bit 9, setting by OR and clearing by AND-NOT. The Lean mask theorem uses the same bit and preserves the other 15 bits. The same-package Go fixture checks the full word and unchanged node operation.

Pinned Go and Lean agreed with the independent arithmetic oracle on all 131,072 word and replacement pairs on darwin/arm64. The two literal controls for each setter both rejected an update that did nothing and an update that overwrote unrelated bits.

Previous fingerprint `0670f5b6d796dcc8b489393ea321e47050a664157a345bc8ec33145db759ec45`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
