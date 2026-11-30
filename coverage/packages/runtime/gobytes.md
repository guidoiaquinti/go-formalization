# Independent review of `runtime.gobytes`

**Verdict: FAITHFUL**

The control checks negative-length rejection for a nil pointer, a nonnil zero-length slice, and copying a requested range that includes a NUL. The overlay checks the exact runtime panic value and reported length and capacity.

Pinned Go 1.27.0 and compiled Lean passed 104 fixed and 60,000 sampled rows across the eight helpers at seeds 17, 2718 and 65537 on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/pointer-strings/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/pointer-strings/review`.

Evidence SHA-256: `35f41b4707dff5ef41d404d052a0feb9e4d240ca8e09be90ccaa5ebc364352a2`
