# Independent review of `encoding/json/v2.structField.matchFoldedName`

**Verdict: FAITHFUL**

Literal controls cover explicit strict and ignore casing, mixed-case Unicode names and the global option, and a delimiter mismatch when delimiter sensitivity is active.

Pinned Go 1.27.0 and compiled Lean agreed on 1,080 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/name-fold/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/name-fold/review`.

Evidence SHA-256: `19240b32400de0ae8df4de3cb35f8f957e9758c9497afed2a277a1dc0b815c66`
