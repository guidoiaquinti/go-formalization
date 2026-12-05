# Independent review of `go/types.Var.isDependency`

**Verdict: FAITHFUL**

The pinned declaration at [object.go line 395](https://github.com/golang/go/blob/go1.27.0/src/go/types/object.go#L395) has an empty body. It returns normally without dereferencing, reading or writing its receiver. The polymorphic preservation theorem covers both a typed nil and every represented live receiver state. The independent Go overlay checked three calls on an embedded field with a named type, comparing the original top-level fields after each call, then invoked the same exact method on a typed nil. The registered limits exclude transitive state and initialization graph behavior.

The registered comparison passed 14 deterministic profiles for this method, 42 across the three declarations, on Go 1.27.0 darwin/arm64. The shared six-row reviewer control passed. For this method, returning none for every receiver failed `varIsDependency_preserves`. The altered implementation without its rejected proof also returned 0 for the live receiver control, where Go confirmed the expected 1.

[Model](../../../../lean/GoLean/Go/Types/DependencyMarker.lean) · [Comparison](../../../../difftest/go/types/dependency-marker/check.go) · [Independent control](../../../../difftest/go/types/dependency-marker/review/main.go) · [Native fixture](../../../../difftest/go/types/dependency-marker/testdata/review_dependency_marker_test.go)

Evidence SHA-256: `f46f180e650affab61b8e2d0c6a40ad15c913e0b4183b2037b430395e5e9dcd0`
