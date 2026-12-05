# Independent review of `runtime.printFuncName`

**Verdict: FAITHFUL**

Evidence SHA-256: `f8577cbd9ede33276b1f3847c8fb4d2def165e59e811800bea4e6422cf83143a`

The pinned entry point prints `panic` for exactly `runtime.gopanic` and
otherwise prints the five pieces returned by `funcNamePiecesForPrint`.
The Lean model composes those same pieces and registers theorems for the
panic alias, plain names, and one or two balanced groups. The group theorems
derive the marker replacement from the modeled bracket scan. They preserve
prefix, inter-group text, and suffix, including non-ASCII text. The direct
Go fixture calls `printFuncName` and inspects its goroutine-local buffer.
It gives independently assembled expected strings for all four theorem
shapes, including empty and nested groups and near misses for the panic
alias. Malformed bracket structures and process-level stderr routing are
outside the registered scope. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/runtime/traceback.go#L825) · [Model](../../../lean/GoLean/Runtime/PrintFunctionName.lean) · [Comparison](../../../difftest/runtime/print-function-name/check.go)

The independent reviewer control calls the same exact Go entry point
on 12 selected names. It asserts the following mismatch counts for the
real implementation and altered formatters.

| Implementation | Mismatches |
| --- | ---: |
| Pinned Go | 0 |
| Omit the panic alias | 1 |
| Replace the panic spelling wherever it occurs | 4 |
| Greedily collapse the first opening through the last closing bracket | 3 |
| Treat the first closing bracket as the end of each group | 2 |
| Erase only the first balanced group | 3 |

The exact scoped comparison passed 1,365 deterministic rows and the control
passed on Go 1.27.0 darwin/arm64. Neither uses random seeds.

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=printFuncName
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/print-function-name/control
```

[Runnable reviewer control](../../../difftest/runtime/print-function-name/control/main.go) · [Control fixtures](../../../difftest/runtime/print-function-name/control/testdata/control_test.go)
