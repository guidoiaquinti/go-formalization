# Independent review of `runtime.countrunes`

**Verdict: FAITHFUL**

The count follows Go string range. The control distinguishes a valid two-byte rune from two malformed overlong bytes, each of which contributes a replacement rune.

Pinned Go 1.27.0 and compiled Lean passed 444 fixed and 60,000 sampled rows across the six helpers at seeds 17, 2718 and 65537 on darwin/arm64. Twelve literal controls passed and rejected twelve altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/runes/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/runes/review`.

Evidence SHA-256: `5769c1d3c4a64ae27949c6594d4d0f1d8179bc68e5137cdd10915071716c39f2`
