# Independent review of `encoding/json/v2.boolsCompare`

**Verdict: FAITHFUL**

Fixed calls test all four boolean pairs and distinguish the exact negative and positive signs for oppositely ordered results.

Pinned Go 1.27.0 and compiled Lean agreed on 1,080 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/name-fold/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/name-fold/review`.

Evidence SHA-256: `33c00b3cf2579e652408da1b2bc8a97ccba2d4fa636c561bcefba1197a7fa46c`
