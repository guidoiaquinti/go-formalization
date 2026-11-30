# Independent review of `go/types.typeWriter.string`

**Verdict: FAITHFUL**

The control preserves spaces, comma, semicolon, NUL and malformed bytes exactly in hash mode after an existing prefix, distinguishing it from byte-wise formatting.

Pinned Go 1.27.0 and compiled Lean agreed on 1,747 fixture rows on darwin/arm64. Fifteen literal controls passed and rejected fifteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/writer-bytes/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/writer-bytes/review`.

Evidence SHA-256: `2d520b330a446fe7474edb98cf9de3b433686a3b620a719e992028e2ad034b2b`
