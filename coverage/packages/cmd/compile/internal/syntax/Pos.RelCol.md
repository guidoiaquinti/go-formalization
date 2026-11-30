# Independent review of `cmd/compile/internal/syntax.Pos.RelCol`

**Verdict: FAITHFUL**

A column increment of eight from the anchor yields mapped column 48 on the anchor line and absolute column 28 on the next. Returning the absolute column throughout changes three observations.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 1,080 fixed and 60,000 generated fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all twelve registered theorem pairs. An independent reviewer control passed six literal input/output fixtures against the pinned package and Lean. A temporary driver build injected one fault per operation and the restored executable passed all six fixtures again.

Fixtures cover nil, file, nested and detached bases, nonnegative relative coordinates, both independent coordinate saturation paths, and known and unknown coordinates. Filename checks use the fixture's fixed names. The model receives opaque base identities and absolute and relative coordinates in the registered scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/position-meta/review
```
Evidence SHA-256: `a9a5f225726d705c638eedd350dc17686a880e2a913e628a07ad11019b65a05f`

## Independent review, 2026-11-28

The source returns zero for an unknown base column, applies the offset on the anchor line, and uses the absolute column on a different line. Using only the absolute column failed three controls. The pinned native and Lean observations match 1,080 fixed and 60,000 generated position fixtures at seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `53eee2a75d31650956a05c71c9cb0ffbd2bd4442f6bc3abc21755aafa6d7d779`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8a3c12ab7da5af61b42535850b5d147ee42fc899f64726d6dcd847325b378bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a9b0bbc197d4e40c832a28422c1d23c30730d606c776c26366ebc88362b5cce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb6b0ca7f4d7cb2378ed41e6197a24b7079da322bb192cb0bfd8fd01009a2698`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a72a31856544cd9185bd20f6d83f55879ca7ca1f9339920441017e7734bbffe1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `854c812f1f810a11160e18fc5ec61f19f301913f1f5203f7cbbff152c7e96482`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b7d270b6a9a3b4accef6fc4a83eca21fba0405d9cd6c13caeb3ad176e699720`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dc67ccc595696ba6f55e8f7a10da6090e1f5dedfab6a8e33e90c7b670f02d05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39c0d292b73104aac0350285952ad4bd2960f2a692e82c216e81667d38ed952f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ed3481128444d4477601ba465b37d6d99605db3769903dfb79ee2acd710b997`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `212d8ee914be4db8e23bb947a53d95dd1d8c9e5852764c212a988d8332fe471e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a88e2257aa8fa78376f5c5cc380406da6c1bdf838d3f4300867776b90323994`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7970c5ece3d9480f4dd2143ca6fff428d03051ef2d1a3062a00b7ee24c142d1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2043d83c3752d2dff2b9824e3795bcdf179f02afe394937d7e0f838ed40c47c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bfd9f140f1a054632aac84b7d6b4c28c6c5353a4e8075b911fb90e59b217aed`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
