# Independent review of `runtime.nextslicecap`

**Verdict: FAITHFUL**

The literal controls distinguish the old-capacity threshold at 255/256, one and multiple smooth-growth steps, request beyond the initial doubling, and signed overflow in both the initial doubling and the recurrence. The oracle computes the recurrence with arbitrary-precision arithmetic and explicitly corrects overflow. The modeled loop has the recorded finite budget.

Pinned Go 1.27.0 and compiled Lean passed 65,536 exhaustive small-size rows, 93 boundary rows and 75,000 sampled rows across the two helpers at seeds 17, 2718 and 65537 on darwin/arm64. Fifteen literal controls passed and rejected fifteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/slice-capacity/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/slice-capacity/review`.

Evidence SHA-256: `3bc9a06b0a0e4a238d4fdcdf6ba2a6f0655bba143ae43571f1fcb4728d358170`
