# Independent review of `cmd/compile/internal/types.Type.AllMethods`

**Verdict: FAITHFUL**

Reviewed author commit `349fc5e` against pinned Go 1.27.0 `src/cmd/compile/internal/types/type.go`. The model matches the stored header, nil or nonempty representation, backing identity and selected slot. The `AllMethods` evidence covers prepared non-interface metadata.

Pinned Go and Lean matched all 512 profile combinations and four independent literal fixtures. The fixtures exercise distinct backing with the same field pointers, nil and nonnil empty clearing, repeated entries, capacity preservation, and independent updates to the direct and all-method slots. Three temporary model changes were rejected on concrete fixtures. They preserved empty headers, read the wrong slot, and updated the wrong slot. The restored replay and scoped seven-theorem kernel audit passed. Run `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/method-fields/review` after building `godiff-compiler-method-fields`.

Evidence SHA-256: `059d252dc5490b7b115666a9a5790f8b81553a09f68d5c1791b83954dc755774`

The controls distinguish copied backing, retaining an empty view, confusing direct and all methods, and changing the wrong list from each setter. All four fixed controls and 512 finite method-list cases passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `89d20013d5fc5cfecf3616777587d787d657c5f28ba186c6d4d72ab2012530e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86872436ff8ec7c84e178b4602e6b4b1327c9a95e78cb2d799691164558150e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c50908b57cf798cc33369e436d86a0cdcf979324ab0e29b6d6e435bd3103c6a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6cb31a6ac6c82ecca4797b2921be33592d7c93b2e3bdb822d88885abb9e4b8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bf94b51ff8f04ff0275036f2f873b743aef8f8df212d5cbc55dd39e88ffc5aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44a5d6f7086db32273e1f624d1e254b3287d5c801c159d41ec800e978927b9ac`.
