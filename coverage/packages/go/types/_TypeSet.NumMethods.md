# Independent review of `go/types._TypeSet.NumMethods`

**Verdict: FAITHFUL**

Evidence SHA-256: `24e7e2954f5c8958feb7dcbcb37545cb1eb9b6e73c7397290ff67d927be5d79e`

Reviewed pinned Go 1.27.0 `src/go/types/typeset.go:55`. Returns the length of the stored list independently of query or lookup eligibility. The finite matrix includes empty and nonempty method lists and the independent controls include a list of all seven objects.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/go/types/type-set-methods` matched 81,920 rows exhausting the finite fixture combinations. `go run ./difftest/go/types/type-set-methods/review` passed ten independent literal cases and rejected ten alternatives. Additional direct checks cover nil versus empty package paths and reordered first matches. The scope excludes type-set construction, nil method entries and panic payloads. [Independent control](../../../../difftest/go/types/type-set-methods/review/main.go)
