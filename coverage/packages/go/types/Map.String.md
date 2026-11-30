# Independent review of `go/types.Map.String`

**Verdict: FAITHFUL**

The printer renders the key inside brackets and the element afterward. The control distinguishes those positions with a Boolean key and pointer element.

Pinned Go 1.27.0 and compiled Lean passed 60,000 generated cases per method on darwin/arm64, with 20,000 per seed for 17, 2718 and 65537, plus nine shared fixed cases. The independent control passed nine literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope is the registered constructor-built acyclic combinations and default qualifier. [Independent control](../../../../difftest/go/types/composite-strings/review/main.go)

Run the control with `go run ./difftest/go/types/composite-strings/review`.

Evidence SHA-256: `160866a5a7a36f1355729d616d0c9c47dfd958c0dc87e62b6ae9fe8fa72051d5`

## Independent review, 2026-11-28

The writer renders the key in brackets and the element after the brackets. Exchanging the types fails the bool-to-pointer fixture. The comparison passed on darwin/arm64 with Go 1.27.0, covering 60,000 sampled rows for this declaration at seeds 17, 2718 and 65537. The group also passed nine literal cases and its nine altered outcomes were rejected.

The preceding digest was `275502b6f9bfa272e8ad28367b32560c67aa6e6c61985b7a5d10315a52eebd71`.
