# Independent review of `runtime.makeslice`

**Verdict: FAITHFUL**

The controls distinguish capacity-sized zero storage from length-sized storage, length error precedence when capacity also overflows, and a capacity error when length is valid. The native bridge checks all requested elements for zero values. The Lean byte count is the requested storage size.

Pinned Go 1.27.0 and compiled Lean agreed on 230 boundary and 180,036 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64 across six declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/slice-allocation/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/slice-allocation/review`.

Evidence SHA-256: `61d4d734b4f9a5bf485de32c2991add1ddb999b118720abbc182dc06ff1cfe89`
