# Independent review of `reflect.rtype.PkgPath`

**Verdict: FAITHFUL**

The pinned method first checks the named flag, then returns the decoded uncommon-metadata package path when present. The Lean equations cover unnamed types regardless of metadata, missing metadata on named types, and unchanged package paths when present. The model treats path lookup as a supplied projection. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L710-L719) · [Lean model](../../../lean/GoLean/Reflect/TypePkgPath.lean)

The differential check passed all 51 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The native fixtures contained 30 unnamed descriptors and 21 named descriptors with uncommon metadata. A named descriptor without uncommon metadata was not observed. Its behavior is established by the Lean theorem and model control only. The independent Go control checked five descriptors including an alias to another package, a multi-segment import path, and an unnamed type with uncommon method metadata. [Go comparison](../../../difftest/reflect/type-pkg-path/check.go) · [Reviewer control](../../../difftest/reflect/type-pkg-path/review/main.go)

All six Lean metadata controls passed. A mutant that ignored the named flag returned `foreign/pkg` for an unnamed modeled descriptor. A mutant that used a nonempty default returned `unknown` when named metadata was missing. The kernel equations and controls rejected both mutants. The restored model passed all controls. Nil types and raw metadata layout are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.PkgPath
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-pkg-path/review
```

Evidence SHA-256: `f3a66ae558a6dc663289932c71d21c2e4aa9909efa83a629f9212bd456177ae1`
