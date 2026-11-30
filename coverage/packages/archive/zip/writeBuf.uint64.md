# Independent review of `archive/zip.writeBuf.uint64`

**Verdict: FAITHFUL**

Evidence SHA-256: `874776ff5b9976900b60bcd7588f26c6b794ec9aca9796499bccc85a7f83f66f`

The source checks the visible 8-byte destination, writes the low 64 bits in little-endian order and advances by 8. A short slice panics before changing backing bytes or receiver geometry. The mutation reversed the encoded byte order and allowed partial backing updates on a short slice. The declaration's mutation disagreed with 5 of nine independent fixtures. The native overlay also checks positive-capacity alias identity for the surviving receiver and any returned prefix.

Pinned Go 1.27.0 on darwin/arm64 and Lean 4.35.0 agreed on 597 fixed fixtures and 60,000 samples from seeds 17, 2718 and 65537. The model covers nonnil pointer receivers with legal slice geometry and compares bounds failures by category.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/buffer-primitives/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/buffer-primitives/review/main.go
```
