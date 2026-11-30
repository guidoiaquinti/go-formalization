# Independent review of `archive/zip.writeHeader`

**Verdict: FAITHFUL**

The source checks the name first, writes the fixed header and variable parts in order, and returns the first sink error. The literal controls distinguish the exact 32-bit ceiling from ZIP64, the uncompressed-first ZIP64 payload order, CRC and size suppression for descriptor entries, and the wrapped total extra length. The overlay also checks unchanged name and extra bytes and direct string-writer dispatch.

The pinned Go 1.27.0 same-package overlay and compiled Lean passed 1,220 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The independent review control passed 15 literal fixtures and rejected 15 altered receipts. The scoped kernel audit passed with the permitted axioms.

Run the [review control](../../../../difftest/archive/zip/raw-header/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/raw-header/review`.

Evidence SHA-256: `353a042ce422054f392aabf5c415d4af24b144027aee7a9e40c4043835d3c1ed`
