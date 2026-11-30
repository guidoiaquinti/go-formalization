# Independent review of `runtime.gostringn`

**Verdict: FAITHFUL**

The native copy preserves an embedded NUL and subsequent bytes when the explicit extent includes them. It covers the zero-length case and checks distinct storage for a nonempty result.

Pinned Go 1.27.0 and compiled Lean passed 104 fixed and 60,000 sampled rows across the eight helpers at seeds 17, 2718 and 65537 on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/pointer-strings/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/pointer-strings/review`.

Evidence SHA-256: `98f6fda87ccc7948fb009bd92e3baf96f12982b19006dfd366bc5e5b9207c77b`
