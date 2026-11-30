# Independent review of `go/types.Struct.Tag`

**Verdict: FAITHFUL**

The source checks index against the tag count independently of field count. Fixtures include a raw tag beyond the available fields in a synthetic state, a missing valid tag, and a negative index.

The author scope uses identity tokens and precomputed declaration keys. Native controls observe actual pointer identity, retaining caller slice backing, deterministic callback stopping, and classified panics. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean replayed 6,416 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native alias and iterator replay trace passed. Copying the constructor slices, selecting duplicates by spelling alone, and advancing after the first false callback disagree with the controls for those operations.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/aggregate-types/review
```

Evidence SHA-256: `896d15c154b0ddfde66ad2f62e277cd15e5e0b59ba1521286f47550b451fa374`

The current Go 1.27.0 darwin/arm64 replay passed 66,416 Go and Lean rows across seeds 17, 2718 and 65537. Six literal controls passed. Native checks exercise aliasing and iterator stop or restart, including nil and present-empty backing. The constructor order checks distinguish invalid field, duplicate declaration ID and excess-tag failures.

Previous fingerprint `a0471568883f1c931ebab0b60eb9de22615f2927f929cffe5c9634f5b8522541`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `977c6d46db3b840155d531c40f975855b4feb0c1024f6faf6df8a608873364a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `979f0a85e086d66c9e45ef8aa2f535ad84cd5f0aa1da5357e5fedd263145234a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7652ae8de494944646a571641473d688b0ed74c67401b4f95819e6ec0d3f0801`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c0807cc0f71bc441daeb66f95d9b26da6c2c5e27201d83bd11342c93f47e914`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22011d0cdabdfc57c122c07c429bcf6c0e4447e478dfc302b616205723384cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92954e1c91b795eedbab908e874cabf79e3d82cf4e431b312825c0681a493dd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e6d9eff0843467ae9240c31aa3056b95cef3064e861d2def9d0079b00a39331`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0c3d7566729dff0fed1365930cb09cb0bbc1a0c1ad3388c368125e69c57ab35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e2260002f3eea305c7054afac5ac6c82251bdf94400320aa519b5f65ba4d68d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a26e4efb7ee5cd3afa1b1ab5d3cd3ea4137d04761e9a63073812cf537684bc70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1599b1a6d556756cce4da10227a6ffba2923cf98d7b650be672213f013cef9b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99df1f45f73b60f4a7fd3e89a8d1d3cce5ce627889bf908afa991d1182434d82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07c3600860e3863bb117b0cc5e28266da38ce4464ae8c7a7cac3ea58e6647a0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b7a64246ff7531ad3b78fab7487e9033ff7b153ec8c5fb013e37ee0add1fbf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f774c1f6376bf3e10a743b638f1af29959dce779137d49a088f6fa33d63ac335`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c91aa0369b1e08ba5b163025acf68d46b0f99902d8e4e9157dfe821c43d10ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `977f92c5fd51e2b4667045230274a5f6e4255eab14682b52ee0cd6342d9ffeaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1280108dc10fc0ba92a100ccadb40e16e2e6321bcd94059953521d358601369`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e40ceb93703bc57cba79c7692a736acd9e4e78f8ed603e4b7b55e3d17deb7407`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8db96ff3a17a503a248079bb67552d356d0a9c0c8f259145fc6b90e3db9be844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6223d3fb7ccbc030f6b3dcccf562cf3baed7d7b2888b860358a3d32b8533316`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb49eb51c478d6ffdf90335b7524b6b5d63e377a4646e4c74a50f014cb3bc595`.
