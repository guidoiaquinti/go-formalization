# Independent review of `time.Time.UnixNano`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/EpochUnits.lean) · [Comparison](../../../difftest/time/epoch-units/check.go)

Evidence SHA-256: `63e30b186f8f36881203ab396bba526d24daf55d8f3a278e94bb87bdb40dd604`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b794ce30f054ed6530db12ecbbc5db7618cfbf94779ab69b70902bc8418241e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a82dc5424d36fe7b0a4519b9b080f7da724597ca0ba22f54ddbb7b5c99ac060`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60e516724e280caa2b769c0ba000f0be1c387c8da705359e6329ba26ab08e548`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f79434986398cfd9e83be56e59cba5cb3d376845eda93ed74c810d34fa1519c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c24ee6d40293e91ebc9bbc40f263dcf7e951d361baefed8989e0c004de6f27c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f79d4c9a46b6fca3bee053be551f331a0ff068519f8f438bf5e83420b8f7a7e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0be72ed334b4d1bf7a5043814e731f1ced8ebc44061364f162180fdf18b58f6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70bce2e2e8eb0a39a0df5bf3b0ac42bc4cdc6dee63477802cc9c05f37d729745`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0502b77138f12f0125805c2249f5b5d19cba430ce056d09664c0375b8886feff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a37bda1587ee31b52d8a6fa1385027faeb312339ee8ad6b7da8f4dcbab584bb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4e31d10afc4c87ea74517803ebd7dfa2ead64ca34d029aefbfcbfd9eb222d02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17ffce5eae762f8032385a2e141a1acfe40d4573f27a13256a5b790490c9bf45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b545b1d5f5033ca0e28becc2f7835e6b20c78e1eb324678f5a6f80d449e3ee8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d506a14b2307f9735cdce0a8a272b81bac05104b898f635bb501f145abd63694`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76416d337e9fba020aea41f46044c477dcccc667c0829ec8ca0a32563ee69370`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de2b7a38be72be396226ad0832314903a0f93cd2398f6c3d05abc9d36f54a7ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1044d64a85435d1ab834720411d3aec2770dca7abd3e3a99af870403154f387d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00ecf35f3b6a09fc1aa9686446b34f3766b0df0465e91c6faf49c4d71919ae4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5543573c8b4314551b200ff18d497beea5dae6997cd522db44ce2d2ebae52b1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9206993ad20c3842852178e23c729798662bbafcaeebf368356b635598e9fcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0e25887bba66a10f7d9c2e573d49c5e546d04918e74fb35f497873a1b610af6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7edfab6bc2e61dbd78398f6e0483203d60a6847baa76e8d9eabe6615ecef22cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f81dfc7ad09b5ed4b77cbceea59231374db19cd7333ba26983ea2cdbff207276`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `834ada39007754d4c3c9abc8f00defc4579fea381db2f20d7df8b19de63c0d99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77cb1bc06bb9a2d50aeb89200c35738f1fb5d163499cb6c55c246d1b3395b7e5`.

I reviewed evidence commit `ff84bc7` against pinned Go 1.27.0 `src/time/time.go`. Pinned Go combines decoded seconds and nanoseconds as wrapped int64 arithmetic. The fixtures cover an overflowing nanosecond result and a monotonic-bearing wall word whose seconds come from packed wall storage.

Pinned Go and Lean agreed on 2,560 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/time/epoch-units`. Five independent native and Lean rows passed with `go run ./difftest/time/epoch-units/review` and detected eleven wrong outcomes across the group. The scoped kernel audit passed. Raw words outside public representable ranges describe the pinned implementation. Lean tracks time words and native comparison observes the exact Local location pointer. [Independent control](../../../difftest/time/epoch-units/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method combines Unix seconds and the exact nanosecond field with signed word wrap. Literal tests include the signed bounds and packed source words. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,560 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `229a6e0128fa108f0b587f327a3bd30c6148fda17c7d614920d1bc51e3151434`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
