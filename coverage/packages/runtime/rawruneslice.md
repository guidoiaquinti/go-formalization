# Independent review of `runtime.rawruneslice`

**Verdict: FAITHFUL**

The returned length and capacity count runes, while the zeroed extent counts bytes. The controls distinguish a one-rune tail from a one-byte clearing and check the visible tail against the native capacity.

Pinned Go 1.27.0 and compiled Lean passed 122 fixed and 60,000 sampled rows across the five helpers at seeds 17, 2718 and 65537 on darwin/arm64. Seven literal controls passed and rejected seven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/raw-allocation/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/raw-allocation/review`.

Evidence SHA-256: `01e40cdf561ff54fb86115a65afe478f7a02409b589d584ef411e0628dd1dbd5`
