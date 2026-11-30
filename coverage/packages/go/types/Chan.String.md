# Independent review of `go/types.Chan.String`

**Verdict: FAITHFUL**

The channel printer puts the arrow on the required side and parenthesizes an immediately nested receive-only channel when the outer direction is bidirectional. The control checks the bidirectional and send-only cases with the same element.

Pinned Go 1.27.0 and compiled Lean passed 60,000 generated cases per method on darwin/arm64, with 20,000 per seed for 17, 2718 and 65537, plus nine shared fixed cases. The independent control passed nine literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope is the registered constructor-built acyclic combinations and default qualifier. [Independent control](../../../../difftest/go/types/composite-strings/review/main.go)

Run the control with `go run ./difftest/go/types/composite-strings/review`.

Evidence SHA-256: `b52e24318f53bb604c5fd020043839daf9fd44cc1b377ec8b0f32569476a9c7b`

## Independent review, 2026-11-28

The writer uses direction-specific spelling and disambiguates a receive-only child of a bidirectional channel with parentheses. The control rejects both omitting that pair and inserting it for send-only. The comparison passed on darwin/arm64 with Go 1.27.0, covering 60,000 sampled rows for this declaration at seeds 17, 2718 and 65537. The group also passed nine literal cases and its nine altered outcomes were rejected.

The preceding digest was `a89f1af2c864596a372cbe12c249a4331f07384bb7417ec9a47bb178ffc6ea3b`.
