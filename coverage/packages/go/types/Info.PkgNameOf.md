# Independent review of `go/types.Info.PkgNameOf`

**Verdict: FAITHFUL**

Evidence SHA-256: `cac5266817a6b61faf121707b6a833a569086ca79e621b9ed045b3e48abcbdb0`

Reviewed pinned Go 1.27.0 `src/go/types/api.go:368`. A present Name field selects Defs, even for a dot or blank name. An absent Name selects Implicits. A safe type assertion then yields the exact PkgName pointer or nil. Independent cases reject swapped map selection and fallback after a wrong concrete type or typed-nil PkgName.

On darwin/arm64 the targeted Lean executable built successfully. `go run ./difftest/go/types/info-lookups` compared 1,620 type/object and 324 import rows, exhausting the finite fixture combinations. `go run ./difftest/go/types/info-lookups/review` passed twelve independent literal rows and rejects twelve altered outcomes. Scope covers nonnil Info receivers and import specs, with explicit map and interface fixtures. [Independent control](../../../../difftest/go/types/info-lookups/review/main.go)
