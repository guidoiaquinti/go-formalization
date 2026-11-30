# Independent review of `runtime.rawstring`

**Verdict: FAITHFUL**

The returned views have exact logical length and share positive-length backing. The native fixture writes a distinctive pattern through the byte slice before reading the string, and the controls distinguish exact capacity from an allocator-rounded capacity.

Pinned Go 1.27.0 and compiled Lean passed 122 fixed and 60,000 sampled rows across the five helpers at seeds 17, 2718 and 65537 on darwin/arm64. Seven literal controls passed and rejected seven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/runtime/raw-allocation/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/runtime/raw-allocation/review`.

Evidence SHA-256: `c0479435c2fb13ab99468cb2338824e4839febd70ff2462b56b345b433d467c6`
