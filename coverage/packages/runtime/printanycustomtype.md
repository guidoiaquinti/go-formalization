# Independent review of `runtime.printanycustomtype`

**Verdict: FAITHFUL**

The pinned helper emits the runtime name before selecting a printer.
The model's nine equations specify the complete bytes for every
modeled scalar branch. The string equation includes literal quotes
and delegates newline indentation to the separately proved helper.
Signed and unsigned kinds share their respective decimal formatter,
including decimal for the compiler-lowered uintptr case. Complex
printers supply their own parentheses. The Go comparison exercises
genuine named scalar interfaces through the exact pinned entry point.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/runtime/error.go#L265-L308) · [Lean model](../../../lean/GoLean/Runtime/PrintAnyCustomType.lean)

The scoped Go 1.27.0 author comparison passed 60,192 profiles, covering
all seventeen named scalar kinds, 192 boundary cases and PCG seed
pairs (17,0), (103,0) and (2027,0). The default address-bearing case,
interface layout, nil interfaces and output truncation are outside
scope. [Comparison](../../../difftest/runtime/print-any-custom-type/check.go)

The independent reviewer control uses seven literal outputs. Native
Go 1.27.0 darwin/arm64 matched all seven. Dropping indentation,
replacing an invalid byte, using hexadecimal uintptr, losing negative
zero and doubling complex parentheses each failed one fixture.
Omitting the runtime name failed seven.

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=printanycustomtype
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/print-any-custom-type/control
```

[Runnable reviewer control](../../../difftest/runtime/print-any-custom-type/control/main.go) · [Control fixtures](../../../difftest/runtime/print-any-custom-type/control/testdata/review_test.go)

Evidence SHA-256: `c87f81dccd5e6789f25f44f89513d7b74147ad7f317214f8b85f89147632c834`
