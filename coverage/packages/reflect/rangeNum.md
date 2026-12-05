# Independent review of `reflect.rangeNum`

**Verdict: FAITHFUL**

Evidence SHA-256: `546c9412e2d66edba85081b4f4968869f94fa84d44f3a8e93462540b0fe601aa`

The pinned helper casts the bound to the iteration type before
comparison. It calls the callback on ascending values starting at zero
and returns immediately when the callback returns false. It converts
each value to the target type when that type has a nonempty package
path. The modular-bound theorem expresses the narrowed bound as signed
balanced remainder or unsigned modulus and caps it at the stopping
callback. The named and builtin theorems characterize the ordered
values and the descriptor on every yielded element.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/reflect/iter.go#L11-L29) · [Lean model](../../../lean/GoLean/Reflect/RangeNum.lean)

The exact Go 1.27.0 darwin/arm64 comparison passed all 2,850 profiles.
It crosses fifteen type configurations with twenty signed and eighteen
unsigned bounds and five callback budgets. It checks each yielded
value and type as well as the stopping count. The modeled targets
include all builtin iteration types, three matching named targets, and
one nonmatching builtin descriptor. The comparison observes up to
nine calls per profile. Other named conversion targets and panicking
callbacks remain outside scope.
[Comparison](../../../difftest/reflect/range-num/check.go)

The independent reviewer control uses seven literal observations of
signed eight-bit iteration. It checks value sequences and dynamic
types, including negative inputs that narrow to positive values,
positive inputs that narrow to nonpositive values, and the callback
that declines the first yield. The control asserts these counts.

| Implementation | Mismatches |
| --- | ---: |
| Pinned helper | 0 |
| Skip narrowing the bound | 5 |
| Omit named conversion | 2 |
| Convert to any target type | 1 |
| Yield again after false | 2 |

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rangeNum
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/range-num/control
```

[Runnable reviewer control](../../../difftest/reflect/range-num/control/main.go) · [Control fixtures](../../../difftest/reflect/range-num/control/testdata/control_test.go)
