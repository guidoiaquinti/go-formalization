# Independent review of `go/types.NewTypeParam`

**Verdict: FAITHFUL**

Evidence SHA-256: `c67f12d15a7d8a021682e418a293afaa4eeb1243f5325942196afff38bb6cecf`

The source records the provided TypeName, starts at index minus one and assigns the object type only if it was unlinked. The native fixtures observe the original link when present and the new link when absent.

I independently replayed the exhaustive pool of 1,470 constructed rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Six fixed Go and Lean fixtures distinguished ten altered observations.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/typeparam-state/review/main.go`.
