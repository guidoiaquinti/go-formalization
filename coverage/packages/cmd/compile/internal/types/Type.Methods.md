# Independent review of `cmd/compile/internal/types.Type.Methods`

**Verdict: FAITHFUL**

Reviewed author commit `349fc5e` against pinned Go 1.27.0 `src/cmd/compile/internal/types/type.go`. The model matches the stored header, nil or nonempty representation, backing identity and selected slot. The `AllMethods` evidence covers prepared non-interface metadata.

Pinned Go and Lean matched all 512 profile combinations and four independent literal fixtures. The fixtures exercise distinct backing with the same field pointers, nil and nonnil empty clearing, repeated entries, capacity preservation, and independent updates to the direct and all-method slots. Three temporary model changes were rejected on concrete fixtures. They preserved empty headers, read the wrong slot, and updated the wrong slot. The restored replay and scoped seven-theorem kernel audit passed. Run `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/method-fields/review` after building `godiff-compiler-method-fields`.

Evidence SHA-256: `2a612238721ec0ec7d4b2d10eac0a7ec03e4f112c2350b0e705f990c194723ea`

The controls distinguish copied backing, retaining an empty view, confusing direct and all methods, and changing the wrong list from each setter. All four fixed controls and 512 finite method-list cases passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `25e9f8f6119e1cea8465f0ae9d84f0610d384fd42b7304895d14de6cebb5c5ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2751f4070d84458463689b2902595b176cf0a65aac5b59e2c47e6a2935f9c4e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ca1217a1d659f5093ad237ba8e7ac4be6ad274ca6e355eb890ce2e07c4955f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e2b9f98a7ae51502a13a6a631faeefb99f41fb0972a07c491b0a380e85e28e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bad03c2289dfd5957942e9dbd38621ad8d2652e58b97763072a581ec61d2ef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc94a59d7d1eb9533a2d4fe84a34941c1a279ac05c2555acaee0271e772cac81`.
