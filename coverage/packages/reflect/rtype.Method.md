# Independent review of `reflect.rtype.Method`

**Verdict: FAITHFUL**

The pinned method delegates interface lookup, bounds-checks the concrete exported table, and prepends the queried receiver type to the selected method signature. The four registered equations characterize the delegated result, both concrete bounds failures, and the complete projected concrete result. Function presence is modeled. Native fixtures check entry identity or invocation behavior on selected methods and the exact panic on concrete bounds failures. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L644-L676) · [Lean model](../../../lean/GoLean/Reflect/TypeMethod.lean)

The differential check passed all 38 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Six reviewer lookups check a variadic pointer method promoted through a struct, its interface signature, and negative and excessive indices on both kinds. The promoted method returns two distinctly typed results, and the reviewer calls it with a real receiver. Omitting the receiver, dropping variadic status, and reversing result order each disagree with the concrete signature and break the concrete theorem. [Comparison](../../../difftest/reflect/type-method/check.go) · [Reviewer control](../../../difftest/reflect/type-method/review/main.go)

The review covers genuine non-nil descriptors. Method-table construction, function entry decoding, and arbitrary function bodies are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Method
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-method/review
```

Evidence SHA-256: `bce8b9b27c231f36dcaaecc93aa674dbb09816e8ec2f5dbff9dc4932461b99ef`
