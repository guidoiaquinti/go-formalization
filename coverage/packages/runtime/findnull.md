# Independent review of `runtime.findnull`

**Verdict: FAITHFUL**

The native control puts the first NUL before, at, and after the end of the initial 4096-byte scan chunk. It distinguishes stopping at the first NUL from terminating at the chunk boundary and observes the nil-pointer case.

Pinned Go 1.27.0 and compiled Lean passed 104 fixed and 60,000 sampled rows across the eight helpers at seeds 17, 2718 and 65537 on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/pointer-strings/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/pointer-strings/review`.

Evidence SHA-256: `adeeccd1410283300683faac896226db35d5a1c151916ac15953085d24355a82`
