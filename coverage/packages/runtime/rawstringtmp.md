# Independent review of `runtime.rawstringtmp`

**Verdict: FAITHFUL**

The source uses supplied scratch through size 32 and allocates independent storage at 33. Literal controls cover both sides, and the native fixture checks untouched scratch bytes when they are outside the returned prefix. The theorem explicitly requires positive length when scratch is selected.

Pinned Go 1.27.0 and compiled Lean passed 122 fixed and 60,000 sampled rows across the five helpers at seeds 17, 2718 and 65537 on darwin/arm64. Seven literal controls passed and rejected seven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/raw-allocation/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/raw-allocation/review`.

Evidence SHA-256: `cdc89b4d936e426288555ea7871d569b6ec33b9a365b3e8625dab54c35a8a249`
