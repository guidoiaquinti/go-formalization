# Independent review of `encoding/json/v2.toUnexpectedEOF`

**Verdict: FAITHFUL**

The controls require the exact UnexpectedEOF replacement for the EOF sentinel, and require a wrapped EOF to retain identity. Native verifies both pointer identity and substitute sentinel.

Pinned Go 1.27.0 and compiled Lean agreed on 180 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/error-classes/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/error-classes/review`.

Evidence SHA-256: `3557043880524f5f6b61bd4acd8c8c1408076cbdefd6c376ce257ac1b6642e5d`
