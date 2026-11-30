# Independent review of `go/types.underIs`

**Verdict: FAITHFUL**

The controls distinguish the underlying component from the original alias and check the tilde case, which supplies the unaliased named type identity. Termination and the nil component are observed separately.

Pinned Go 1.27.0 and compiled Lean agreed on 600 fixture rows on darwin/arm64. Eleven literal controls passed and rejected eleven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/underlying-sequence/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/underlying-sequence/review`.

Evidence SHA-256: `5954e877b3e1bf450ce8bad114aa9ae67a3cbf2cede392b82d4f7d91898eb441`
