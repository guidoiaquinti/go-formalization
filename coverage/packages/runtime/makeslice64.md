# Independent review of `runtime.makeslice64`

**Verdict: FAITHFUL**

Valid zero-width calls preserve signed 64-bit lengths through MaxInt64. A length and capacity around 2^32 still produce the capacity error on this 64-bit profile. The native bridge independently invokes both entrypoints.

Pinned Go 1.27.0 and compiled Lean agreed on 230 boundary and 180,036 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64 across six declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/slice-allocation/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/slice-allocation/review`.

Evidence SHA-256: `280dbff4c0d6b28395729f1cbca1344cb78717474e300eb39494478b445848cc`
