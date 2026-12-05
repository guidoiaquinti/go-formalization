# Independent review of `go/types.Const.isDependency`

**Verdict: FAITHFUL**

The pinned declaration at [object.go line 235](https://github.com/golang/go/blob/go1.27.0/src/go/types/object.go#L235) has an empty body. It returns normally without dereferencing, reading or writing its receiver. The polymorphic preservation theorem covers both a typed nil and every represented live receiver state. The independent Go overlay checked three calls on a package-owned string constant containing Unicode and NUL, comparing the original top-level fields after each call, then invoked the same exact method on a typed nil. The registered limits exclude transitive state and initialization graph behavior.

The registered comparison passed 14 deterministic profiles for this method, 42 across the three declarations, on Go 1.27.0 darwin/arm64. The shared six-row reviewer control passed. For this method, returning none for every receiver failed `constIsDependency_preserves`. The altered implementation without its rejected proof also returned 0 for the live receiver control, where Go confirmed the expected 1.

[Model](../../../../lean/GoLean/Go/Types/DependencyMarker.lean) · [Comparison](../../../../difftest/go/types/dependency-marker/check.go) · [Independent control](../../../../difftest/go/types/dependency-marker/review/main.go) · [Native fixture](../../../../difftest/go/types/dependency-marker/testdata/review_dependency_marker_test.go)

Evidence SHA-256: `b3b3a6b0d1d5b8a598044bf15e1026a099dfc2fe8503f357145bcf1710fea60a`
