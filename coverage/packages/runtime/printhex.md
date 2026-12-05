# Independent review of `runtime.printhex`

**Verdict: FAITHFUL**

Evidence SHA-256: `aafdd50037c04d18955a0c4e4e04693a0a5cfb5bc3ba0f3f551d92167e579379`

The pinned entry point passes a mandatory prefix flag, the current
`minhexdigits` setting, and the original unsigned value to
`printhexopts`. The delegated formatter produces lowercase hexadecimal
digits and pads the digit field before adding the prefix. The model
composes the already reviewed `printhexopts` model with the prefix flag
set. Its prefix theorem ties the complete digit field to the no-prefix
formatter, and its width theorem ties the total length to the two prefix
bytes plus the larger of the natural digit count and requested width.
The Go check observes the exact wrapper under runtime's normal printing
lock and compares all emitted bytes against independently formatted
values. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/runtime/print.go#L188-L210) · [Lean model](../../../lean/GoLean/Runtime/PrintHex.lean) · [Delegated formatter review](printhexopts.md)

The scoped replay on Go 1.27.0 darwin/arm64 passed 60,576 profiles. It
covers all base-16 power boundaries across twelve widths and 20,000
additional inputs per PCG pair (17,0), (103,0), and (2027,0). The width
98 boundary fits exactly with the mandatory prefix. Values are unsigned
64-bit integers. Higher minimum widths and process-level log routing
remain outside scope. [Comparison](../../../difftest/runtime/print-hex/check.go)

The independent reviewer control uses 12 literal output profiles and
asserts these mismatch counts.

| Implementation | Mismatches |
| --- | ---: |
| Pinned helper | 0 |
| Omit the prefix | 12 |
| Count the prefix toward the minimum width | 6 |
| Truncate long values to the requested width | 2 |
| Uppercase the digits | 5 |
| Ignore the requested width | 6 |
| Reverse the digits | 6 |

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=printhex
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/print-hex/control
```

[Runnable reviewer control](../../../difftest/runtime/print-hex/control/main.go) · [Control fixtures](../../../difftest/runtime/print-hex/control/testdata/control_test.go)
