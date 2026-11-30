# Independent review of `runtime.intstring`

**Verdict: FAITHFUL**

The full signed integer is checked before encoding. A value whose low 32 bits are ASCII A produces replacement bytes. Native checks confirm identity and untouched suffix when a four-byte scratch is supplied.

Pinned Go 1.27.0 and compiled Lean passed 444 fixed and 60,000 sampled rows across the six helpers at seeds 17, 2718 and 65537 on darwin/arm64. Twelve literal controls passed and rejected twelve altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/runes/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/runes/review`.

Evidence SHA-256: `b023fbc654ef56cc2fad6f2c8cf9189be2f53d494fbddce1da6f21de3a9ef87d`
