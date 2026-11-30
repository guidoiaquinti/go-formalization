# Independent review of `archive/zip.compressor`

**Verdict: FAITHFUL**

Evidence SHA-256: `b0345818747e12b16bc8a609db4cf2f1ae0fc2c07c79a0a6357c2cbd7630af65`

The function returns nil on a missing key and asserts the dynamic type of a present interface. A correctly typed nil succeeds with nil, while a wrong type panics. Using a non-panicking type assertion failed three of eight fixtures. The isolated native set-and-restore control also confirms local writer registration leaves the package entry unchanged.

Pinned Go 1.27.0 on darwin/arm64 and Lean 4.35.0 agree on 864 fixed cases and 60,000 seeded cases at 17, 2718 and 65537. The comparison separates missing entries, typed nil values, identities of nonnil callbacks, and panic categories. The work is scoped to sequential calls and does not model callback internals.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/local-codecs/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/local-codecs/review/main.go
```
