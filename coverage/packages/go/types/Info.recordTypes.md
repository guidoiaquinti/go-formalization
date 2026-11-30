# Independent review of `go/types.Info.recordTypes`

**Verdict: FAITHFUL**

Evidence SHA-256: `f4f2041cdd6dfd7ce1acc85e53d119df87b9eb0ddd8c4465ad018819eb87d3ab`

Reviewed pinned Go 1.27.0 `src/go/types/api.go:330`. The predicate tests whether the Types map is nil. Allocation without entries is enough. Exhaustive fixtures cover allocated-empty and nil maps. The literal case with an allocated-empty Types map rejects a length-based implementation.

On darwin/arm64 the targeted Lean executable built successfully. `go run ./difftest/go/types/info-lookups` compared 1,620 type/object and 324 import rows, exhausting the finite fixture combinations. `go run ./difftest/go/types/info-lookups/review` passed twelve independent literal rows and rejects twelve altered outcomes. Scope covers nonnil Info receivers and import specs, with explicit map and interface fixtures. [Independent control](../../../../difftest/go/types/info-lookups/review/main.go)
