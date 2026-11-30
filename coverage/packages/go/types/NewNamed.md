# Independent review of `go/types.NewNamed`

**Verdict: FAITHFUL**

Evidence SHA-256: `347391cf9242af85dd2d108f812aff47c63550994b6bb72c9f8dc60e12f6dfe1`

Reviewed pinned Go 1.27.0 `src/go/types/named.go:189,531–549`. The asNamed check runs before the object link is attempted, rejects both a Named and an alias of a Named, and permits the typed-nil Named input because the resolved pointer is nil. The independent rows distinguish no RHS from a typed-nil RHS, preserve a valid alias input as the underlying value, and verify allowNilRHS and the hasUnder and hasMethods flags.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/new-named` matched all 432 rows. The independent control passed ten literal native and Lean cases and rejected ten alternatives. [Independent control](../../../../difftest/go/types/new-named/review/main.go)
