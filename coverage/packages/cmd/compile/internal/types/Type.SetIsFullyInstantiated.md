# Independent review of `cmd/compile/internal/types.Type.SetIsFullyInstantiated`

**Verdict: FAITHFUL**

The setter replaces bit 6 and preserves all others. The 0x80 and 0xff fixtures retain the unregistered high bit. Dropping that bit changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 512 word and replacement scenarios and four independently derived literal fixtures. The scoped Lean kernel audit passed for all fourteen registered theorem pairs. The restored executable passed after the injected faults.

The model concerns stored bits on a nonnil in-memory receiver. Native also checks preservation of kind. Downstream compiler behavior and caller-maintained invariants are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/type-flags/review
```
Evidence SHA-256: `717e8cd4bc5bbac9b19fd1f649f831a40228b39255144cee662ec369d64a2b44`

A no-op setter fails on the fixed word whose unrelated high bit is set. The four fixed controls matched Go and Lean and rejected fourteen declaration-specific alternatives. The exhaustive 512 finite read and update scenarios per declaration also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `22a65f54ce9a09ff5fbede2e9af79f0f4f9b036fe928c1b0fcf9dfd815e2a9ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77cb3522d6984890429cb5192280f2cb807f7eab6adc8fb5b1bf87e96a8b3172`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16d7375e443d1a714234b381c3d00f6acb41f7b8e3c7855b0af7d23fbd259e67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77220f59fc0a5f81b167dc98e47bebff571be713ad2dd888ab8e8eab2ace2b20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9493e39ad862584faaa8ab4bd91949c31f31958c726ef8fc737a4814d73de71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd6c13c03aadd3536bbae1421d35cfa036895da8ee488022076c341c3393c76e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4da473c866334a95e22b1189e349cc1d0710f2caf2dc899b96838d1b1a9df62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0584734d49c99fb6640bea49f15467c4eb0377e078aec7341a64df3eb45963f`.
