# Independent review of `cmd/compile/internal/syntax.Pos.Pos`

**Verdict: FAITHFUL**

The position projection preserves base identity and both coordinates; replacing the base with nil changes five observations.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 1,080 fixed and 60,000 generated fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all twelve registered theorem pairs. An independent reviewer control passed six literal input/output fixtures against the pinned package and Lean. A temporary driver build injected one fault per operation and the restored executable passed all six fixtures again.

Fixtures cover nil, file, nested and detached bases, nonnegative relative coordinates, both independent coordinate saturation paths, and known and unknown coordinates. Filename checks use the fixture's fixed names. The model receives opaque base identities and absolute and relative coordinates in the registered scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/position-meta/review
```
Evidence SHA-256: `ef0ad506306d7dfef14f8657bcc3e35005a54554d6c5fdb86e9be1583ab85b74`

## Independent review, 2026-11-28

The method returns the unchanged position including base identity. Returning the zero position failed all six fixtures. The pinned native and Lean observations match 1,080 fixed and 60,000 generated position fixtures at seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `47ffc7ffc674073f1bf2f7e6198291d6371d3b46f25b4fbb632102998fc738e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `232f4a8324bfea94e7dcd606e18c2556240dce251493a4c05b5e5fe164319495`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e096cf3abb43c1b1cfc722a927c91028ec9a99051581e01fba81c102d637392`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32854ff39f1555b048fcbb5dad9a32cc65cba1fb52aebd2f13acb3ca39b8467b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3977c9761a25b180bfaee9391dfce6e1f69b6fdfa3a12aa844c6e0b801af93b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34df3dc99957c40f3054684fb006b9069b9850f52cad17c94d8da0f5e840cd15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `558bb0cd123bfa3809213c3c8e364fc8743a97bc78a8bdcc0ad20478e1929131`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c1c0addf9b4b2e0b889e96c01a14f732ada59894a6ae179f153b04acfc1e8ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7231e191b751d0fccce17da720a3cca8a24b733098c52af248ca34d94803354`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79d7c92962ff93bcc4a001f0cb85cd585a8217ea15e8670f9c3b6323b725339e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d04e46e9c6eb51d0f856c1fdc3c40b693394f6515c9937d1f152d16c3e723e9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bde54b929dfe5a1e6d51327c46efed58d53983d7f5b5355d46a40c2eab9e268b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3074f2f2dc017fd97c0ffcf90d3c6a3e9d894bf9c5262eafb5f0a27397c8767d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33449c4924cd58fa1156fd4ca1f92c494209c1d6f3cf47146b47fefa8164421f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4413ce907843698be317877d61d198974f8ad0226c1d6e1a65911a0fd404273a`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
