# Independent review of `runtime.internal_syscall_gostring`

**Verdict: FAITHFUL**

The wrapper passes the original pointer to gostring. The native control compares raw prefix bytes and checks copied storage for a nonempty result.

Pinned Go 1.27.0 and compiled Lean passed 104 fixed and 60,000 sampled rows across the eight helpers at seeds 17, 2718 and 65537 on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/pointer-strings/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/pointer-strings/review`.

Evidence SHA-256: `21501aac9efff04caebab8844eca0f6257f2f0ddd2ede993301c7f17957b3573`
