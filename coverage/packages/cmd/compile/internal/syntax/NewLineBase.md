# Independent review of `cmd/compile/internal/syntax.NewLineBase`

**Verdict: FAITHFUL**

The base preserves its exact anchor and trim flag and independently saturates mapped coordinates; forcing untrimmed changes six observations.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 1,080 fixed and 60,000 generated fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all twelve registered theorem pairs. An independent reviewer control passed six literal input/output fixtures against the pinned package and Lean. A temporary driver build injected one fault per operation and the restored executable passed all six fixtures again.

Fixtures cover nil, file, nested and detached bases, nonnegative relative coordinates, both independent coordinate saturation paths, and known and unknown coordinates. Filename checks use the fixture's fixed names. The model receives opaque base identities and absolute and relative coordinates in the registered scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/position-meta/review
```
Evidence SHA-256: `f06c755902ebb14b77d5e018dc61f18bccaa3131da8cc2f09947f9043b24929c`

## Independent review, 2026-11-28

The constructor retains the supplied anchor, name and trim status and saturates the mapped coordinates. Dropping the trim flag failed all six cases. The pinned native and Lean observations match 1,080 fixed and 60,000 generated position fixtures at seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `b5cb1292ddcc18ddae358363a8c4a94a6de254fe2bd253d1c04bebf722d845e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75c3d53dbfb7c5016ce9fa1bf2aeceb7614c1a284d47a5843564b82064c18949`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90ee9a9c6befb8293f6218817eea4f11b28b91d6c5dd1e16de101a682296a26b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bab40925a83080c97afac8b3d18179324084ad752e9fc478149ca6806a0e082`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dba36ab234af40e7d62227c0188cf2c7a411afdc489ce3b9c369060dd117dcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eedd0c31d50a4f0e779668497e7b4ee13e4cc89ff4eb50b1bdd650dbedc327d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b95d527c5f5b06fb34a327a9ef1370924b7289b7c26ed5393d60d822c926c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6b1da5f9a2c6375016abf33a56836aa32b62e362fb6ee073dfa9a79eb231a00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1247ad7a43892bf3c7ca090107141109efaaa4314739a7e5e8578ee643bf07f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33204adb33414d3c8bf47e942032b78d64d1ff1e0cf61dba9624e823a66c04e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `829df5b2d981327fcf2d75891ca87f2dccc256d7728dda0924241ca7e63a748c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `895dc15f63045578567f64884d31dc7edab7ce4bf6b91beac5925e1803638cd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a2d4c3b0cc0fb7472e69eba775716414908c21ba4c298af2487a181ff4f43e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb54b8e87928bac0a93ceee8e8268bd03ccb568b39a57f65fec4c1d20a6c879d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6de485f5522c501d3b4c607bd9dbf887d63c3a73903c5b85819ae025d9364d26`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
