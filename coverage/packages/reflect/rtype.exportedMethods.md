# Independent review of `reflect.rtype.exportedMethods`

**Verdict: FAITHFUL**

The method yields nil when uncommon metadata is absent. The delegated ABI operation also yields nil at zero exported count. For a positive count it exposes the prefix of the same table with both length and capacity clipped to that count. Lean proves the absent and zero branches, the identity prefix, and the clipped bounds for genuine metadata counts. The Go bridge resolves each returned entry by its address in the source table, so its identities validate shared entries. [Pinned reflect source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L628-L634) · [Pinned ABI source](https://github.com/golang/go/blob/go1.27.0/src/internal/abi/type.go#L238-L250) · [Lean model](../../../lean/GoLean/Reflect/TypeExportedMethods.lean)

The differential check passed all 13 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Four independent controls cover absent metadata, zero exported count with an existing method, and an exported pointer method with hidden methods in both a direct and promoted table. Returning a non-nil empty slice disagreed on one control and broke the zero theorem. Exposing the full table capacity disagreed on two controls and broke the prefix theorem. Copying the prefix disagreed with the observed aliasing on two controls. [Comparison](../../../difftest/reflect/type-exported-methods/check.go) · [Reviewer control](../../../difftest/reflect/type-exported-methods/review/main.go)

The review covers read-only identity and slice bounds for genuine descriptors. Table construction, descriptor layout, and malformed metadata are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.exportedMethods
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-exported-methods/review
```

Evidence SHA-256: `5ae152fbffd435a5dfe2f1a2278fc06c6c48acd38912daa3d49d3f5894d5351a`
