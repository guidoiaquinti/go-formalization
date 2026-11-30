# Independent review of `go/types._TypeSet.Method`

**Verdict: FAITHFUL**

Evidence SHA-256: `736d7356d25a584678d98c84adae8c3c8d8508364e10a6380b53413557b6bec7`

Reviewed pinned Go 1.27.0 `src/go/types/typeset.go:59`. Returns the exact pointer indexed in stored order. A negative or out-of-range index panics. The independent cases cover empty, negative and the first out-of-range index after a full seven-entry list, which extends the authored finite matrix.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/go/types/type-set-methods` matched 81,920 rows exhausting the finite fixture combinations. `go run ./difftest/go/types/type-set-methods/review` passed ten independent literal cases and rejected ten alternatives. Additional direct checks cover nil versus empty package paths and reordered first matches. The scope excludes type-set construction, nil method entries and panic payloads. [Independent control](../../../../difftest/go/types/type-set-methods/review/main.go)
