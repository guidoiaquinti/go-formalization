# Independent review of `runtime.stringtoslicerune`

**Verdict: FAITHFUL**

The runtime counts runes before selecting scratch and zeroes that scratch when selected. Controls distinguish 32 and 33 multibyte runes and verify selected scratch on empty input.

Pinned Go 1.27.0 and compiled Lean passed 444 fixed and 60,000 sampled rows across the six helpers at seeds 17, 2718 and 65537 on darwin/arm64. Twelve literal controls passed and rejected twelve altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/runes/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/runes/review`.

Evidence SHA-256: `8a3303154019f0e2a5a8d636e52373b75acf334936bc629cf219a12ec4b3bf7f`
