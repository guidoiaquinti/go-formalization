# Independent review of `net/url.URL.Parse`

**Verdict: FAITHFUL**

Evidence SHA-256: `b8bb9ea60d219d73e2aa6526dc750da5cfa09f4e97ec58e7f6e6a64a0f4e4640`

Pinned Go calls package-level Parse before accessing the receiver. It returns the original parse error if parsing fails, and otherwise resolves the parsed URL against the receiver. The Lean equations establish the error and success cases. The Go fixture checks exact fields, distinct output identity, preservation of the base, and the typed parse diagnostic. It also checks both a nil base with an absolute reference and a nil base with a relative reference.

Pinned Go and Lean agreed on 4,896 boundary cases and 60,000 sampled cases on darwin/arm64 with seeds 17, 2718 and 65537. All 11 shared reviewer fixtures passed. Returning the parsed reference without resolution failed two fixtures. Accessing the base before calling Parse failed two, including the malformed-reference fixture where the original parse error takes precedence.

```sh
make verify TARGET=net/url
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/net/url/resolve-reference/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
