# Independent review of `reflect.Value.Methods`

**Verdict: FAITHFUL**

Evidence SHA-256: `2a96f194e5f947aca9dd79ee91b5916089775b43db8b37d8f2c4b66048e19984`

The pinned method obtains the type and method count eagerly. Its iterator then gets metadata and a bound method at each index, and stops after the first callback that returns false. The Lean model states order and prefix behavior, bound calls and receiver updates for its fixture methods, and separate construction and iteration outcomes. The Go comparison checks full indexed metadata and calls the yielded methods. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L2671-L2692) · [Lean model](../../../lean/GoLean/Reflect/ValueMethodsIter.lean) · [Comparison](../../../difftest/reflect/value-methods-iter/check.go)

The exact check passed 360 deterministic profiles on Go 1.27.0 Darwin arm64. The independent Go control checks three panic timing cases, invokes two ordered bound methods with a shared receiver, and verifies that a false callback suppresses the second visit. Eager nil-interface rejection contradicts both nil construction cases, and dropping receiver updates changes the second result from 14 to 12. The comparison follows the pinned behavior where it differs from the nil-interface documentation. Other method signatures, unexported interface methods, and callback panics remain outside the model. [Control](controls/Value.Methods/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Value.Methods
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/reflect/controls/Value.Methods
```
