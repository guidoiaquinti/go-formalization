# Independent review of `cmd/compile/internal/types.fields.Slice`

**Verdict: FAITHFUL**

Reviewed author commit `349fc5e` against pinned Go 1.27.0 `src/cmd/compile/internal/types/type.go`. The model matches the stored header, nil or nonempty representation, backing identity and selected slot. The `AllMethods` evidence covers prepared non-interface metadata.

Pinned Go and Lean matched all 512 profile combinations and four independent literal fixtures. The fixtures exercise distinct backing with the same field pointers, nil and nonnil empty clearing, repeated entries, capacity preservation, and independent updates to the direct and all-method slots. Three temporary model changes were rejected on concrete fixtures. They preserved empty headers, read the wrong slot, and updated the wrong slot. The restored replay and scoped seven-theorem kernel audit passed. Run `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/method-fields/review` after building `godiff-compiler-method-fields`.

Evidence SHA-256: `c45652dfec1f7c166ca45b132de857a265965ab525557afa6cf66378191b587d`

The controls distinguish copied backing, retaining an empty view, confusing direct and all methods, and changing the wrong list from each setter. All four fixed controls and 512 finite method-list cases passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `cee1f095647c72eaf61dca730fb8bdd70d0dc2577cbc1b62ce0b7fdb0ae0de8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `945952779cd026b4363bf8268010e21cb53ee1697ba5db15985d9d9c9a7523cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cabdb6a241fa9ecafc2ff0a656610a899f29fcc7b5467d8233ec67de08b83f1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `514f3c1584cc5d1738a1a6426c5c9bc81da1cff03f80775b69cc4da4cd062ebd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a8cb766feb72d5df6b7b8155ce311e7346360e140d8472e0f4ca565cc624b08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7913cace82ee42dc24a4398e88bc41ff6a1b59eb79a75dcaa56097a380b7abf1`.
