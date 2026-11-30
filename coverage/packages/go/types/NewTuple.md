# Independent review of `go/types.NewTuple`

**Verdict: FAITHFUL**

The source returns a nil pointer for no variables and otherwise stores the exact supplied slice. The native control verifies that changing the caller slice after construction becomes visible in At and Variables.

The author scope uses identity tokens and precomputed declaration keys. Native controls observe actual pointer identity, retaining caller slice backing, deterministic callback stopping, and classified panics. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean replayed 6,416 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native alias and iterator replay trace passed. Copying the constructor slices, selecting duplicates by spelling alone, and advancing after the first false callback disagree with the controls for those operations.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/aggregate-types/review
```

Evidence SHA-256: `4852ce1eb9463884daf82c941e5764712895809270771a56393d1a3972cc3ff8`

The current Go 1.27.0 darwin/arm64 replay passed 66,416 Go and Lean rows across seeds 17, 2718 and 65537. Six literal controls passed. Native checks exercise aliasing and iterator stop or restart, including nil and present-empty backing. The constructor order checks distinguish invalid field, duplicate declaration ID and excess-tag failures.

Previous fingerprint `53065ce4fffb89b7e85a2403f45b7eb853fa366c7dd57d483434b1c3af17f8e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cc36d860260ccd63daf9475bfb9925d619af6eae50b2f56c31c12c48344aba6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5f20c948c8674ef45d9bec3647151e7c37ff334a483d7dc6af72b40108a2a75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21aa53d23643ece85390be9449cd3f4f1a837d1b5b3e46dc9a2181700594ae9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ba2569d831d4c32f71ee57bd1276148e5a257dd0003dcc7a8cfb4b8bf93f309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cfed75102d8223e26f25b34f182812719826f1716d3ceacb9b68a069bb39efe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6101781e221d8c9624d51f7c8d14553a113896e226d5a6b135d49a0bd5db3edd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f97fc7659a67640926dd836d9436fbaca47eb62ee9107640d4932d7cdac5eea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe94a3fb4ff9837dcfacaf92f3e1a1329d63f8dacde18174ac7db56101084abd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04c8bc4d97e24d4f925fb4a99594af1a264aacc9dc743ca4b6cc13b964c7ed2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3b7cef224412e458b06d4f1d8636870af6c3f2bd4b0347907af70d00a93653a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6025ada2d56c841cfe20a7d6d4e258377db020dc1a64de5f87aaca847e5cf4de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d5efd590572c5f1dd5e4630803790dbbd2092ddff39cb48aba4b82b3eb39f6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcfeb5f1060ed9c01733fcd87979f697970f794343f83415c6c6384343053285`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b8862bc10055c6d394450ffef7876079135997fcac2131fe00b8242e11967df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87eaa2890068fa3b8e3446e6884746d18a468c0e0b9713b4ac146beab2fbb74b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c106034a675f719efc3bf3a38617f36f7e8ed62225f82415999915a60249fd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b51408bbe3b2718571d790b3252293d2d10e652a4d7b783bb9925b5f30c7d31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `227a0c7fbc798dd782501fa8d591441f6e2967360aaa41ebb5c2d945c1506770`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `987f018f6baeb6b6434e261645ca0a37b9f15214dc775d784f8245bdb0373bf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b0ae7b89c8e781e07a5a5691856e18f32ef707a0c979e53542340b1667eeb04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c30430f769d6ea2da6707667edef68e8478b0694c8cc02dbd66e42d5d1cb509`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7a4af2a81db0b0b9eecc3ae9360fe798cce0656824300a531c696e04e144879`.
