# Independent review of `go/types._TypeSet.subsetOf`

**Verdict: FAITHFUL**

The controls distinguish a concrete union from its int-only bound and accept matching terms despite different method sets and comparable flags. Native observations use the pinned private declaration.

Pinned Go 1.27.0 and compiled Lean agreed on 42,632 fixture rows on darwin/arm64. Nine literal controls passed and rejected nine altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/typeset-metadata/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/typeset-metadata/review`.

Evidence SHA-256: `b40063e461d0190e919c36e9844528409d38d2d2423e559bf39bdddd0cd0cd7d`
