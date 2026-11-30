# Independent review of `archive/zip.readBuf.uint16`

**Verdict: FAITHFUL**

Evidence SHA-256: `850b29a0b4d2f59e3c9c5b3e3b8f9d2fa9789bd838d9558ad4d35f25e87a9012`

The source reads 2 visible bytes before advancing the receiver by the same width. It decodes little-endian and leaves the backing unchanged on success or bounds failure. The mutation decoded the bytes in reverse order. The declaration's mutation disagreed with 4 of nine independent fixtures. The native overlay also checks positive-capacity alias identity for the surviving receiver and any returned prefix.

Pinned Go 1.27.0 on darwin/arm64 and Lean 4.35.0 agreed on 597 fixed fixtures and 60,000 samples from seeds 17, 2718 and 65537. The model covers nonnil pointer receivers with legal slice geometry and compares bounds failures by category.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/buffer-primitives/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/buffer-primitives/review/main.go
```
