# Independent review of `cmd/compile/internal/syntax.Pos.FileBase`

**Verdict: FAITHFUL**

The two-level directive reaches the original file base and the detached directive reaches nil; returning the immediate base changes three observations.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 1,080 fixed and 60,000 generated fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all twelve registered theorem pairs. An independent reviewer control passed six literal input/output fixtures against the pinned package and Lean. A temporary driver build injected one fault per operation and the restored executable passed all six fixtures again.

Fixtures cover nil, file, nested and detached bases, nonnegative relative coordinates, both independent coordinate saturation paths, and known and unknown coordinates. Filename checks use the fixture's fixed names. The model receives opaque base identities and absolute and relative coordinates in the registered scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/position-meta/review
```
Evidence SHA-256: `70e5b8da42c1435f84b67f2503fdc5529698e7ed1910d738e5b0157875ee9e13`

## Independent review, 2026-11-28

The loop follows the anchor bases until a self-root or nil. Returning the immediate base failed three controls. The pinned native and Lean observations match 1,080 fixed and 60,000 generated position fixtures at seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `7699486913f0103f71421d61aee34ebcda423f045a79e237e79683a1e07a2025`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28e474078f65e62d654442ab7ab381d49b85d6767c21721e2e63b3eae594565b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f10f6d7173a063b36c41cf0750a85b3a7ca2babe75c7581dd2d3e3c94ca0c721`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67db823c4980c7cfb55eb5756ab4104304d074bd916afa94b29d24bb7583514e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b405d299b5c9767d7ecc090e8738acd83d6187ff5003dd565932ae0b5a313f86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed019079197ccc23eb3f47498977077faba010753c33d89ba8e8dfd319c4f87a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05167b0051142c9db3184c6e8a98396beb559f49fc77aa80fd1a0d2b32690c25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d4da7d9e44f3688939e5684246ff74a5001c8237cd492c2b1a56d9ad5cd7509`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d27fb1939e8d5f4e27051dcb18509e00c0bd2d4a704b00145d8ebe8f197db87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0877e1e0b95d0c90ed480665ce9e936897d50c232c00feb804aacca7a6205fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0701a88ce7102ba94bed45adcb31d19a184aef5c03a2126cdd213cbe0a21411`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98eb5c8fedbf00917493ee32cfd76897e1572cbdf136cd9b5330306d9d0b7ac6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42a61aba823c4c92f0310959f505c3dfd00032f956c19d8c811ea800e98d45d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a04213309a1adba6fa497d10abc18cf643f7d93a7d0f1389035b01419399121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c92a14977578065a15b1a48b3d58bd28c3b0f4516056ccef2408d863054ce570`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
