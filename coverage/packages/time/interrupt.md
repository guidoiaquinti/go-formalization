# Independent review of `time.interrupt`

**Verdict: FAITHFUL**

The pinned Unix implementation sends SIGCHLD to the current process. The private native wrapper confirms delivery through the process signal channel after each call and verifies that the channel is empty before the next one. The Lean model also has the WASI no-signal path. A separate pinned Go 1.27.0 `wasip1/wasm` test ran 16 direct calls through Node v24.18.0 WASI Preview 1. All returned. The test asserted `runtime.GOOS` and `runtime.GOARCH` and used a same-package overlay export of `interrupt`. The WASI compile used `go test -tags=timetzdata -c -overlay <overlay.json> time` to embed the zone database required by the standard-library test initialization.

Pinned Go 1.27.0 and compiled Lean passed the shared suite of 22 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64, including 16 serial signal deliveries for this declaration. Six literal controls passed and rejected six altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/time/native-clock/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/native-clock/review`.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/NativeClock.lean) · [Comparison](../../../difftest/time/native-clock/check.go)

Evidence SHA-256: `105ba3960ffd8557a39d54eaefd9dc98d7b980e285267267657591726c52af02`
