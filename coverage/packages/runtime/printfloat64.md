# Independent review of `runtime.printfloat64`

**Verdict: FAITHFUL**

Evidence SHA-256: `1766631d2918cd004980ae8e35c5c5104d4fb887bd9239f5883b00ffb6c7f5a6`

The pinned helper passes an empty slice, the original binary64 value,
format `g`, precision −1 and width 64 to `strconv.AppendFloat`, then
writes the returned bytes. The dispatch theorem covers every binary64
carrier and binds the entire output list to that exact choice.
Additional computational theorems check both signed zeros, both
infinities and representative positive and negative NaN carriers.
The shortest-format algorithm is the reused formatter. Its underlying
decimal algorithm has separate comparison evidence and falls outside
the wrapper proof.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/runtime/print.go#L126-L131) · [Lean model](../../../lean/GoLean/Runtime/PrintFloat64.lean) · [Formatter comparison](../../../difftest/internal/strconv/float-format/check.go)

The exact Go 1.27.0 darwin/arm64 comparison passed all 80,492 rows.
It checks both signs, all exponent fields and five fractions, twelve
format-transition inputs, and 60,000 raw carriers at PCG seed pairs
(17,0), (103,0) and (2027,0). The bridge captures the exact helper's
output in the normal 24-byte buffer. Stderr routing and panic-time
logging remain outside scope.
[Comparison](../../../difftest/runtime/print-float64/check.go)

The independent reviewer control uses eleven literal byte expectations,
including the shortest rendering of the first float above 1 and
both extremes of the positive finite range. It asserts these counts.

| Implementation | Mismatches |
| --- | ---: |
| Pinned helper | 0 |
| Use binary32 | 3 |
| Use fixed format | 4 |
| Limit precision to six | 3 |
| Lose negative zero | 1 |
| Append newline | 11 |

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=printfloat64
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/print-float64/control
```

[Runnable reviewer control](../../../difftest/runtime/print-float64/control/main.go) · [Control fixtures](../../../difftest/runtime/print-float64/control/testdata/control_test.go)
