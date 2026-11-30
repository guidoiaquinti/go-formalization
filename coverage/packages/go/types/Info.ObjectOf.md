# Independent review of `go/types.Info.ObjectOf`

**Verdict: FAITHFUL**

Evidence SHA-256: `0cff62d4ad1f2b1dc4a7f33faf5fcebb347025244870327998e1aae0772abac7`

Reviewed pinned Go 1.27.0 `src/go/types/api.go:355`. Defs wins when its object interface is nonnil, including one containing a nil concrete pointer. A nil value in Defs permits a Uses fallback. The native fixture also creates a different identifier pointer with equal text. Fixed controls distinguish the result pointer, typed-nil precedence and nil-interface fallback.

On darwin/arm64 the targeted Lean executable built successfully. `go run ./difftest/go/types/info-lookups` compared 1,620 type/object and 324 import rows, exhausting the finite fixture combinations. `go run ./difftest/go/types/info-lookups/review` passed twelve independent literal rows and rejects twelve altered outcomes. Scope covers nonnil Info receivers and import specs, with explicit map and interface fixtures. [Independent control](../../../../difftest/go/types/info-lookups/review/main.go)
