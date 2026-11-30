# Independent review of `go/types.newTypeHasher`

**Verdict: FAITHFUL**

The controls distinguish a retained context even with a nil buffer from the constructor assertion for a missing context. Native checks exact returned context identity and independently allocated seen maps.

Pinned Go 1.27.0 and compiled Lean agreed on 1,747 fixture rows on darwin/arm64. Fifteen literal controls passed and rejected fifteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/writer-bytes/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/writer-bytes/review`.

Evidence SHA-256: `85a1620e2cfb70af70d979c8345b1ce1c0ac9c28b001e2eb724246590f744c74`
