# Independent review of `runtime.roundupsize`

**Verdict: FAITHFUL**

The literal controls distinguish the 64-bit scan-header change at 512/513, subtract the header from class capacity, verify the small-object cutoff and verify page alignment and guarded unsigned wrap. The exhaustive small-size check independently scans the pinned class table and compares all requests for both scan modes.

Pinned Go 1.27.0 and compiled Lean passed 65,536 exhaustive small-size rows, 93 boundary rows and 75,000 sampled rows across the two helpers at seeds 17, 2718 and 65537 on darwin/arm64. Fifteen literal controls passed and rejected fifteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/slice-capacity/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/slice-capacity/review`.

Evidence SHA-256: `e94f7466e6d20c7185f9a907c61eedede6e817c1faf70dbdef684c5383342eb5`
