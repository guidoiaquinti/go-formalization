# Independent review of `go/doc/comment.mdPrinter.escape`

**Verdict: FAITHFUL**

Evidence SHA-256: `487046360c5569b03d169d4d46c149259a30394c837d5387a6bc352a4ca0e5ed`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed 53,112 profiles and the registered control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Appends literal Markdown text with LF replaced by space and backslashes before the six pinned markup bytes, preserving other bytes. Clears UnreadByte validity even for empty input. A nil buffer panics and the receiver is unused.

The Go control checked mixed literal bytes, nil receiver behavior, and empty writes. It rejected a source mutation that retained line feeds. The integrated differential comparison passed on Go 1.27.0 darwin/arm64.

Native pinned Go via same-package overlay and compiled Lean compared against independent literal replacements on 53,112 profiles per declaration. Covers every single-byte string and eight fixed examples under all receiver, buffer and prior-read modes, plus 51,000 seeded profiles from PCG seed pairs (17,0), (103,0), and (2027,0).

Models direct literal formatting of arbitrary raw string bytes, including malformed UTF-8. The proof relates flushing unchanged byte spans to exact per-byte substitution. The buffer projection covers its unread bytes, nilness and UnreadByte validity. Buffer capacity, allocation and copied storage are outside scope.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/Escape.lean) · [Comparison](../../../../../difftest/go/doc/comment/escape/check.go) · [Native control](../../../../../difftest/go/doc/comment/escape-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=mdPrinter.escape
```
