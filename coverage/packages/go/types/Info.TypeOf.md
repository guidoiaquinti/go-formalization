# Independent review of `go/types.Info.TypeOf`

**Verdict: FAITHFUL**

Evidence SHA-256: `977279bf36c0388f8f6e58e5e99eb5da2071e08a4f3983e504b6716a491f46dd`

Reviewed pinned Go 1.27.0 `src/go/types/api.go:336`. A present map entry wins even when its Type field is nil. Without a hit, only a nonnil identifier permits an ObjectOf fallback, and calling Type on a typed-nil object can panic. Fixed controls distinguish nil from missing expression entries, force pointer-key identity, and distinguish a typed-nil AST identifier from a live one.

On darwin/arm64 the targeted Lean executable built successfully. `go run ./difftest/go/types/info-lookups` compared 1,620 type/object and 324 import rows, exhausting the finite fixture combinations. `go run ./difftest/go/types/info-lookups/review` passed twelve independent literal rows and rejects twelve altered outcomes. Scope covers nonnil Info receivers and import specs, with explicit map and interface fixtures. [Independent control](../../../../difftest/go/types/info-lookups/review/main.go)
