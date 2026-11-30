# Independent review of `encoding/json/v2.isLegacyEmpty`

**Verdict: FAITHFUL**

The controls distinguish negative zero from NaN, an empty allocated slice from a nonempty slice, a nil interface from one containing a typed nil, and zero values of unhandled struct and channel kinds.

Pinned Go 1.27.0 and compiled Lean agreed on 3,328 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/value-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/value-meta/review`.

Evidence SHA-256: `3b2788f5041632319ab0154d2466d65f76f344dabfbd40f063358c72555a860a`
