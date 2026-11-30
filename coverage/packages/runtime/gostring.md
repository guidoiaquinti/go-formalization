# Independent review of `runtime.gostring`

**Verdict: FAITHFUL**

The result copies exactly the terminated raw byte prefix, excluding the terminator. The control observes malformed UTF-8 unchanged and checks nonempty copying storage identity.

Pinned Go 1.27.0 and compiled Lean passed 104 fixed and 60,000 sampled rows across the eight helpers at seeds 17, 2718 and 65537 on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/pointer-strings/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/pointer-strings/review`.

Evidence SHA-256: `43a17e33801247466964712849047bbdb249a9eb63094f09c05f4f8167537e62`
