# Independent review of `cmd/compile/internal/syntax.Pos.Line`

**Verdict: FAITHFUL**

Absolute line is read independently of column and relative mapping; returning column changes six observations.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 1,080 fixed and 60,000 generated fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all twelve registered theorem pairs. An independent reviewer control passed six literal input/output fixtures against the pinned package and Lean. A temporary driver build injected one fault per operation and the restored executable passed all six fixtures again.

Fixtures cover nil, file, nested and detached bases, nonnegative relative coordinates, both independent coordinate saturation paths, and known and unknown coordinates. Filename checks use the fixture's fixed names. The model receives opaque base identities and absolute and relative coordinates in the registered scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/syntax/position-meta/review
```
Evidence SHA-256: `4a75616a9b8e25d53f82ea4dd8e9cfd4a8f4c80fa2d54c9225f784f049b5d74d`

## Independent review, 2026-11-28

The method returns the stored saturated absolute line. Substituting the relative line failed three controls. The pinned native and Lean observations match 1,080 fixed and 60,000 generated position fixtures at seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed using Go 1.27.0.

The preceding digest was `0f4f9863e38073c227a24c4565c7911b1384a32424f6a97bd40bc7c9ba302c07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `257f006f75b1c1d08faa044b1af175d7daf66a042ed5cd1a06b810948293311e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e47fff1f18df8318c2ebd77d46d77723ab2e8dd03dce280cd34c4ef465f310b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d69bedda1269923ff61160e388b22e643d083cb9ec0577b56fadad60e48b509a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e70fb9061ac76d8d1a7270bae52e9f2eb526ba1c4a7a97b1fc6e5345e613b5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b466309d2752cc7db9468296730d5d67f0cef9f1549bd6bd374eaad912e359d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2af26cf7c1bd5e4e19a92f5816f4b8277ab2cfe9f251fddf46cee85f19114c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15e9dc58de8fa40543d5ce240355df8cbc281e600e6a1367a875e8e1b83ac07c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4576b52d7c3d73b7ea4ddce3e0b0d912cd377e7b67eeaea9d93cfe3469b1088a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35bf6ac46a24df13055c3131819ce359be5e144ce3f8ec23507c79f41d80a908`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8576035f6e909776b02fc501091514d91909df06309ec2ba2bdfcf7437fa10e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4eb43845aadfed10ebd18b04670643f82ce2bd5f909e8841fbbc79e6309e0213`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa3f761d0999fd75c0a41fa8afee6c56b19a79b64b2b568737592e7bf0b5cf01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4ed482bcd66ddbd63387675126a4c4b51159a96bd8e5dad3d47e6164053c9bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63e2ffe859616f0334e7a2776dd0077c021c88286da4193c05229f9629667c8d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
