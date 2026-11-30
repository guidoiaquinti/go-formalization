# Independent review of `runtime.convT32`

**Verdict: FAITHFUL**

The controls distinguish 65791, which allocates, from 4294967551, which converts to 255 and uses the matching static slot. Pinned source and the kernel-checked theorem agree on offset four for big endian. The native bridge was run on little endian.

Pinned Go 1.27.0 and compiled Lean agreed on 128 boundaries and 60,000 seeded rows at seeds 17, 2718 and 65537 on darwin/arm64 across seven declarations. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/interface-boxing/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/interface-boxing/review`.

Evidence SHA-256: `8011d3ff5ab5e99c089557f48a47ad9efdc2c317c32a742d943091d8958e7f61`
