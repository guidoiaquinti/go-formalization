# Independent review of `cmd/compile/internal/syntax.Pos.RelLine`

**Verdict: FAITHFUL**

An anchor at absolute line 10 with mapped line 100 yields line 100 on that line and 101 on the next. Returning the absolute line changes three observations.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 1,080 fixed and 60,000 generated fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all twelve registered theorem pairs. An independent reviewer control passed six literal input/output fixtures against the pinned package and Lean. A temporary driver build injected one fault per operation and the restored executable passed all six fixtures again.

Fixtures cover nil, file, nested and detached bases, nonnegative relative coordinates, both independent coordinate saturation paths, and known and unknown coordinates. Filename checks use the fixture's fixed names. The model receives opaque base identities and absolute and relative coordinates in the registered scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/position-meta/review
```
Evidence SHA-256: `a680d96e5179be2f7ea9a2246e8745665e8bf259fd1844c8fa2914ddbbe93246`

## Independent review, 2026-11-28

The source adds the base line offset to the position relative to its anchor and preserves unknown lines. Using the stored absolute line failed three controls. The pinned native and Lean observations match 1,080 fixed and 60,000 generated position fixtures at seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `b8877c19bf97354d3eb00a8b1773d80812cbaf9928b6b4ebea8bcba4b1ade20f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41ef68ab12d429c88445435aff11d24158913fb2a0172aa0296432fa7a4c8605`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `574e8ecf900a5a16d2ebf297d4f84e6622f5a6d95550a2c05b9b2f0de811c2f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a60455d58e47f4249885c8e428e82d2a7caa217a868c6ca3ab0353e57b2aaf8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7781584a5ad2b25f4020c952e2441b892fc0905e720869825e94f6087b2c366`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0a7aef2034f483d8c5662c56003dc33a22ce2b11d4c34c7f2be7b5db21fb994`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10348596a4c2076b494087727fc418701b1d1a3d280278a1a4a01204d90ddfc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d19424524091daec96fe9cef3fb2c9281c222fb730d81c24970b27c705a0c07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b175269cf69ccbcadda5dee4d6b8da3a0f5a8ee17cca2ac1394ba21fc648e7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4c77d8f229ddbfde7d455af412dcc89dee7a4ccf89e5ac4c728b45baabe4b8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7581581a16833b0eb112660d48d7de17d69382618d6370815ec90febd00fc807`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62940128df46bec2ea153bb730dca374fffe22706c9dfa2e2dfc567389e2c408`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40476704c31fc4ec2f55ba7e289f868580bab6d4a45d6033937e5d9980c3f479`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ffc4b399c1de9cff4e09529d2b063bc42f3e7d0250004a252c260e821fcb560`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `712d09dc3aecda7bb6936e71e290f4e5a43d9500a825ae1622d1e0faa70b6809`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
