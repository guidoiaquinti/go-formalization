# Independent review of `reflect.interfaceType.NumMethod`

**Verdict: FAITHFUL**

The pinned method reads the length of the receiver's full method table. The Lean equations establish that every table entry contributes to the count regardless of visibility and that an absent receiver panics. The exact Go bridge calls the private method for genuine interface descriptors and a typed nil receiver. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L1047) · [Lean model](../../../lean/GoLean/Reflect/InterfaceNumMethod.lean)

The differential check passed all 11 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Five independent controls exercise hidden methods, duplicate inherited declarations, an exported-only interface, an empty table, and a nil receiver. An exported-only count disagreed on two controls and broke both the complete-table and append theorems. Treating nil as an empty table disagreed on one control and broke the nil theorem. [Comparison](../../../difftest/reflect/interface-num-method/check.go) · [Reviewer control](../../../difftest/reflect/interface-num-method/review/main.go)

Method-table construction, descriptor layout, and the exact panic payload are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=interfaceType.NumMethod
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/interface-num-method/review
```

Evidence SHA-256: `280d7788a3151a7495fbab68eca0e78016a3f4873043a1fca43372e8a060a99c`
