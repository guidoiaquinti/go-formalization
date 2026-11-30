# Independent review of `go/types.Checker.qualifier`

**Verdict: FAITHFUL**

Literal controls check self qualification without allocating the cache, full quoted path for a same-name collision, and deduplication when two package identities share a path. The native replay verifies that later graph mutation does not refresh an initialized cache.

Pinned Go 1.27.0 and compiled Lean agreed on 2,677 exhaustive fixture rows on darwin/arm64 across four declarations. Thirteen literal controls passed and rejected thirteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/package-format/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/package-format/review`.

Evidence SHA-256: `bf00e1e3c878aafccc2719f58de22cc4331258c423bfa5767439b2bd5a04dd43`
