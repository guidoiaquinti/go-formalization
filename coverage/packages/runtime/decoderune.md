# Independent review of `runtime.decoderune`

**Verdict: FAITHFUL**

The source accepts valid non-ASCII encodings and returns their byte advance. The control distinguishes ASCII from that path, rejects an overlong sequence and verifies modulo-word offset advance from the maximum uint.

Pinned Go 1.27.0 and compiled Lean passed 444 fixed and 60,000 sampled rows across the six helpers at seeds 17, 2718 and 65537 on darwin/arm64. Twelve literal controls passed and rejected twelve altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/runes/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/runes/review`.

Evidence SHA-256: `c28a1c5c2ff2d11d64b0bf1cae4896a44fdffa10f918d5392f205438cb76358e`
