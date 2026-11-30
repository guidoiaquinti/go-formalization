# Independent review of `runtime.slicerunetostring`

**Verdict: FAITHFUL**

The source reserves three additional bytes for the encoder. The controls distinguish 29 and 30 ASCII bytes at the scratch boundary and verify mixed replacement, NUL and four-byte UTF-8 output.

Pinned Go 1.27.0 and compiled Lean passed 444 fixed and 60,000 sampled rows across the six helpers at seeds 17, 2718 and 65537 on darwin/arm64. Twelve literal controls passed and rejected twelve altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/runes/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/runes/review`.

Evidence SHA-256: `75076d8ec9bc11fbbd405d679db94ed71e72c7efbe54e3462b6c5202900ed4e9`
