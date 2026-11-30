# Independent review of `runtime.convTstring`

**Verdict: FAITHFUL**

The empty literal requires the shared zero header. The nonempty case verifies fresh header storage and retained source data identity, including unchanged non-UTF-8 bytes 255 and 0.

Pinned Go 1.27.0 and compiled Lean agreed on 128 boundaries and 60,000 seeded rows at seeds 17, 2718 and 65537 on darwin/arm64 across seven declarations. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/interface-boxing/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/interface-boxing/review`.

Evidence SHA-256: `73cc69d33a784c976134b80fc19cb377372c975613b37cc67e809094ad8c4cbb`
