# Independent review of `archive/zip.Reader.RegisterDecompressor`

**Verdict: FAITHFUL**

Evidence SHA-256: `3b02d8d0f86867f3c292214db353f28686772b3585d743e56d209f9c0eb30ad3`

The method allocates the local map when absent and assigns the supplied callback, including nil, without changing other keys. Treating nil as deletion disagreed with four of eight fixtures. The direct isolation control checks a second reader cannot replace the first reader’s callback.

Pinned Go 1.27.0 on darwin/arm64 and Lean 4.35.0 agree on 864 fixed cases and 60,000 seeded cases at 17, 2718 and 65537. The comparison separates missing entries, typed nil values, identities of nonnil callbacks, and panic categories. The work is scoped to sequential calls and does not model callback internals.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/local-codecs/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/local-codecs/review/main.go
```
