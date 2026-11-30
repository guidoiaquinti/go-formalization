# Independent review of `cmd/compile/internal/syntax.Pos.Base`

**Verdict: FAITHFUL**

The exact stored base identity is returned, including a nested line directive; substituting nil changes five observations.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 1,080 fixed and 60,000 generated fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all twelve registered theorem pairs. An independent reviewer control passed six literal input/output fixtures against the pinned package and Lean. A temporary driver build injected one fault per operation and the restored executable passed all six fixtures again.

Fixtures cover nil, file, nested and detached bases, nonnegative relative coordinates, both independent coordinate saturation paths, and known and unknown coordinates. Filename checks use the fixture's fixed names. The model receives opaque base identities and absolute and relative coordinates in the registered scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/position-meta/review
```
Evidence SHA-256: `f09138b369f583fb8d962494dd050804f77ccc82020e85525469c2ec6e833a00`

## Independent review, 2026-11-28

The method returns the immediate stored base. Returning the enclosing file base failed three directive fixtures. The pinned native and Lean observations match 1,080 fixed and 60,000 generated position fixtures at seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `d636bb01615f58ef230fb32eb8c9e4fc975491e3741029a543d07f80b371296c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df2560b772a1555eee8e485e355a250d094f09f1e90030d154b553b4fd588e63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91a9769798c0828ed411df228692d355e969a820a5b09ed27fcc8d51021c77b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01523ba8bf7f9ddf7da53dbb67128e72444ebca3fc0ddcf9b4c873e4ff1e77df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cfb3a689d41f84680ca92772fd1c72cd20580b4f07f660f1904714bedb77f97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `205127db9b538b2e3d550e9047bdf00f722842528706490f515a8b9a9b39ace1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4d9c0a309d8dd4883bd8db4170ed6833293e6b103a49f8d134101a19655749f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d90f07a8bb78ae3b381b3e9e241c5b91969ecd60e354be52ed3fc53f4fc472e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffb67ec893afd4fca04c844b9668a808f6d9d4514bf2eb5ed252b357307493fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `428f3d27564d6d8d3da7c86305caec8901ea67d33b6794033277d2053de939e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05c76e14d6b39f6e4223e90feee7c8a12eb84680ddb40e16ead0c5bade44e78c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c461e2ce1e9d3b34ec1aec64a6e5ec4d0a10f292e9e20642600123921532a8ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57551a853d5a7e6c426e52fe9fba01177cc0aeb7778224a748b3240e27ed54f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `138a65180712f88b8f21fe63336d4b037e8a6f210e089a1186e93868459bc472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3079808001b00e651cf14ebf5098da4b317a9e38b4d2387634e1c48b504e6901`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
