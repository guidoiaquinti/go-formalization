# Independent review of `cmd/compile/internal/syntax.Pos.IsKnown`

**Verdict: FAITHFUL**

A position with line zero and column nine is unknown; testing the column changes one observation.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 1,080 fixed and 60,000 generated fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all twelve registered theorem pairs. An independent reviewer control passed six literal input/output fixtures against the pinned package and Lean. A temporary driver build injected one fault per operation and the restored executable passed all six fixtures again.

Fixtures cover nil, file, nested and detached bases, nonnegative relative coordinates, both independent coordinate saturation paths, and known and unknown coordinates. Filename checks use the fixture's fixed names. The model receives opaque base identities and absolute and relative coordinates in the registered scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/position-meta/review
```
Evidence SHA-256: `d6699606797278fcea973adefb52c890f18afe7f30bc9802fc063bf0057d1b6e`

## Independent review, 2026-11-28

The method checks whether the stored line is positive. Checking the column instead failed the case with unknown line and nonzero column. The pinned native and Lean observations match 1,080 fixed and 60,000 generated position fixtures at seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `0e0bedc23ef66aaf534fce24c3aa3c06f1fcf55cd499e2b9163e63fd0cce0353`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a45cda44f85c7aacd27cc8cb103d8eaca38c7da4e493b0c0ed7b165ac758894`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `855150966a6223189ce58b944b40fb972e41bb06fee030bbe6e27e756f75ff24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad098cad26eac9b8982261b59db8c94993be69c858a49eee51326745ad4fd46b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24af050607320db4919beb651e0a3f6cd4ce93071b30173efd7fe8324b5d361e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23e906a3a571602c3a3d3662628ac1a6a7c4dc7a5dce5347fe57db8fba95aa35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1185a32a0bd36418a3e9db0f19f44a3fb8a8a196adec830d54fbd692768644eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8c04f93003e58ca9257c88eb24f35512a1ec29e4b4e355e0cbc6c4866fa78b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4212af907a74160ca441d179457b9cb206057fca207719677ed119bc6607399`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d9a5268a3a934643e394eb4ecc5c6ba805effa81d99889b26a3866292bc3ea2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95f459498ad372d431c458ba6a9e4a9e57d41dbc09bf5f61fda5e049c566fe78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e86a5d5c32132db9781a85e645a9fbfefe473e3a69db99d553beaacd065e487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77b77cdb18e24ee3c7e7543a4fa8917b41bef61b73d52bd51d8205bbd7f1ec67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ac1620a0c29f82e07a5b5c1b99c686e56557643c27388b958b275ab7b24b214`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a6ea40690fac8a22d8891af2042eb6d32c779437c173fcccd06ad26600ba639`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
