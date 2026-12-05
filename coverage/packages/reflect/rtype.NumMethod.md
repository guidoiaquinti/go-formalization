# Independent review of `reflect.rtype.NumMethod`

**Verdict: FAITHFUL**

The interface branch reads the complete interface method table length. The concrete branch reads the exported slice length and yields zero when its uncommon metadata is absent. The two Lean theorems characterize the selected count for each kind and quantify independently over the unused count. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L628-L642) · [Lean model](../../../lean/GoLean/Reflect/TypeNumMethod.lean)

The scoped comparison passed all 20 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The Go driver uses an in-package bridge to call the exact method with genuine descriptors and checks independently specified counts. Seven additional reviewer cases cover two embedding branches with an ambiguous promoted method, pointer promotion, an interface diamond repeating a hidden method, and an empty interface. An exported-only method count failed two reviewer cases and broke the interface theorem. An all-method count failed four reviewer cases and broke the concrete theorem. [Comparison](../../../difftest/reflect/type-num-method/check.go) · [Reviewer control](../../../difftest/reflect/type-num-method/review/main.go)

The claim covers selecting a count from genuine type metadata. Construction of method sets, invalid descriptors, and enumeration by `Method` are outside the claim.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.NumMethod
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-num-method/review
```

Evidence SHA-256: `4bf9f2d3a625ed008e889cc50124b39e7daedf8ba4a37c89e8eed79482be08fc`
