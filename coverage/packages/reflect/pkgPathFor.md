# Independent review of `reflect.pkgPathFor`

**Verdict: FAITHFUL**

The pinned helper casts a genuine ABI descriptor to its reflective view and delegates package-path selection. Four equations establish the nil panic, empty result for unnamed descriptors, empty result without uncommon metadata, and exact resolved name for a named descriptor with metadata. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L710-L723) · [Lean model](../../../lean/GoLean/Reflect/PkgPathFor.lean)

The differential check passed all 30 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Five reviewer cases cover two named definitions, their unnamed pointer types with nonempty uncommon package metadata, and a nil descriptor. Always returning an empty string contradicted two cases and broke the declared-path theorem. Ignoring namedness contradicted two cases and broke the unnamed theorem. [Comparison](../../../difftest/reflect/pkg-path-for/check.go) · [Reviewer control](../../../difftest/reflect/pkg-path-for/review/main.go)

The named-without-uncommon-metadata branch is proved and had no genuine native witness. Name resolution, layout, and the exact panic payload are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=pkgPathFor
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/pkg-path-for/review
```

Evidence SHA-256: `e62681efbf613830348ee412b7253f381456bc6606c27e714377d390b171cb21`
