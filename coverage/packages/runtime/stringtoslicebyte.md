# Independent review of `runtime.stringtoslicebyte`

**Verdict: FAITHFUL**

The original bytes are copied into writable storage. Selected scratch has the expected capacity and is zeroed before copying, including on the empty path. The control checks the empty and 31-byte suffixes, verifies that 33 bytes bypass scratch, and verifies that fresh output does not alias the source.

Pinned Go 1.27.0 and compiled Lean passed 1,578 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/byte-string/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/byte-string/review`.

Evidence SHA-256: `f3dad9feff9fa115195a52a5482618e720973498c34207a0dc0549993240d535`
