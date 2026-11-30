# Independent review of `encoding/json/v2.wrapErrUnsupported`

**Verdict: FAITHFUL**

Literal controls verify unsupported replacement text, including invalid UTF-8 and NUL bytes, and exercise a doubly wrapped sentinel, a joined chain, and a custom Is matcher. Native checks that the replacement omits the original sentinel chain.

Pinned Go 1.27.0 and compiled Lean agreed on 180 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/error-classes/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/error-classes/review`.

Evidence SHA-256: `1d2edd4471aac0a862f2501dbfaca2fde700fa229bac1fb40005c2810bea24d7`
