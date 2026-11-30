# Independent review of `runtime.convT`

**Verdict: FAITHFUL**

The scoped positive-width fixture verifies independent storage, scalar copy and exact identity of the retained live pointer. Literal cases distinguish a nil pointer from a live pointer even when the source struct changes after boxing.

Pinned Go 1.27.0 and compiled Lean agreed on 128 boundaries and 60,000 seeded rows at seeds 17, 2718 and 65537 on darwin/arm64 across seven declarations. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/interface-boxing/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/interface-boxing/review`.

Evidence SHA-256: `164b70e10bca66ab25260c7b93fdc284ca07d3562d83e581022998023bd88c5e`
