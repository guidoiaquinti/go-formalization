# Independent review of `go/types.typeWriter.error`

**Verdict: FAITHFUL**

The controls require literal angle brackets in the render result and verify hashing raises the exact raw message even with a nil buffer. Native recovery checks that a live buffer remains untouched on panic.

Pinned Go 1.27.0 and compiled Lean agreed on 1,747 fixture rows on darwin/arm64. Fifteen literal controls passed and rejected fifteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/writer-bytes/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/writer-bytes/review`.

Evidence SHA-256: `27146f38433e2eebfe84b4b08e4cf5ade704654ad14c866745ad574f807e5542`
