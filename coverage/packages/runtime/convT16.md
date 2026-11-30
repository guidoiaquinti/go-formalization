# Independent review of `runtime.convT16`

**Verdict: FAITHFUL**

The literal input 65791 converts to 255 and uses table slot 255, unlike the wider variants. The differential also observes fresh storage above the cutoff. Pinned source and the kernel-checked theorem agree on offset six for big endian. The native bridge was run on little endian.

Pinned Go 1.27.0 and compiled Lean agreed on 128 boundaries and 60,000 seeded rows at seeds 17, 2718 and 65537 on darwin/arm64 across seven declarations. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/interface-boxing/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/interface-boxing/review`.

Evidence SHA-256: `afbdb1eec52983084d4f6cf8463fd6c092ddadee1b31f75d8d931dc053dd5d5e`
