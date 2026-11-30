# Independent review of `archive/zip.pooledFlateReader.Close`

**Verdict: FAITHFUL**

A live reader closes exactly once, returns the delegate error and clears the handle even when Close fails. A repeated call succeeds, and the fixture checks the exact delegate close count. The verdict covers sequential results and handle state.

Pinned Go 1.27.0 and compiled Lean agreed on 64 fixed and 60,000 sampled rows across both wrappers at seeds 17, 2718 and 65537 on darwin/arm64. The independent control checked seven literal receipts and rejected seven altered outcomes. Dedicated writer checks exercised native byte forwarding and sticky errors beyond the original sampled write domain. The scoped kernel audit passed.

Run the [review control](../../../../difftest/archive/zip/flate-pool-methods/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/flate-pool-methods/review`.

Evidence SHA-256: `2e9456ee57c6e0144f3d17f3de89cf5d02f9cd7abbdec30f3e904226ae640a59`
