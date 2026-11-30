# Independent review of `go/types.stripAnnotations`

**Verdict: FAITHFUL**

Literal controls distinguish shorter, equal-length and longer rebuilt UTF-8 output when malformed bytes accompany subscript digits. They preserve a hash and the adjacent U+208A code point, and verify one replacement per malformed source byte when the rebuilt string is returned.

Pinned Go 1.27.0 and compiled Lean agreed on 5,434 boundary rows and 30,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Eight literal controls passed and rejected eight altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/annotation-text/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/annotation-text/review`.

Evidence SHA-256: `a9e652b7dc615f57cd49d4bd77e7aa5a19d38d67f863b4d346456bbe0065d418`
