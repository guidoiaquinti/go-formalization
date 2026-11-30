# Independent review of `math/big.Float.Mode`

**Verdict: FAITHFUL**

Reviewed author commit `1c2e687` against pinned Go 1.27.0. The mode byte 255 is returned even though its String takes the fallback. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,236 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject thirteen incorrect observations across the batch. Native review ran on darwin/arm64. The model uses initialized floating-point metadata and normalized finite mantissas.

Run the [reviewer control](../../../../difftest/math/big/float-observers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-observers/review`.
Evidence SHA-256: `e20662e36281689ed6f6db8fb13114b64893b2b4086b09717d2399e60e702ca3`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0d8131f79ceed3677e015a221af97e61f73cc7c267bef4626edc1d307100a89b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `354b948e2eb07cadeeb2c411557066508256713b76d9b8f32024cc7fb3019ca7`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ca7b704a380b0947d0fd4720068265b705ac45ff6db7ec3bcf5528a9e48ac56e`.

I independently replayed 2,236 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `78490a99578755c3843ac200251703cbcbfdd06c664b4da7acac43530a51e85e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dfac338c114ba862b845b912a52b8a303549579028a530c637318fdc0fa2adf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a77f21ebe7aad0e94a982f525ee2604d88255fda8afa3371578a28eb5ed74734`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec4771b63771b227b6221f26f01115716e461cb97abe8d2810bc3fd69149f8d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2361a0b78508a965a53913455d3fae60e5e9a702f0ae8195db055673d18200ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b2736bc0e0133adf1de5da912232e22227a2ade36095b0632f9b8cc0a5f55fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6305b51e75a7ba9511f5cd2c9ed036d0324fd75e596f59d8a5872026ff87e9a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed5aa0a2010ebc69f28908e2d85255cd8f6e7cec801f7907e9aadd8d3aa458cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63cdfaf0503d4ae211213b5f42d3359ac5eb2767d620e4b02168fa90932fa3db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `155de20de49c71209e85762c18afc808e929e470414cba5f933f9fdcd9b8a236`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07eecc099ea4ea95c0ec7adfdef36d025c76346cd3040c4cc065ea0417e3047a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `013f63b8348604acc44b567bb0aca96c273669957780e72322252e3d30dac0e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3123594435a2887dcdf86edb74b88b913fb687ae0b699c1a5671292e8c5ea94e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `646b5e1f424c73bf4f41612f9eb33d01a36c9e6f99cb0aa9eee8db528beb41de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4bec08deda28315d4c25a3d49db7e3fe2a213e19023b6e29259035c651c215d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e077c51545bd53fe19f7580a561cebe5a02e1e8dabcc764dfc23b5accd9a1956`.
