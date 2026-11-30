# Independent review of `encoding/json/v2.foldName`

**Verdict: FAITHFUL**

Controls combine ASCII dashes and underscores with Unicode simple folds and verify exact bytes. Sharp s remains a single rune under simple folding.

Pinned Go 1.27.0 and compiled Lean agreed on 1,080 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/name-fold/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/name-fold/review`.

Evidence SHA-256: `e1bd6f7e36c14bf3a7a961f2f38360f2e674bdb76277d2cc8cdeb0c70ae3428c`
