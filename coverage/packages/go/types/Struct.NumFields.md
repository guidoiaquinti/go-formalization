# Independent review of `go/types.Struct.NumFields`

**Verdict: FAITHFUL**

The source returns the length of the field slice. Live empty state and nil receiver have distinct behavior in the controls.

The author scope uses identity tokens and precomputed declaration keys. Native controls observe actual pointer identity, retaining caller slice backing, deterministic callback stopping, and classified panics. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean replayed 6,416 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native alias and iterator replay trace passed. Copying the constructor slices, selecting duplicates by spelling alone, and advancing after the first false callback disagree with the controls for those operations.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/aggregate-types/review
```

Evidence SHA-256: `d33d1328ddc30191b47840cc671ef0b56c2e7184af3ea70294cfa9655d487bd5`

The current Go 1.27.0 darwin/arm64 replay passed 66,416 Go and Lean rows across seeds 17, 2718 and 65537. Six literal controls passed. Native checks exercise aliasing and iterator stop or restart, including nil and present-empty backing. The constructor order checks distinguish invalid field, duplicate declaration ID and excess-tag failures.

Previous fingerprint `8d8049b09152bc5bbc54d553021c611e72c141af573500b4785871fa34fcb1c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9842190a6df2c090daeaf7a41a59bb3cf17ba77ddb673052e5246c77a4339a76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6e79f58443a71580e41152c53ec7743f73fb154ccdfdae743f64380ca14ce1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0be61b8884da6aba344a656b795002a64898930f952a12769e1e6fe422232e12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e64675a44d33442d3d682cf9cbc55d9c8a998d1e0a954e3429a2d533a3151e77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53f94159e667b449861b6fcf1e0141b40285f91dd7c721c2a69bc896d15a33a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f768344b57e056f281e161872985b386f65c076df016f51cae724846303295f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac5d10a1371ce33e8b71624b7e06a85617542fefb127315666d83075ed4968f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81fe907499c47aeb51592ecc89b8a735f0c0177ee533966cafdce72966bd7166`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c16443de1188b07fcac5944ac7e776b12362a825acffa9e78799e64fc5a39583`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d27620bebf839ef46fc303842b354c555e378d9a35f07ca910dfc7094d22fe7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45370d83f1790714fff4a1631e250edaf4c3aeca3dd8ee0989da8aa09b79a110`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1caa122e079eae3046e9f0924ff9ce787d163d622a6ff550422ad6e5630d3e6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `214d7887fbf7cc828099b7632f7d56094e1401a81bd3405645dfc6f8abdf1a12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5c258acd70dba6184d4b7cb1b46daf7f815bb3d695892036c4b7d7697574af6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bef207a8cd82a23f7a5387bffd8cbe7b36a4ccddb4f3e9e91d204616b2648fdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db180c6c3a3944e3a1e4922c21c90f8590da256c613887ae634e547835a3e1b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed34ecc6313c08e72661bd575f0bc9859f6a6064f75c72286d9652d62601c84d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7b8d57e4503309d7a6bd9b236f54a7a902fe12848369284f2083d7f3e63d30e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df47ed6387ce4f8bdb44d8c7f9da459cc488dd9d629e514842f87dfba2b0b4b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24aa0da14b938daf9134f990266c82ed2fb258ef9325faf780ad0311139a9485`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf661eb5cf999dc12767e739bffb16efbfbc19ab90c6bbc12b05af69b8fc4622`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61b322f4532e6cd14111700104e5b2049a7c1576300f292bef2295ea2d68943a`.
