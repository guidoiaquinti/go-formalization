# Independent review of `archive/zip.Writer.RegisterCompressor`

**Verdict: FAITHFUL**

Evidence SHA-256: `15f828936575e5b27814e7175135a341e5c91ab4016b0f42335a8b56dfab7406`

The method assigns the requested key and preserves all other local entries, including an explicit nil installation. Replacing the map on every registration failed six of eight fixtures. The direct isolation control checks both a separate writer and the unaffected package callback.

Pinned Go 1.27.0 on darwin/arm64 and Lean 4.35.0 agree on 864 fixed cases and 60,000 seeded cases at 17, 2718 and 65537. The comparison separates missing entries, typed nil values, identities of nonnil callbacks, and panic categories. The work is scoped to sequential calls and does not model callback internals.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/local-codecs/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/local-codecs/review/main.go
```
