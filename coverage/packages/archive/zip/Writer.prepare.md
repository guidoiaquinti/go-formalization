# Independent review of `archive/zip.Writer.prepare`

**Verdict: FAITHFUL**

A live previous writer closes before pointer equality with the last directory header is tested. The control distinguishes a close error from a duplicate error, checks that the previous writer is marked closed before the close attempt returns, and verifies that a matching earlier pointer is allowed. The fixture uses a controlled compressor close with no descriptor write.

The pinned Go 1.27.0 same-package overlay and compiled Lean passed 1,220 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The independent review control passed 15 literal fixtures and rejected 15 altered receipts. The scoped kernel audit passed with the permitted axioms.

Run the [review control](../../../../difftest/archive/zip/raw-header/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/raw-header/review`.

Evidence SHA-256: `8ee1b73842567a7ef49d634fd5f4df5622686ff147c6f435e8f687857c42808e`
