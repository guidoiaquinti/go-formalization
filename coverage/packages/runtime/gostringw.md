# Independent review of `runtime.gostringw`

**Verdict: FAITHFUL**

Each source code unit is encoded independently before the terminating zero. The controls distinguish two replacements for surrogate units, preservation of a noncharacter scalar, and truncation at the first zero.

Pinned Go 1.27.0 and compiled Lean passed 104 fixed and 60,000 sampled rows across the eight helpers at seeds 17, 2718 and 65537 on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/pointer-strings/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/pointer-strings/review`.

Evidence SHA-256: `256127fbbde1321162aa0684ae7652d7b4444b369a54e403ea5ee2f2c51d27a2`
