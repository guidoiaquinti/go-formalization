# Independent review of `reflect.rtype.Methods`

**Verdict: FAITHFUL**

The pinned method creates an iterator whose index loop starts inside the returned closure. Each traversal begins at index zero, delegates method lookup in increasing index order, and returns after the yield that reports false. The Lean theorem equates every traversal with the prefix ending at the first false decision, or the full method list if callbacks keep going. Reusing the first traversal's decisions on every invocation failed this theorem. [Pinned method](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L957-L965) · [Lean model](../../../lean/GoLean/Reflect/TypeMethods.lean)

All 520 exact in-package Go–Lean profiles passed on Go 1.27.0 darwin/arm64. The independent Go control replayed four traversals each across concrete, interface, and zero-method descriptors. It checked the concrete method signatures and entry PCs against method expressions and specified the interface signatures and hidden-method package path separately. All 12 traversals passed. Ignoring false failed three traversals, retaining the cursor between calls failed six, and reversing the method order failed eight. The scope excludes callback panics, malformed receivers, and the internals of method-table construction. [Comparison](../../../difftest/reflect/type-methods/check.go) · [Runnable control](../../../difftest/reflect/type-methods/control/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Methods
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-methods/control
```

Evidence SHA-256: `b386c2d7f913b5245fcbf3c7f6637c512fca8e3403512b9dd9a0e55af16a9646`
