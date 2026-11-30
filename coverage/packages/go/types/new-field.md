# Independent review of `go/types.NewField`

**Verdict: FAITHFUL**

Reviewed author commit `f0de01f` against Go 1.27.0 `src/go/types/object.go`. Delegates with FieldVar kind and writes the supplied embedded flag.

Pinned native and Lean matched 1,536 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The control detected clearing the embedded flag in 2 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/variable-state/review` after building `godiff-go-types-variable-state`.

Lean uses abstract pointer and type identity tokens. Native compares the actual constructor and origin pointers, exact type interfaces including typed nil, raw names and nil outcomes.

Evidence SHA-256: `604d3332b363d5915adf8856b7397bb41df08f9c3c9b328567554d3e6155ab18`

The current Go 1.27.0 darwin/arm64 replay passed 61,536 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 2, 4, 3, 3, 3, 3, 3, 3]. The direct overlay distinguishes raw kind values, allocated pointer identity, embedded flags and origin fallback.

Previous fingerprint `02b0f49bf80bdf52ae737401c95bf79080c8d3c5975dabda76154ba8c417fff7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81057ba51753bc47df3c0e868e7bb0cb93e2b158f6ac23f31716a0a2209423b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bf0b88c03024438a7af3981b27a18d420c9645e729917f4b559e04d0872b717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2106784827819b6d83e6d64d07b3b0e36aa5c47978899cafd310343571f130d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b7eb44277bd145e71bebd6b61648040f216d36989f7f7a6548cf489ec3ca52d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a705ae8ce4f4815058d343203e86dcde764b61a3789e0c7d35cfe47423493ab9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9625c7b5161ab6aad8c97767f13b0732809a065ae297596762f9ef815e53f054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca9000dab867b8a0e45cfa386117253edacf9ea393e2a3872894e86e9a9c777f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76f63fb914d303415bd4c8e46620dc9e71a3cfeba9709289568583c2c3069bb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30664a579593b46fc586268f1bb9c05679061d0dcb6f9c9ba217c5aebf21853d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62489f34712413ece821c324f474712fbe63dd11bc867d86ae8595f1e87c88e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3609b38d105d69556f102dc02b65d5b776ac3cb89405fc52a9a3f8accaa08e46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `307cb777ea1ba61ad5e0e04d97db04542d1152c8d3cc23799bb3cf2f8a2292aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dda0772bf70f84634afd06efdc6a23c88405616fd34d087e399f38442276d01a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d27cf16b62d425a1f1f4cf078a97593be6f837a64da920ddc62d56d3d4571b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2eeb672c22847ade56296db68d5d488e495601ac2fd69a89d3d22b056e439f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d9579ee95e6819569eda638d1ec47bb34b61c6b64075dbff2b1c9d3bea2dea4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f83eff45efff9bc89cb5d176e606ea22e239caa5fd3911a447562492fe61bca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `931fddc9bb373d1161f1e3cd9d2a63b4870334301d51547a221685785df66979`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a25bf2e258aaaa07b786a59a322b1be8b36540b79b2922ed10b7698f56f54494`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55acb33dfa57bfbdf07ff246212af6a52773672ff40dce2b744cc63c9fad125b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8878a7a669dc38b87a31d3cb3dd2e19066ee553c954bea332c95c1943bd631ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b4a01c87b378963b003790d08ef539b20bf269ade727a41562d8fe76077f827`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dbde1f4bbad42ac4f8e4c22d9a569ac4d0e8098dae3d8d4507d6fdf8c414f01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc20b874077f143b7caceea058862f9dc19b35081eba09a0ce2cf70971e15784`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64354cac9500ccbb15b36af5ce18dbd166ab54f8d26b7512d0f0040a4c2fc4a9`.
