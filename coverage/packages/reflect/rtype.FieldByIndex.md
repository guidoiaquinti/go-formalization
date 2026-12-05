# Independent review of `reflect.rtype.FieldByIndex`

**Verdict: FAITHFUL**

The pinned public method rejects a nonstruct receiver before inspecting the path. On a struct, an empty path returns a zero field with the receiver Type. A nonempty path selects successive fields, dereferencing one pointer to a struct before each later selection, and returns the last declaration's local offset and singleton index. The repaired proof connects every nonempty public path to an indexed first selection followed by a short-circuiting fold. Its step equations distinguish struct values, pointers to structs, pointers to other types, and scalar fields. [Pinned public method](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L780-L786) · [Pinned traversal](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L1216-L1229) · [Lean model](../../../lean/GoLean/Reflect/TypeFieldByIndex.lean)

The previous review found that a mutation returning empty metadata on a deep public path passed the earlier proofs. The new nonempty-path theorem and the reviewer control reject that mutation. The added struct and scalar step theorems and corresponding controls also reject redirecting an intermediate struct or scalar to the wrong descriptor. The restored model passed all 157 differential profiles and eight independent controls on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The controls include empty paths, exact tagged metadata through pointer and value fields, nested bounds, double-pointer and scalar traversal failures, and receiver panic precedence. [Go comparison](../../../difftest/reflect/type-field-by-index/check.go) · [Reviewer control](../../../difftest/reflect/type-field-by-index/review/main.go)

The scope covers genuine descriptors and read-only index metadata. Nil types, malformed descriptors, and allocation or aliasing of index storage are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.FieldByIndex
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-field-by-index/review
```

Evidence SHA-256: `aebe0c2bb097d46131cb90a3756fdb61eab104bb84a0c22a290fc7d9fdb9440b`
