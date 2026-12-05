# Independent review of `reflect.rtype.Elem`

**Verdict: FAITHFUL**

The pinned method obtains the element descriptor for arrays, channels, maps, pointers and slices. The Lean equations establish that all five kinds return the supplied element identity, independent of the map key and display name. Unsupported kinds report the receiver's display name. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L760-L770) · [Lean model](../../../lean/GoLean/Reflect/TypeElem.lean)

The differential check passed all 139 deterministic profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The independent control checked seven cases including same-underlying-type map keys and elements with distinct identities, one-step traversal of nested channels and pointers, and an exact noncomposite panic. A map-key mutant failed the descriptor equations and returned identity 7 where the control expected 31. The restored model passed all control cases. [Go comparison](../../../difftest/reflect/type-elem/check.go) · [Reviewer control](../../../difftest/reflect/type-elem/review/main.go)

The verdict covers genuine type descriptors. Nil types and raw runtime descriptor layout are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Elem
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-elem/review
```

Evidence SHA-256: `b0bca648d433de725547d675bedc134b6c79bc3ab47631a1087189d3184e67b6`
