# Independent review of `time.tzsetOffset`

**Verdict: FAITHFUL**

Reviewed author commit `53c6eaf` against pinned Go 1.27.0. The negative 168-hour fixture preserves its minute and second components and exact suffix. A colon followed by 60 rejects the minute. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 1,324 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Eleven independent literal fixtures reject twelve incorrect observations across the six declarations. The comparison uses raw bytes and the host integer width. The direct bounds observations track panic occurrence.

Run the [reviewer control](../../../difftest/time/zone-lexical/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/zone-lexical/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneLexical.lean) · [Comparison](../../../difftest/time/zone-lexical/check.go)

Evidence SHA-256: `9b8c09dbc49b2c381e97a785a4011e8a98bbfb33c2bc609322a72c7b1606fc66`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09e00c9316c63ce6e0b09dd8097372651fef47181f89f7cac9768ed6262de0fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3851160106c87051e2a7ae7ab5f6e9bf248e27adc6f861709284fb48f953b3b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b402d002a83bdbf62b857f2194be7ecab4cce8147db597af0725440e80dc4b32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `981090af6bc755063a56cbbf500d7c4cf066f150bb538af67b0979acabaf28e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `677b3acbdba908613904bedce439c2231510cb4c1c92cb5148f35ef82b23c6c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4aadbbd462ca9dc1b1cb3603f9c5b694bca0a6b006fda0efbded9051fe66604`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `579bf50707080504ae729695a592081546be5321bf383dbb1d3c1a8d301e9ae7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ec591404b5f09cbc8a7526e292c297d7bce390f10f36cfadf0c83a69505cab6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98de16f8b8d9c58689d633bf90cb705bc692dd01adba89335ae92965ed39feec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `997dd480bd58f4116b35194e5bc972c03af779ac783f228c0827c2469262cd18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f38bbdbc92866e0cf4dc95aefd9b478d0508b643d899dce88b5b38e2f89a5380`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d562dd04205a530164c89cdab1827906f517e70bb6028e9b593770dcbcd69c14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60c8c13549d15d7171709d735d818484a8f164ea8e9facebfd9e2edb155ff621`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0766b102561a70f77de6a084ddc41cfc7c57a0af8c9de3d3d885cb3c375e782c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3b82fae64fdcf499b6b1a06a9948d7d72417acbf59895ea8f45f4e6825963aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bac41b37394952c19293f13a1c7a19874ee7eca150d248bd3cf96f43a7add90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11827f87131023431aee4d1a3e25ff79b84623bd6ff185b001f2516c192fecdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e045eb83b74b4b0ebbe461df43be6441ddfa63fe4f6b38dc6292462780c224c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d695934ace6c97a90f50d719ad59e624720ec1c069e49213f9bb146dab98d6f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85b01ab614bd0917f777b1d516f6cffd85685656c8726c84266b637bed482497`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f8696f523b83ade0c75ed8e3b89078efd7744a042f32f0c06d26ad634f3042b`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper accepts an optional sign, up to 168 hours and optional minute and second fields. The controls distinguish consuming both subfields and preserving an unconsumed suffix. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,324 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `a75faaaf94bcfba8c266ba28f6bcd91b1dd62ceb7bb23dbb40a08da27423ca59`.
