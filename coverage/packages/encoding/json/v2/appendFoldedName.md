# Independent review of `encoding/json/v2.appendFoldedName`

**Verdict: FAITHFUL**

The raw-byte controls preserve the prefix including its own delimiters or NUL and normalize only the appended input. Repeated invalid UTF-8 lead bytes yield separate replacement characters.

Pinned Go 1.27.0 and compiled Lean agreed on 1,080 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/name-fold/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/name-fold/review`.

Evidence SHA-256: `1bebc3dd9c0ff3a471e2997c31a7d6ff7541133ae570ca87f70e662c6daf2d6d`
