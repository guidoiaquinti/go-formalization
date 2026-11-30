# Independent review of `go/types.NewConst`

**Verdict: FAITHFUL**

Evidence SHA-256: `d9f26e12c16621e06f202e8c5deb2b3666e856de0c973c288f2d9da8b31e9a63`

The current Go 1.27.0 darwin/arm64 replay passed 60,864 Go and Lean rows across seeds 17, 2718 and 65537. Six fixed controls passed with rejection counts [5, 4, 5, 6, 5, 4, 4, 5, 5, 3, 4]. Inputs distinguish nil interfaces, typed nils and unrelated dynamic types, and check object and signature identities.

Previous fingerprint `dc727cbc91f8ae4a4357150a9e746bcb19b5624d62e3fa694289c0831ede765a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49b1d5fd4b320cbf4589057c1473d9fe1d96dc518e3adc267965e097aac693e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe16b382f7a7d2964115ec16a77b70825ffeeded7bb25aea8437d22d97df83e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f67c63c43711787a3ccbd0b61df902ac203ffe9ca94a64ed73e19775c4bed29b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f73a442dcc81511fd67a560df04fbcdefbbe2c9728753cc5cafdb7969ba1ddbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9dbd6a7513ed9b2ac0ba79ac5a0d0b374cf65716412761c8d0e27061f3c47b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e16b41a6057142ad41eb2eace52f0624b6d5bf24a79a318a53eb2e0d2311114`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9463d9c7b08715c1ced89983f93ad6f250cb064452eed4e9c850e7b154170733`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7977756bb6d9c4b635279b5839ccd714fe6cbc23328f1b1108d26aa154e412e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c71c768adc86f09ec1be7bdf146ecb692a6b5e0065d0919e1e80c94346a3bab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d41479373efdf29930b5a33fec2d83eca7709ad2032177a3ce1f1d2391125045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7aba6193cd3e6f39c5a83e25ce5e0b8879970270f73daa453bc42969410f6b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b79c556d6e72a79dab02ceb13493960c0b4b343ac60b27e50b875e6cb2b0382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71dc6d69c0586148d8b67e721cbf88cf88e935a9f0ac6bbae9594c1435dceb8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b18a531cc48e315f23b56c7d167ce2cd00b30d661f886afa62a1f4677aed4519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19a32b2fd371c045837583f9cf9ae296cefad6e0f9d8a637f80e1c3fa184335a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed1cf88d48fe3d2bf0c963b5670b1b42d4df29922559665a002f1ec00be700ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3923bc6bfd09167d42177d7f68fd3d42febdd6eb0bd74df66b646e15a2232199`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7b8f7d0183f18e5c17dc598e5f077653b0ef75027191e8987221b824f643984`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb9ef74e4c0bd3246c1089844391fb1796b4c9ef5a90dc5a7b201888b140e20e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85e99a0586cdd141487a8e2b5e195780d738184c3816444362ccb3a9431336a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61a7ac7b6c68acc79a092c038a17acbceecab85c7825725d4d0721555679882a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d03edad2cf9be4da869c75aa8531bbd7873363ae74e274bb44957a98bc1ea92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a7f0897c6ed617571fa327deb1fc8bd872a5cd8021666c7a3fcdb3282bfe96d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0035611f9ca1bbbff186f100b903d72e7fea406b2fd6cf801e550ed2a122410d`.

The constructor stores the exact supplied object fields and constant value; the typed-nil value distinguishes erased payloads from preserved interfaces.

I checked the pinned Go 1.27.0 source in `src/go/types/object.go` against the model and replayed `go run ./difftest/go/types/object-constructors` on darwin/arm64. The direct comparison passed 864 boundary rows and 60,000 sampled rows with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-constructors/review` checks six fixed Go and Lean cases with literal expected outcomes. The fixed cases reject the output mutant for this declaration in 5 rows. Lean represents reference identity by tokens, and the native overlay checks actual pointers, allocation freshness and constructor defaults. Allocator internals and exact panic diagnostics are outside scope.
