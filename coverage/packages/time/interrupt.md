# Independent review of `time.interrupt`

**Verdict: FAITHFUL**

The pinned Unix implementation sends SIGCHLD to the current process. The private native wrapper confirms delivery through the process signal channel after each call and verifies that the channel is empty before the next one. The Lean model also has the WASI no-signal path. A separate pinned Go 1.27.0 `wasip1/wasm` test ran 16 direct calls through Node v24.18.0 WASI Preview 1. All returned. The test asserted `runtime.GOOS` and `runtime.GOARCH` and used a same-package overlay export of `interrupt`. The WASI compile used `go test -tags=timetzdata -c -overlay <overlay.json> time` to embed the zone database required by the standard-library test initialization.

Pinned Go 1.27.0 and compiled Lean passed the shared suite of 22 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64, including 16 serial signal deliveries for this declaration. Six literal controls passed and rejected six altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/time/native-clock/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/native-clock/review`.

Evidence SHA-256: `8b820d707a26ea65bfd988ee08c4dc1f7e8e90952a8793f5db789dbab90f506e`
