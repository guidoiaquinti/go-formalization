# Independent review of `text/template/parse.lexer.next`

**Verdict: FAITHFUL**

Evidence SHA-256: `ee6cc73da8cd55ef4c5fd6b41c90091bdd64ac9957b1e027a1f9997348810470`

The four Lean theorems characterize nil receivers, negative cursors, cursors at or beyond the input length, and in-bounds UTF-8 consumption. The in-bounds case advances by the decoder’s width, increments the native line word only on LF, and preserves the previous EOF flag and all other state. At or beyond the end, the source sets EOF without moving the cursor. The comparison exercises the pinned decoder including invalid byte sequences and reads the resulting cursor, line, EOF, and unchanged fields from the actual lexer.

The exact replay passed 51,168 profiles on pinned Go 1.27.0, darwin/arm64. The driver uses 168 fixed cases and 17,000 per PCG seed 17, 103, and 2027, stream 0. The independent Go control reported 0 mismatches for the source, 2 for advancing by one byte instead of rune width, and 2 for clearing sticky EOF when a rune is returned. The control checks both two-byte and four-byte runes, CR and LF, line wraparound and the before-start and end boundaries. Panic payload and concurrent mutation are outside scope.

The comparison selector is `make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=lexer.next`. The control runs with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/text/template/parse/lexer-next-ignore/review/main.go`.

[Model](../../../../../lean/GoLean/Text/Template/Parse/LexerBackupPeek.lean) · [Comparison](../../../../../difftest/text/template/parse/lexer-next-ignore/check.go) · [Control](../../../../../difftest/text/template/parse/lexer-next-ignore/review/main.go)
