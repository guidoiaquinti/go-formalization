# Independent review of `reflect.toType`

**Verdict: FAITHFUL**

The pinned converter returns a nil interface for a nil ABI descriptor. With a genuine nonnil descriptor, it converts the original pointer to `*rtype` and places it in the returned interface. The Lean model distinguishes the nil interface from a populated interface and proves injectivity across descriptor identities. Mapping nil to a populated interface failed both the nil and identity theorems. Compiler storage layout and fabricated pointers remain outside scope. [Pinned converter](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L2822-L2827) · [Pointer conversion](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L756-L758) · [Lean model](../../../lean/GoLean/Reflect/ToType.lean)

All 57 exact Go–Lean profiles and nine independent controls passed on Go 1.27.0 darwin/arm64. The controls verify dynamic type and interface identity with distinct named types having the same underlying type, dynamically built tagged structs, arrays, repeated descriptors, and nil. Returning a typed nil interface for nil failed one witness. Replacing nonnil descriptors with the int descriptor failed six, and collapsing all nonnil results to nil failed eight. The typed nil is used only as a control output and is never dereferenced. [Comparison](../../../difftest/reflect/to-type/check.go) · [Runnable control](../../../difftest/reflect/to-type/control/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=toType
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/to-type/control
```

Evidence SHA-256: `b6aef44720705a14237b795b61741743d67605d38009fc423ff142d7a3cff764`
