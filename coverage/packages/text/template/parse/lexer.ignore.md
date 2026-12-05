# Independent review of `text/template/parse.lexer.ignore`

**Verdict: FAITHFUL**

Evidence SHA-256: `990940b0f9728758de75292128f7a617f664f728ab44559bdef421a3b1413970`

The valid-slice theorem counts the LF bytes in the half-open interval from start to pos, adds that count at the native integer width, assigns start to pos and records the updated line as startLine. The invalid-slice and nil-receiver theorems correspond to the source panic before any assignment. The native comparison verifies these state updates and the preserved EOF and lexer fields.

The exact replay passed 51,168 profiles on pinned Go 1.27.0, darwin/arm64. The driver uses 168 fixed cases and 17,000 per PCG seed 17, 103, and 2027, stream 0. The independent Go control reported 0 mismatches for the source, 2 for counting from the start of the input instead of the token start, and 4 for preserving the old startLine. It checks empty slices, CR and LF, line wraparound, and reversed slice bounds. Panic payload and concurrent mutation are outside scope.

The comparison selector is `make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=lexer.ignore`. The control runs with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/text/template/parse/lexer-next-ignore/review/main.go`.

[Model](../../../../../lean/GoLean/Text/Template/Parse/LexerNextIgnore.lean) · [Comparison](../../../../../difftest/text/template/parse/lexer-next-ignore/check.go) · [Control](../../../../../difftest/text/template/parse/lexer-next-ignore/review/main.go)
