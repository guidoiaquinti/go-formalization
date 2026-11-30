# Independent review of `go/types.Union.Terms`

**Verdict: FAITHFUL**

Reviewed author commit `a8d07c9` against pinned Go 1.27.0. The control observes the rejecting callback as the final yield and restarts the same native sequence. The Lean model covers ordered prefixes. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,100 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject fifteen incorrect observations across the ten declarations. The scope covers the registered term type identities and spellings, ordinary union receivers, and deterministic callback prefixes.

Run the [reviewer control](../../../../difftest/go/types/union-terms/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/union-terms/review`.
Evidence SHA-256: `29453b28e2b5502409b955aaf34b047f6b891e5081569e50064fe56b14aa9faf`

The current Go 1.27.0 darwin/arm64 replay passed 62,100 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed and rejected fifteen altered outcomes. Native checks cover constructor backing, identity, iterator restart and the exact nil sentinels in term formatting.

Previous fingerprint `be1b74fd556c01bd30e3258c54e3065f400b41c75ec9c596664f40c874d5b595`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1f176d36a707d0961d941817af98eacbc6f9649e13496aa53d67f2531ecea76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f2185d1c0166a8296b8ba84100c8c61f74d693067e8c74569e13c6ab4bcb646`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69524012923e6f25e877c20f6d91f64a49d709f882d193b84a6b8eaab177eead`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6065a83498bd4fd8397b77d49f38a81233214858b5c481baebfd1e72ed1c624b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef098a9ccdd1c4df90b220799fdee1914d82c7813da6a8980b83db59dac74a4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b2a220010125e561a55c2c856b8b3517fc14aba6987fb35855d65b94e0309ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86e39f1d6cffd0dae7695da3f66f7efb667e9646858d22ed1b947236e9449bd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79d8e3c87c74e2e772a09d12580b1e7c4a9ff1b560f6bcafa1b149e9445bb6eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5de328d9ef8358dd80b8e1df55c8870f44b237a9271814a6302c0821615f3300`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `429c0c595f22f0223e276b6de83239ec54b6e71de31e7479cd4f38c0763dc839`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cb2db79b7d9ca32ecda042896027a22f2ea568d618d6db63861384f1af01522`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddd5b80ea00c6f95b71d0689fa046ec0a97e1c57301ed7a054403fddfca754c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0f1203e007c18a7afd596043da239c6fff44aadba6450d3bb130c873e119a87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d208c3fde3eef453d65f9eb933ad3b0ce11beb5eeda4038f9baca7b98d981b3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c8a0bf329a86f28f881e9912531012015bbbe4786ed6aff230af2aff78c8260`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d01740c4e8879f05047a2608b66ac30ba6451be9e92061d846db1f8f0cbbf8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `293ae83dd2161345673897b02b69c515c2ef213ad2bb4ac7763aadbb8b88380e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79d53104ca1b7e1057783252f1a5b91602f575255ab4dd8afa0261739afd01d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dca2be2dc382d85357ea4d320d85d6127c48bbea2f57ca76b2ed5fd1571f8928`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0e09ef3cfa7fdf0e01fc52a49df40a4bf48761bd12fb70526a81c4696ad0839`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `989de5ee3ce81c9afab9716ba3d5765029fdb15b381896c8c5a60ee69ce27437`.
