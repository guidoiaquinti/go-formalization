# Independent review of `runtime.MemProfileRecord.InUseObjects`

**Verdict: FAITHFUL**

Evidence SHA-256: `a9a768778a5e1176910d3409a59a8f5c7ea715ad5253c36e29d10f9893921f52`

The pinned method subtracts the freed object counter from its allocated counterpart using signed 64-bit arithmetic. The Lean theorem equates the model's signed result with the mathematical difference reduced modulo 2⁶⁴ into the signed range. The Go comparison uses an exact integer oracle and checks that the receiver is unchanged. The model covers the returned value. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/runtime/mprof.go#L879-L892) · [Lean model](../../../lean/GoLean/Runtime/MemProfileInUse.lean) · [Comparison](../../../difftest/runtime/mem-profile-in-use/check.go)

The scoped comparison passed 60,081 records with Go 1.27.0 and Lean 4.35.0 on Darwin arm64. It included 81 boundary pairs per method and 20,000 generated records per PCG pair (17, 0), (103, 0), and (2027, 0). The independent control matched Go against six hand-computed records, including signed wraparound in both directions. Adding the counters failed all six records, and swapping the byte and object results failed five. [Control](controls/MemProfileInUse/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=MemProfileRecord.InUseObjects
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/runtime/controls/MemProfileInUse
```
