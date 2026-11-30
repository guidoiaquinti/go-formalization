# Independent review of `runtime.slicecopy`

**Verdict: FAITHFUL**

The controls preserve the element count for zero-width copies, verify the single-byte transfer, and distinguish an overlapping width-two copy from a forward overwrite that reads modified bytes.

Pinned Go 1.27.0 and compiled Lean agreed on 230 boundary and 180,036 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64 across six declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/slice-allocation/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/slice-allocation/review`.

Evidence SHA-256: `9df3731c58d27f3aae1b1b4020d0526523ef544b28ef4401d203b38d1f5ace50`
