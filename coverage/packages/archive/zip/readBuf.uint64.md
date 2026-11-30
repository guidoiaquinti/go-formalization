# Independent review of `archive/zip.readBuf.uint64`

**Verdict: FAITHFUL**

Evidence SHA-256: `649a744dd3b41ef8eb13ba2849e21c6d7535670a67da95516ed18e80eb3dd14f`

The source reads 8 visible bytes before advancing the receiver by the same width. It decodes little-endian and leaves the backing unchanged on success or bounds failure. The mutation decoded the bytes in reverse order. The declaration's mutation disagreed with 2 of nine independent fixtures. The native overlay also checks positive-capacity alias identity for the surviving receiver and any returned prefix.

Pinned Go 1.27.0 on darwin/arm64 and Lean 4.35.0 agreed on 597 fixed fixtures and 60,000 samples from seeds 17, 2718 and 65537. The model covers nonnil pointer receivers with legal slice geometry and compares bounds failures by category.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/buffer-primitives/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/buffer-primitives/review/main.go
```
