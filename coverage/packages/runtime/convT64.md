# Independent review of `runtime.convT64`

**Verdict: FAITHFUL**

The literal input 4294967551 stays full width and allocates, even though both narrower boxes use slot 255. Repeated native calls observe reuse in the static range and distinct storage above it.

Pinned Go 1.27.0 and compiled Lean agreed on 128 boundaries and 60,000 seeded rows at seeds 17, 2718 and 65537 on darwin/arm64 across seven declarations. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/interface-boxing/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/interface-boxing/review`.

Evidence SHA-256: `afcdfa5fec8133fc2909627403425e372ec50233e5a4330cf0b050d9cee53cbc`
