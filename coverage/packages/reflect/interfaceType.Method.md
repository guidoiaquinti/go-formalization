# Independent review of `reflect.interfaceType.Method`

**Verdict: FAITHFUL**

The four Lean equations characterize negative and oversized indices, exported entries, and both package path branches for an unexported entry. The projected signature identity and index come from the selected table entry and requested index. The Go comparison checks the full zero result for invalid indices and explicitly checks that `Func` stays invalid for successful lookups. The model omits the constant `Func` field. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L1028-L1044) · [Lean model](../../../lean/GoLean/Reflect/InterfaceMethod.lean)

The differential check passed all 63 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Six reviewer cases exercised a variadic exported signature, a local hidden signature, both inherited hidden methods of `reflect.Type`, and the two nearest out-of-range indices. Returning the empty path for hidden methods disagreed on three controls. Always using the interface owner's path disagreed on the two inherited methods. Both mutations broke the hidden-method theorem. [Comparison](../../../difftest/reflect/interface-method/check.go) · [Reviewer control](../../../difftest/reflect/interface-method/review/main.go)

The review covers genuine non-nil interface descriptors. Method-table construction and descriptor decoding are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=interfaceType.Method
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/interface-method/review
```

Evidence SHA-256: `acc111ce0ae5dd3cc1cbbfce6cb1d2a7f10bf500f322f7b8db451eddc8b617c8`
