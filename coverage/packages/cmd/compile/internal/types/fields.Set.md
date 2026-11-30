# Independent review of `cmd/compile/internal/types.fields.Set`

**Verdict: FAITHFUL**

Reviewed author commit `349fc5e` against pinned Go 1.27.0 `src/cmd/compile/internal/types/type.go`. The model matches the stored header, nil or nonempty representation, backing identity and selected slot. The `AllMethods` evidence covers prepared non-interface metadata.

Pinned Go and Lean matched all 512 profile combinations and four independent literal fixtures. The fixtures exercise distinct backing with the same field pointers, nil and nonnil empty clearing, repeated entries, capacity preservation, and independent updates to the direct and all-method slots. Three temporary model changes were rejected on concrete fixtures. They preserved empty headers, read the wrong slot, and updated the wrong slot. The restored replay and scoped seven-theorem kernel audit passed. Run `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/method-fields/review` after building `godiff-compiler-method-fields`.

Evidence SHA-256: `9efcd167d4807f248ca83f2a4742b90ade222bf02e95eb520720b810ee32fc3d`

The controls distinguish copied backing, retaining an empty view, confusing direct and all methods, and changing the wrong list from each setter. All four fixed controls and 512 finite method-list cases passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `3987d9ffd327481ad5a6a13afdbf688feb78c263ae0f4f0194b6beb39921c40d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `964cb1fc6360c923ceb9f3b1be76d9496bb0f3a5dd4672d79421e81dfcc06a59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f29ad41f30cc8cc95cd667930a7df19a61fff3956d785eac92f6443d6040a804`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd30cac8bff4887266b5ee90eb6cdaee99745487c7cc69d9936c381f2c5f2d2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e93999f7d2ba3432ca25bc1c0adf96fded6e8a1f406e386291a15e73bf78ec92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fd7039c3b52405d79c0c32106d627a368d9e2187628a6d21af7dd073e2508f4`.
