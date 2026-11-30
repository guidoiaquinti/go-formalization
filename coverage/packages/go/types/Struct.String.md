# Independent review of `go/types.Struct.String`

**Verdict: FAITHFUL**

The printer traverses field order, renders embedded shorthand, and quotes tags. The literal control checks an embedded int with escaped tab and newline followed by an ordinary named field.

Pinned Go 1.27.0 and compiled Lean passed 60,000 generated cases per method on darwin/arm64, with 20,000 per seed for 17, 2718 and 65537, plus nine shared fixed cases. The independent control passed nine literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope is the registered constructor-built acyclic combinations and default qualifier. [Independent control](../../../../difftest/go/types/composite-strings/review/main.go)

Run the control with `go run ./difftest/go/types/composite-strings/review`.

Evidence SHA-256: `802a1cd2581fe7a859f490abf348ed36950d93d937b83523559709e61ac6ee5d`

## Independent review, 2026-11-28

The writer preserves field order and quoted tags and omits a separate label for an embedded field. Including that redundant label fails the literal fixture. The comparison passed on darwin/arm64 with Go 1.27.0, covering 60,000 sampled rows for this declaration at seeds 17, 2718 and 65537. The group also passed nine literal cases and its nine altered outcomes were rejected.

The preceding digest was `e2474dec6790068ae8e5c75c7c48de569ff35d54d7cf620ec0726a2d677797a3`.
