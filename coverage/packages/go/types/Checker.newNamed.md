# Independent review of `go/types.Checker.newNamed`

**Verdict: FAITHFUL**

Evidence SHA-256: `28fd961a30b05d0ac1e2c3ea719fe28403f31ca754622f196203d0b44fb49ae8`

Reviewed pinned Go 1.27.0 `src/go/types/named.go:326–339`. The checker path stores the supplied object, actual RHS and method slice and does not normalize a named alias. It installs the returned type only when the object link is unset, schedules the exact returned pointer for cleanup after earlier entries with a nonnil checker, and leaves underlying state uninitialized. The literal cases distinguish nil from empty methods, with and without a checker.

On darwin/arm64, the targeted Lean executable built and `go run ./difftest/go/types/new-named` matched all 432 rows. The independent control passed ten literal native and Lean cases and rejected ten alternatives. [Independent control](../../../../difftest/go/types/new-named/review/main.go)
