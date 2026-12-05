# Independent review of `reflect.canRangeFunc`

**Verdict: FAITHFUL**

Evidence SHA-256: `27e168bf1a08c68ef1ae32c78b43439e2243f5476d1e98c5d4474069526177c8`

The pinned helper requires a function with one callback parameter and no results. The callback must have the requested arity and return exactly the builtin bool type. The encoded return counts also reject variadic forms. The Lean theorem states the complete acceptance condition using public signature metadata. The native fixture checks genuine function descriptors and separately verifies how variadic and named types are classified. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L928-L940) · [Lean model](../../../lean/GoLean/Reflect/CanRangeFunc.lean) · [Comparison](../../../difftest/reflect/can-range-func/check.go)

The exact check passed 1,211 deterministic profiles on Go 1.27.0 Darwin arm64. The independent Go control checks nine literal signature cases. In particular, accepting a defined bool result, ignoring a variadic callback, or rejecting a named callback would change its expected outcomes. ABI layout and callback execution are outside scope. [Control](../../../difftest/reflect/can-range-func/review/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=canRangeFunc
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/reflect/can-range-func/review
```
