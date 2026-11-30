# Independent review of `archive/zip.readBuf.sub`

**Verdict: FAITHFUL**

Evidence SHA-256: `78d98db023f9962747a069666b88786760624e31326c8e31a5ae230fd74c30ca`

The prefix reslice retains original capacity and backing identity. Even when the prefix can extend through spare capacity, the second reslice still requires its start within visible length. Size zero preserves nilness. The mutation accepted requests within capacity but beyond the visible slice. The declaration's mutation disagreed with 5 of nine independent fixtures. The native overlay also checks positive-capacity alias identity for the surviving receiver and any returned prefix.

Pinned Go 1.27.0 on darwin/arm64 and Lean 4.35.0 agreed on 597 fixed fixtures and 60,000 samples from seeds 17, 2718 and 65537. The model covers nonnil pointer receivers with legal slice geometry and compares bounds failures by category.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/buffer-primitives/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/buffer-primitives/review/main.go
```
