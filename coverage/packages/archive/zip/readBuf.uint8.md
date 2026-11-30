# Independent review of `archive/zip.readBuf.uint8`

**Verdict: FAITHFUL**

Evidence SHA-256: `1045d6411d16333528ad9fb15414ba2424ac843e84052c6de3367eeae071c547`

The source reads 1 visible bytes before advancing the receiver by the same width. It decodes little-endian and leaves the backing unchanged on success or bounds failure. The mutation returned the byte without advancing. The declaration's mutation disagreed with 5 of nine independent fixtures. The native overlay also checks positive-capacity alias identity for the surviving receiver and any returned prefix.

Pinned Go 1.27.0 on darwin/arm64 and Lean 4.35.0 agreed on 597 fixed fixtures and 60,000 samples from seeds 17, 2718 and 65537. The model covers nonnil pointer receivers with legal slice geometry and compares bounds failures by category.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/buffer-primitives/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/buffer-primitives/review/main.go
```
