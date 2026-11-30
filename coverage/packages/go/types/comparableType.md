# Independent review of `go/types.comparableType`

**Verdict: FAITHFUL**

Literal controls distinguish ordinary and dynamic interface mode, empty and mixed type-set failures, recursive repeats, first failing struct field, array diagnostic identity and the identity of named and alias visits. A positive preseed suppresses a failing alias traversal and a false preseed is replaced by true after inspection. The model projects underlying shapes and resolved interface sets onto a finite graph.

Pinned Go 1.27.0 and compiled Lean agreed on 14,448 fixture rows on darwin/arm64. Fifteen literal controls passed and rejected fifteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/comparability/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/comparability/review`.

Evidence SHA-256: `214d2d3eedc17341ca69aa4904acc8bf2522b80c9d69a845c8b5cd4d25128dd4`
