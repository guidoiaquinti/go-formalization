# Independent review of `runtime.convTslice`

**Verdict: FAITHFUL**

The literal controls distinguish nil from a nonnil zero-length slice and retain spare capacity on a nonempty slice. The native replay checks header reuse and original data aliasing, including mutation of the live buffer.

Pinned Go 1.27.0 and compiled Lean agreed on 128 boundaries and 60,000 seeded rows at seeds 17, 2718 and 65537 on darwin/arm64 across seven declarations. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/interface-boxing/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/interface-boxing/review`.

Evidence SHA-256: `132613fb86bef21d7c86ffeaebd606eec6160161857f3feacdca70173f4742c4`
