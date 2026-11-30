# Independent review of `runtime.encoderune`

**Verdict: FAITHFUL**

The encoder preserves its unused destination suffix and writes the replacement bytes for a surrogate. The literal controls include the largest Unicode scalar and a signed rune obtained by narrowing the integer input before the call.

Pinned Go 1.27.0 and compiled Lean passed 444 fixed and 60,000 sampled rows across the six helpers at seeds 17, 2718 and 65537 on darwin/arm64. Twelve literal controls passed and rejected twelve altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/runes/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/runes/review`.

Evidence SHA-256: `7cea6e70335ee2ff75305fb7b663175be19e17af80729fdfa458588e9141cdd1`
