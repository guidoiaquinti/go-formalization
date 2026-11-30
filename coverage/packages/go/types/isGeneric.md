# Independent review of `go/types.isGeneric`

**Verdict: FAITHFUL**

Evidence SHA-256: `b09d0b8a20710adb68fe2daccb0ab2d1d0860cb3f2023656827126cd68ef2fc8`

Reviewed pinned Go 1.27.0 `src/go/types/predicates.go:143`. Checks original alias metadata before resolving a named type. A present but empty alias parameter list suffices if the argument list is absent. A present argument list prevents the alias shortcut while leaving the named fallback available. Named types need a declaration object, no installed instance, and a nonzero type-parameter count. Independent native coverage checks that an actual generic signature is excluded.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/go/types/generic-state` matched 209 rows exhausting the finite metadata combinations. `go run ./difftest/go/types/generic-state/review` checked fourteen independently specified rows and rejected fourteen altered decisions. The native generic-signature fixture passed. General checker evaluation is outside scope. [Independent control](../../../../difftest/go/types/generic-state/review/main.go)
