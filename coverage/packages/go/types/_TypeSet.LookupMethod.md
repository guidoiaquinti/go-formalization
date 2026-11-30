# Independent review of `go/types._TypeSet.LookupMethod`

**Verdict: FAITHFUL**

Evidence SHA-256: `0b782639dc3357f2e423ddc16fa8f94687a4d1d4ee1ea6dfd44ab804f3f6ad1e`

Reviewed pinned Go 1.27.0 `src/go/types/typeset.go:62`. Passes the stored method slice, package, name and fold flag directly to methodIndex and preserves the pair. The native fixture calls both functions independently. A separate native case reverses the matching pointers and verifies the selected position/pointer, including nonnil empty path versus nil package.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/go/types/type-set-methods` matched 81,920 rows exhausting the finite fixture combinations. `go run ./difftest/go/types/type-set-methods/review` passed ten independent literal cases and rejected ten alternatives. Additional direct checks cover nil versus empty package paths and reordered first matches. The scope excludes type-set construction, nil method entries and panic payloads. [Independent control](../../../../difftest/go/types/type-set-methods/review/main.go)
