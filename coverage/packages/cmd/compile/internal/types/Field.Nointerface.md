# Independent review of `cmd/compile/internal/types.Field.Nointerface`

**Verdict: FAITHFUL**

Evidence SHA-256: `95e18c90f00bf93fac86a9ada9908d2d97397f6fc23d9b0f834f31b0e2a44da7`

The current Go 1.27.0 darwin/arm64 replay passed 66,144 Go and Lean rows using seeds 17, 2718 and 65537. Two independent fixed Go and Lean controls passed with mutation counts [2, 2, 1, 1, 2, 2, 2, 2, 1, 2, 2, 2]. The direct comparison checks copied metadata and flags, the sum of width and offset, and distinct field and type pointers across the registered receiver shapes.

Previous fingerprint `b6f74dc7d9048e69ffdb2fd1a8f30e76abf6a4d3adb0c4e2528bdc33e0811528`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `937de2aab29bfca3c52379b38cdf2205fbd712fba08e63e61ddb17f50f124f29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32263ed2794be618bef3ecb61430e74e483182aa9b60a10e95ab1d2f205860ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `286c21303c5b5b1dcd6e98ed9447654f09d824be45d92d20a2aab58ee1a4eeaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89564540836ad24e650a8777b07269e78d33c4d1ce46034717beb634cb6a30e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e2abc3812e0b5f331fdfd07196c96e3bba2d60c0c2aab2c277b54e3ec39ff8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fe9fb3abbff4183377dae66beb1216864447a19bbef6268c20c30dc87356c0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70bea9bd69ef9a1ffc4ed8a11ac8e81ec184dbd6dc8261a4ebf502954227bfa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae2a3f9d2d820d3f7b893760a468bb27125c040f92e69ed30267a3f0e4726d94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9ea077323d3f2c8d19cd8f94bbc5a3f607a5270de0eec8dea981bbbf38f9a6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e4467542240354a98957190e8634397f95b02d66ebc989e6665b96b11e92975`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fde31a68a36892c26a30fc4cebdf03dd29225b9ee067360c8295aebdded8330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c029f10015e75aa51696dddbfafdfabc2840a58e7a97940336ccaa96c8f97847`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5647db47806dbb1d0220e1a153025da97011165bab4d50943e25c65e7ea84eb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `154b3507abd9062fe18d66c60dbd86d639443eaf4b6474f9704dd194b578395c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c45a46894ef906f4ab57e24b6bd8c81eb60fa12271a8b1ddb05031c86090db71`.

Reads the nointerface metadata flag. I checked field metadata and pointer preservation, the shallow fresh copy, field end from the stored width, and the two flags independently of other bits. Native checks exact retained slice backing and capacity for nonempty fields, nil for an empty list, and aggregate indexing by type, field, name and offset.

Pinned Go 1.27.0 and compiled Lean agree on 6,144 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise different field and type tokens, true and false flag writes, nonzero spare capacity, and empty structure and result lists. The reviewer checks reject a changed result for each declaration. The claim covers ordinary resolved metadata. Layout calculation and invalid accesses are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/field-metadata/review
```

Evidence SHA-256: `Evidence SHA-256: `ca8c7bd15d87594a6d9f11223c0de36f630848c00d4183d2dfde311aefcfd9e2``
