# Independent review of `runtime.stringStructOf`

**Verdict: FAITHFUL**

The runtime cast preserves the header address, data pointer and length. The controls distinguish nil from a nonnil empty header, and verify a nonempty header at its original address.

Pinned Go 1.27.0 and compiled Lean passed 122 fixed and 60,000 sampled rows across the five helpers at seeds 17, 2718 and 65537 on darwin/arm64. Seven literal controls passed and rejected seven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/raw-allocation/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/raw-allocation/review`.

Evidence SHA-256: `bb91ba6862a5595bbf86b04f86493cd1c6230c07764cdb03292f3bad9a0bde0f`
