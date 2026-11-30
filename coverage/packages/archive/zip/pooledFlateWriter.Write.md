# Independent review of `archive/zip.pooledFlateWriter.Write`

**Verdict: FAITHFUL**

The mutex protects the live writer handle. The control checks a cleared wrapper, independently decodes the emitted stream after a successful write of four literal bytes, and checks that an already-failed live flate writer forwards its exact sticky error and count without clearing the handle.

Pinned Go 1.27.0 and compiled Lean agreed on 64 fixed and 60,000 sampled rows across both wrappers at seeds 17, 2718 and 65537 on darwin/arm64. The independent control checked seven literal receipts and rejected seven altered outcomes. Dedicated writer checks exercised native byte forwarding and sticky errors beyond the original sampled write domain. The scoped kernel audit passed.

Run the [review control](../../../../difftest/archive/zip/flate-pool-methods/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/flate-pool-methods/review`.

Evidence SHA-256: `7945abf152e3734bce1b8a9e0a6bef6ca6748431813f67dccdc394830f39f980`
