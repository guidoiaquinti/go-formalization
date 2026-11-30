# Independent review of `go/types.Tuple.String`

**Verdict: FAITHFUL**

The printer preserves parameter order and prints a name where present. The control includes a typed nil tuple and a mixture of named and unnamed parameters.

Pinned Go 1.27.0 and compiled Lean passed 60,000 generated cases per method on darwin/arm64, with 20,000 per seed for 17, 2718 and 65537, plus nine shared fixed cases. The independent control passed nine literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope is the registered constructor-built acyclic combinations and default qualifier. [Independent control](../../../../difftest/go/types/composite-strings/review/main.go)

Run the control with `go run ./difftest/go/types/composite-strings/review`.

Evidence SHA-256: `d12c79f206ddf7dd20f318851e5268e27f10820e768d71eae7c7ec9994656c0d`

## Independent review, 2026-11-28

The writer retains supplied variable names and renders a typed nil empty tuple as (). The controls reject losing either the name or the empty tuple spelling. The comparison passed on darwin/arm64 with Go 1.27.0, covering 60,000 sampled rows for this declaration at seeds 17, 2718 and 65537. The group also passed nine literal cases and its nine altered outcomes were rejected.

The preceding digest was `310c22d54b6477434f156548619878a39eea3b6279065fd81b82742ef059c82b`.
