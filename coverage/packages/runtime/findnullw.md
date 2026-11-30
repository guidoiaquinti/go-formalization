# Independent review of `runtime.findnullw`

**Verdict: FAITHFUL**

The routine counts uint16 units before the first zero. The control distinguishes a zero between nonzero units and two surrogate units from their potential interpretation as one Unicode character.

Pinned Go 1.27.0 and compiled Lean passed 104 fixed and 60,000 sampled rows across the eight helpers at seeds 17, 2718 and 65537 on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/pointer-strings/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/pointer-strings/review`.

Evidence SHA-256: `269d26a8e60a0b9f52f9a2cbf9f1ca48ab04c54aeacc7c8dad27f5d18f8b9fb5`
