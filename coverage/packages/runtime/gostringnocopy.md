# Independent review of `runtime.gostringnocopy`

**Verdict: FAITHFUL**

A nonempty result aliases the supplied pointer while ending before the first zero. The control distinguishes that backing pointer from a copy and keeps the source stable during the view lifetime.

Pinned Go 1.27.0 and compiled Lean passed 104 fixed and 60,000 sampled rows across the eight helpers at seeds 17, 2718 and 65537 on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/pointer-strings/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/pointer-strings/review`.

Evidence SHA-256: `f75843d47509cf2d5b38abc1c65a6235418162108ebdc99b546f951c13207796`
