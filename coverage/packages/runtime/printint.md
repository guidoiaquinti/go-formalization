# Independent review of `runtime.printint`

**Verdict: FAITHFUL**

Evidence SHA-256: `89b65f3381cdfa5602d8ae468eef8c38a354be9eeced77e7366c52dd5e153707`

The pinned source converts the signed value to uint64, takes the unsigned magnitude for negatives, formats that magnitude in base ten, and prefixes a minus sign when negative. Unsigned negation preserves the full magnitude of the minimum signed value. The Lean model states both sign branches and gives the exact text for the minimum. The direct Go bridge captures the emitted bytes. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/runtime/print.go#L167-L183) · [Lean model](../../../lean/GoLean/Runtime/PrintInt.lean) · [Comparison](../../../difftest/runtime/print-int/check.go)

The exact check passed 60,625 cases on Go 1.27.0 Darwin arm64. PCG pairs were (17, 0), (103, 0), and (2027, 0). The independent Go control checks eight literal outputs, including both signed extrema, zero, and positive and negative decimal boundaries. A mutant that formats the unsigned conversion directly fails all four negative cases. Stderr routing and panic-time logging are outside scope. [Control](../../../difftest/runtime/print-int/review/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=printint
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/print-int/review
```
