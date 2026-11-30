# Independent review of `archive/zip.Writer.compressor`

**Verdict: FAITHFUL**

Evidence SHA-256: `7f78cca436e66518a0384a26a95f2e8b7e7a8ee7cf142b02b316dd1a1bd4e014`

The method returns a local nonnil callback before consulting the package registry. A present nil value and an absent local value both fall back. Always using the global table failed five of eight fixtures, including a valid local callback hiding the package type assertion. A separate native control observes both writer identities and the package result.

Pinned Go 1.27.0 on darwin/arm64 and Lean 4.35.0 agree on 864 fixed cases and 60,000 seeded cases at 17, 2718 and 65537. The comparison separates missing entries, typed nil values, identities of nonnil callbacks, and panic categories. The work is scoped to sequential calls and does not model callback internals.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/local-codecs/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/local-codecs/review/main.go
```
