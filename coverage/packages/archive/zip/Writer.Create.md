# Independent review of `archive/zip.Writer.Create`

**Verdict: FAITHFUL**

The pinned wrapper initializes a fresh FileHeader with the original name bytes and Deflate, then forwards the result of CreateHeader. The Lean callback models that request and its unmodified result. Native review fixtures inspect local-header bytes for empty and invalid UTF-8 names, check the directory override to Store, and assert the exact sentinel and nil writer on compressor initialization and prior-entry close failures.

Pinned Go 1.27.0 and compiled Lean passed 40 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The independent control passed five literal fixtures and rejected five altered receipts. The registered theorem passed the scoped kernel audit.

Run the [review control](../../../../difftest/archive/zip/writer-create/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/writer-create/review`.

Evidence SHA-256: `4cf538bc06a59f6c6b68321ac1abf2d8486dd026ac7fcbced98f241d34e0d5d2`
