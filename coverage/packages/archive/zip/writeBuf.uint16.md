# Independent review of `archive/zip.writeBuf.uint16`

**Verdict: FAITHFUL**

Evidence SHA-256: `7e71dff6aa3b76be38ec9f6111c5f3a25ffa05b9e4c3a30862d927c8aed7ee25`

The source checks the visible 2-byte destination, writes the low 16 bits in little-endian order and advances by 2. A short slice panics before changing backing bytes or receiver geometry. The mutation reversed the encoded byte order and allowed partial backing updates on a short slice. The declaration's mutation disagreed with 5 of nine independent fixtures. The native overlay also checks positive-capacity alias identity for the surviving receiver and any returned prefix.

Pinned Go 1.27.0 on darwin/arm64 and Lean 4.35.0 agreed on 597 fixed fixtures and 60,000 samples from seeds 17, 2718 and 65537. The model covers nonnil pointer receivers with legal slice geometry and compares bounds failures by category.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/buffer-primitives/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/buffer-primitives/review/main.go
```
