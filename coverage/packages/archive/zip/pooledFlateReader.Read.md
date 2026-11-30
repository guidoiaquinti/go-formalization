# Independent review of `archive/zip.pooledFlateReader.Read`

**Verdict: FAITHFUL**

The mutex protects the live reader handle. With a cleared handle the wrapper returns zero and the closed error. The live control distinguishes a positive partial count returned together with the delegate sentinel and checks the bytes delivered to the caller.

Pinned Go 1.27.0 and compiled Lean agreed on 64 fixed and 60,000 sampled rows across both wrappers at seeds 17, 2718 and 65537 on darwin/arm64. The independent control checked seven literal receipts and rejected seven altered outcomes. Dedicated writer checks exercised native byte forwarding and sticky errors beyond the original sampled write domain. The scoped kernel audit passed.

Run the [review control](../../../../difftest/archive/zip/flate-pool-methods/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/flate-pool-methods/review`.

Evidence SHA-256: `64567cc0cfc5e013b2c07129086394d48fe11f4803ed2aea1ba33e8cef8552ce`
