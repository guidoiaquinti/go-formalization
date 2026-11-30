# Independent review of `go/types.methodIndex`

**Verdict: FAITHFUL**

Evidence SHA-256: `941018fa16a8d01a6aef7b0ca8290c67810defd8dc48e793b81ccd4a43e525db`

Reviewed pinned Go 1.27.0 `src/go/types/lookup.go:664`. Scans in stored order and returns the first matching pointer and position, with (-1,nil) for a miss or blank query. Exact matching distinguishes nil package and empty package paths and accepts distinct package pointers with the same nonnil path. The optional fold uses strings.EqualFold and bypasses package matching. Fixed controls cover Kelvin sign, first-match order, same-path package pointers and blank rejection.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/go/types/type-set-methods` matched 81,920 rows exhausting the finite fixture combinations. `go run ./difftest/go/types/type-set-methods/review` passed ten independent literal cases and rejected ten alternatives. Additional direct checks cover nil versus empty package paths and reordered first matches. The scope excludes type-set construction, nil method entries and panic payloads. [Independent control](../../../../difftest/go/types/type-set-methods/review/main.go)
