# Independent review of `reflect.Value.panicNotBool`

**Verdict: FAITHFUL**

Evidence SHA-256: `d4fa501acde1863eff02262d0985f3f90534e3341e58cbe42c56a585a2ac0899`

The pinned helper delegates to the kind guard. Bool kinds return normally,
including defined Boolean types and unexported Boolean fields. The guard
constructs a ValueError for other kinds, recording the original kind and
the method name selected by the frame search. The frame search selects an
exported reflect.Value method when it finds one and uses `unknown method`
otherwise. The Lean model takes that selected method as input. Its three
theorems cover a Bool result, a non-Bool result with a selected method, and
a non-Bool result without one. Arbitrary frame layouts and representation
details are outside scope.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L187-L223) · [Bool entry points](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L280-L291) · [Lean model](../../../lean/GoLean/Reflect/PanicNotBool.lean)

The differential uses genuine Go values and directly invokes the private
helper from a package function and an exported Value method. The public
Bool entry point supplies a third comparison route. The Go checks assert
normal return or the actual ValueError's method and kind, using known
route names and independently observed kinds. Each of the theorem branches
is exercised. [Comparison](../../../difftest/reflect/panic-not-bool/check.go)

The independent reviewer control uses 11 values across the three routes
and asserts the following mismatch counts. Its interface cases make the
difference between checking the outer kind and inspecting the dynamic
value observable.

| Implementation | Mismatches |
| --- | ---: |
| Pinned helper and public control | 0 |
| Require exact builtin bool type | 3 |
| Reject a read-only Bool | 3 |
| Erase the selected caller | 14 |
| Report the expected Bool kind in the error | 21 |
| Unwrap interface values before checking the kind | 6 |

The exact comparison passed 93 deterministic profiles and the control
replay passed 33 profiles on Go 1.27.0 darwin/arm64. Neither uses random
seeds.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Value.panicNotBool
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/panic-not-bool/control
```

[Runnable reviewer control](../../../difftest/reflect/panic-not-bool/control/main.go) · [Control fixtures](../../../difftest/reflect/panic-not-bool/control/testdata/control_test.go)
