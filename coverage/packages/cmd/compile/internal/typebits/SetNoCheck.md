# Independent review of `cmd/compile/internal/typebits.SetNoCheck`

**Verdict: FAITHFUL**

Reviewed author commit `a466141` against pinned Go 1.27.0. A pointer-free layout with an unaligned start preserves existing bits. The control uses only a valid unchecked call. The scoped Lean theorem passed the axiom audit.

The pinned comparison used 3,360 fixed and 60,000 sampled fixtures at seeds 17, 2718 and 65537. Seven independent bitmap controls reject eight incorrect observations. The comparison uses resolved layouts, an eight-byte pointer compiler setting and bounded valid bit indices. The checked entry is exercised only at valid alignment. Fatal diagnostics and layout construction remain outside the evidence scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/typebits/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/typebits/review`.
Evidence SHA-256: `a019681a5fc9cbcea8ff137a8d692803a3124dc5ae3a1055f7b94b73113d2fa9`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `78da37d2d5bdd42d6d1a82e8136a2653f7f58232a4b08d1e0be2d043cb5ad82c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `58f7604d610cbe0e7cdd1c2bfadc89976de49acaed6e29a1d87b83fe2ce457ef`.

I independently replayed 3,360 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `d318ee9c63e58f81be120bb106212881d18f1218cc6726a7793671e98ac22683`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baea4cc1aa883c3c22b75f44cad75468dd6d661b4c00c424892a880bb8e5ca88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `083f12b4caedd21e4176163e1bebbd47750556373abbf662a0e08b23527b9af6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be841f8de5a3264d50a291044b770eecb6a7bcfb527cf6b0ee4bd2ade179237e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d5c8d046c060c1a2a48cda02055978d3749016bd5aeca55059b2ce31bac1ecf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a350e1ff34405caf92c57c031d677316e860e4654db153a648e8401387d587f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `619082835c3f7c01f7e307e833c5376198bfeebbbcb465fa264f8020c19b6563`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be58c923f585b073ddc88b7688a176483ca6d1d6b09aeb2321d4ecb083a4469c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0838cc13e986dbc6633ab5b6d5d2ef3fceaee5c3f6540367a00cc8dd82863961`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaa57f67398590fe4ab527f65a95f6055a0ff354a0791696479993358e00c5e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0030adc03a7ab44cec0987b0e1e6879ae9506754a031fa2c04f4579377833e18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2af455d684e83473f48e61f333ed263bcb395c6f4b15111a5b60e67c2f393d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce3fd18f2f4666949d146050189e17b419ef1b171cbce70f0e25ad79a832ecd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aa4bbe55c6433d5a71c5bf4862ac5c636e07e7d807e8c4200a463d99c36ba78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `760abb02545d9c2d9fcf9225ba55ee473931f372a745044d3a8986cf24eff084`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18ba606262b56fc6ccda18f4a7e1147d1898915962e987520f195fd68eae0558`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0373d71f46bb797e152012104ad1905f1648cff28eb810f924052bb657658e12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcc8f4411b7d1f5e3abc8eab00f6bef5cde831dd2495d995a75288d71ef2d686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffc28ab8b13ec35be088e27f679865fda8d37a21d4d7ca47fa4b9e0e276cf30c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f0fcb11a96bdb0cf2968e7f9da2eff184c45261232c0da29778c82554933948`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7856a493faf814219a92249d0c18128ced4094f86790d13960e2cf53287c4346`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4574f0cd2b3a02ac98a192a92c71dc044aaaaa3259ca7afa11cfe7eea4216be`.
