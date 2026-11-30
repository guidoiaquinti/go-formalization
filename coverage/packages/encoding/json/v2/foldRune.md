# Independent review of `encoding/json/v2.foldRune`

**Verdict: FAITHFUL**

The controls require the lowest rune for Kelvin sign, final sigma, long s and sharp s, and preserve a negative rune. The reviewer also checked the four-step orbit bound for every rune index through MaxRune in pinned Go.

Pinned Go 1.27.0 and compiled Lean agreed on 1,080 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/name-fold/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/name-fold/review`.

Evidence SHA-256: `4dabf81b4611d98bf9dbdc85ca83548331641c51247baea032905be590ec4b54`
