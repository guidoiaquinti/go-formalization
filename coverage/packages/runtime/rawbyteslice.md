# Independent review of `runtime.rawbyteslice`

**Verdict: FAITHFUL**

The native controls assert the allocator-rounded class and the complete zeroed tail, including requested length 9 with capacity 16. The requested prefix is unspecified.

Pinned Go 1.27.0 and compiled Lean passed 122 fixed and 60,000 sampled rows across the five helpers at seeds 17, 2718 and 65537 on darwin/arm64. Seven literal controls passed and rejected seven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/raw-allocation/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/raw-allocation/review`.

Evidence SHA-256: `49e2bbc38413d9e0548065cbc202a7ebd1bb3436575e289a8e870a66fe1c8367`
