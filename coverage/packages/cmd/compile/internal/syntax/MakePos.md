# Independent review of `cmd/compile/internal/syntax.MakePos`

**Verdict: FAITHFUL**

Coordinates above PosMax saturate independently; removing saturation changes two observations.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 1,080 fixed and 60,000 generated fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all twelve registered theorem pairs. An independent reviewer control passed six literal input/output fixtures against the pinned package and Lean. A temporary driver build injected one fault per operation and the restored executable passed all six fixtures again.

Fixtures cover nil, file, nested and detached bases, nonnegative relative coordinates, both independent coordinate saturation paths, and known and unknown coordinates. Filename checks use the fixture's fixed names. The model receives opaque base identities and absolute and relative coordinates in the registered scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/position-meta/review
```
Evidence SHA-256: `451487367e9624ecb73cfb173877efec6864f938e1ccd25042dd929b791f2724`

## Independent review, 2026-11-28

The constructor preserves the passed base and caps both coordinates at PosMax. Omitting saturation failed the two over-limit controls. The pinned native and Lean observations match 1,080 fixed and 60,000 generated position fixtures at seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `eb8d14c713386f6f5aa2bfe37fee9fb61578e8a3e9fa25de0f7fbf75378705a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1be88cbf44522eac415cb6be06046062696b56be5218ae0375aa995c3823a648`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fea60e11460af2b4e213bd6315eb14e0a02a494c8a0dbd781df36e91823cb9c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0b2040c4781a0c6192f685be7e097e5c8a7ec5b97a149b6928c1d276da97ae9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df60174072b263d807207e9ea606270a7cfd48ce5caa1eb39d266173a19da2ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b77cbdb34378a32668b7227a4eda98b141d4d74b621825300bd4fec47feda76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d950e0e1766906c997110b3e97e98fe87eb26ee69ca79ce661df06afd54a4196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a5358042be4d9c2dab5c9054ad917e5cd6fed355f1275b2b382503685511c9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6123ea108f286a301f12c82ad7056d6999a0ba7758a57ca4fef53cd6ead11f2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3235cd6482be04da223ecf314dea49acbb1bf7d9dbb4438b210e3d357b6f3f3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fc9294847c9cef6deba41aa050113834001d3a94d99ae95684fc8f8fea5d851`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac87644020eb62dbc4783a60b6abf6a0de20723d0bf327967e0d34eb47fc65c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4af51df6ee5dc59e132f81af75e733fad0923a7cabc10511b57bfade198c9266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0facbd80e2ed771f4bae00e10496af0bd3c1bbe7bfcb61c0389eadfb1bad69a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a740d1e903d63db8a4ead0aa0731ff467d94da6c57999e5482322304d7bed71c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
