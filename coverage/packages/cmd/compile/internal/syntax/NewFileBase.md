# Independent review of `cmd/compile/internal/syntax.NewFileBase`

**Verdict: FAITHFUL**

The base is self-rooted at line and column one, with the original name and untrimmed state. Detaching the anchor changes six observations.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 1,080 fixed and 60,000 generated fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all twelve registered theorem pairs. An independent reviewer control passed six literal input/output fixtures against the pinned package and Lean. A temporary driver build injected one fault per operation and the restored executable passed all six fixtures again.

Fixtures cover nil, file, nested and detached bases, nonnegative relative coordinates, both independent coordinate saturation paths, and known and unknown coordinates. Filename checks use the fixture's fixed names. The model receives opaque base identities and absolute and relative coordinates in the registered scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/position-meta/review
```
Evidence SHA-256: `ea6bd0beff268b830873a173f3860dad39d6f4b582a50fe491e83ccab76b5f95`

## Independent review, 2026-11-28

The constructor supplies 1:1 with trim false and sets the anchor to itself. Omitting self-rooting failed all six cases. The pinned native and Lean observations match 1,080 fixed and 60,000 generated position fixtures at seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `2ce69a13cb11d809fee5d240feb135ede39dec405d14b4e4597dbb2f24fb6096`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18343985f12846a6108f1d7db26ce028249b699a6a3ee58c60988d2dc2e6e9e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `116c62ab965e46ec2654a4e18a7d3d1ad245d8c5f40c0c6b476f7113f0e87e0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48353c0c8c0379b986fcf07505d6d48a42d4bf7a45c6ba66bd437c286ee0ec81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fa929ff614f31e98fc7cb63117e0d864d86bf146bbb7858a142d7d8a9ca388a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aefa0e101dbce847197aabf36d90f9d5a57d29ed61f4cfdf38750d5d9c447383`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4250bc36c0a263fb925168fd069fdcb7e859cede6194288cc0d9731242add95d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e1051c562e761d08dcd7bd206f7fa85d7028f56a7b2f609122f4cf4c64ca0d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `217f685b5c74c5bc5d15609b7bb716c49efc5f425c80aaeb89e04cf24049af7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `063eba3400e070c40ddf0209dd1366bd3c4030920c9f9b7551fe3a6dec106d9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff5a32dd73593ea5280342c842a8dde97dedf78478b3d73033131a6c8d0af2b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `957a58a4746de85f0c32f3e78db73054b0dbf94d93a42019d7c187b907a3e7fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `386271be16751695d060599969dda8cb966fb19f339d963613ebab72f7090aec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b58ec3db7e68ddb46c3f42093a0fae744b715ad57ff0cff1a680f1aafcf274f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b1a1e0b09fd4e8b5e9a410ff4a5af88a73ef4e1a6e02f93dd6f47cdbace8015`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
