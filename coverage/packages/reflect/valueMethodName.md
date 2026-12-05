# Independent review of `reflect.valueMethodName`

**Verdict: FAITHFUL**

Evidence SHA-256: `a1dbe5699b19cd211291c700ee94bb24c2a08090607056d41283f81bbf772c80`

The pinned helper takes up to five program counters with
`runtime.Callers(1, ...)`, then examines the resulting frames in order.
For these noninlined call chains, the helper's own frame occupies the
first slot. A name qualifies only if it begins with the literal
`reflect.Value.` and the next byte is ASCII A through Z. The helper
returns the first qualifying name or `unknown method`. The Lean model
takes the frame names as input and proves first match, fifth-frame
inclusion, sixth-frame exclusion, and ASCII selection. Its ASCII proof
uses additional synthetic names to establish prefix and empty-suffix
rejection. The native comparison covers the reachable Unicode,
lowercase, and boundary cases with noinline test bridges. Inline expansion
and program counter collection remain outside the modeled scope.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L187-L205) · [Lean model](../../../lean/GoLean/Reflect/ValueMethodName.lean) · [Comparison](../../../difftest/reflect/value-method-name/check.go)

The independent reviewer control runs 12 direct Go call chains, including
an exported pointer-receiver method, a value-receiver method calling that
pointer method, and a chain with only a lowercase method. It asserts the
following mismatch counts.

| Implementation | Mismatches |
| --- | ---: |
| Pinned helper | 0 |
| Choose the last eligible frame | 1 |
| Admit four frames | 1 |
| Admit six frames | 1 |
| Accept Unicode uppercase initials | 2 |
| Accept every nonempty suffix | 4 |
| Include pointer-receiver methods | 2 |

The exact comparison passed nine deterministic call chains and the reviewer
control passed on Go 1.27.0 darwin/arm64. Neither uses random seeds.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=valueMethodName
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/value-method-name/control
```

[Runnable reviewer control](../../../difftest/reflect/value-method-name/control/main.go) · [Control fixtures](../../../difftest/reflect/value-method-name/control/testdata/control_test.go) · [Additional bridges](../../../difftest/reflect/value-method-name/control/testdata/control_export_test.go)
