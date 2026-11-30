# Independent review of `archive/zip.newFlateReader`

**Verdict: FAITHFUL**

Evidence SHA-256: `2d79393b756db9d72a71c9f4e80665e6396ed655d6eac5e5c0f6155adf33bc11`

Reviewed pinned Go 1.27.0 `src/archive/zip/register.go:68`. The declaration type-asserts the pool entry to io.ReadCloser, resets a matching flate.Resetter with the supplied source and a nil dictionary, ignores the error, and returns the same reader inside a fresh wrapper. The pinned control supplies a resetter that records exact arguments and returns a sentinel error; reuse still succeeds. A wrong-type or missing entry creates the fresh decompressor. Pool eviction and a pooled ReadCloser that lacks Reset are outside scope.

On darwin/arm64 the targeted Lean executable built successfully. `go run ./difftest/archive/zip/flate-pool-constructors` compared 48 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. `go run ./difftest/archive/zip/flate-pool-constructors/review` passed six independent native Go and Lean cases and rejected six altered outcomes. [Independent control](../../../../difftest/archive/zip/flate-pool-constructors/review/main.go)
