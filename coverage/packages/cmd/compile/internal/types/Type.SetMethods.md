# Independent review of `cmd/compile/internal/types.Type.SetMethods`

**Verdict: FAITHFUL**

Reviewed author commit `349fc5e` against pinned Go 1.27.0 `src/cmd/compile/internal/types/type.go`. The model matches the stored header, nil or nonempty representation, backing identity and selected slot. The `AllMethods` evidence covers prepared non-interface metadata.

Pinned Go and Lean matched all 512 profile combinations and four independent literal fixtures. The fixtures exercise distinct backing with the same field pointers, nil and nonnil empty clearing, repeated entries, capacity preservation, and independent updates to the direct and all-method slots. Three temporary model changes were rejected on concrete fixtures. They preserved empty headers, read the wrong slot, and updated the wrong slot. The restored replay and scoped seven-theorem kernel audit passed. Run `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/method-fields/review` after building `godiff-compiler-method-fields`.

Evidence SHA-256: `0ffe681913923d936b5a1c68098f2e39712fa1a413302a674fb73916983f2c79`

The controls distinguish copied backing, retaining an empty view, confusing direct and all methods, and changing the wrong list from each setter. All four fixed controls and 512 finite method-list cases passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `420a5c945a8682e5069d6f26b4f9db0c48dc53e8d8eeb1bd96b403b4a2535247`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea2a38f0d10c6b6ffa302fbcfcd5ae4a3ed355fdbea8481d4afb421e1f777b7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75ecad145eed54b81039a8e4f73c1c449b896e13bcc5b54933455ff200f8bb3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `492b44075301a61437049e8ebf949368fc3c82a32b8e9bf75fe10dd1a44b8ac5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c549b75a9befcf09f1f9d7cd062877cc7c148028a23117d56eda2867c0078c97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b979a8e5fd7cf92cd92bc3b7dcf625eec4e34d80d825a1f5d8d9aa5044f659aa`.
