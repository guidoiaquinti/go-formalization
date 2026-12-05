# Independent review of `reflect.rtype.Outs`

**Verdict: FAITHFUL**

The pinned source checks the receiver kind at construction and visits the original output slots in index order on each invocation. The Lean theorem quantifies over arbitrary lists of callback scripts and includes the result at the first false callback. The other theorem specifies the exact eager non-function panic. The differential passed 1,358 deterministic profiles with genuine descriptors. Nil or malformed descriptors, callback panics, and raw layout remain outside the claim. [Model](../../../lean/GoLean/Reflect/TypeOuts.lean) · [Comparison](../../../difftest/reflect/type-outs/check.go)

Six independent controls cover four calls on the same iterator using different stop positions, a resultless function, and an eager panic. Distinct defined types with the same underlying type check identity and order. The latter two traversals distinguish a closure that stops after its second invocation. [Runnable control](../../../difftest/reflect/type-outs/review/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Outs
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-outs/review
```

Evidence SHA-256: `60acf425cfe57ea0b3ad27e00f98ca051af1a7a50d855d90fc1386be5965f2ac`
