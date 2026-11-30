# Independent review of `go/types.newTypeWriter`

**Verdict: FAITHFUL**

The constructor control checks the retained buffer and qualifier fixture identities and enabled parameter-name flag. Native replay verifies each returned writer and seen map is independent by mutating the first map.

Pinned Go 1.27.0 and compiled Lean agreed on 1,747 fixture rows on darwin/arm64. Fifteen literal controls passed and rejected fifteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/writer-bytes/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/writer-bytes/review`.

Evidence SHA-256: `fcb762500fa0184289ceca896acc9bd9898ba45179dbd60e4ea83d2988082339`
