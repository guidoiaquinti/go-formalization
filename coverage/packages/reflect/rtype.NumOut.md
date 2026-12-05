# Independent review of `reflect.rtype.NumOut`

**Verdict: FAITHFUL**

The pinned method checks the type kind, then uses the low fifteen bits
of the packed result count. The model proves that the mask is exactly
reduction modulo 32768 and that the variadic flag leaves any
representable count unchanged. The non-function theorem specifies the
complete panic message for any display name.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L836-L842) · [Packed count](https://github.com/golang/go/blob/go1.27.0/src/internal/abi/type.go#L534-L536) · [Lean model](../../../lean/GoLean/Reflect/TypeNumOut.lean)

The scoped Go 1.27.0 darwin/arm64 comparison passed 235 deterministic
profiles. Exact public calls cover eleven fixed, variadic, named,
generic or method descriptors, 211 synthesized function descriptors
and thirteen non-function cases. The native bridge reads the packed
count from genuine function metadata. Nil Type and descriptor layout
remain outside scope. [Comparison](../../../difftest/reflect/type-num-out/check.go)

The independent reviewer control uses seven literal outcomes,
including variadic zero and counts 127 and 128. The pinned method
had zero mismatches. Leaving the variadic bit set failed three
fixtures. Masking away the eighth result bit failed one. Returning
the input count failed four. Using the type kind in the panic
message failed two.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.NumOut
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-num-out/control
```

[Runnable reviewer control](../../../difftest/reflect/type-num-out/control/main.go) · [Control fixtures](../../../difftest/reflect/type-num-out/control/testdata/review_test.go)

Evidence SHA-256: `2787861b56c79eaa7ec2071bceeb73e11cf29f414cf16d74ed1df2a6ebdfadc7`
