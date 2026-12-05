# Independent review of `time.daysIn`

**Verdict: FAITHFUL**

Reviewed author commit `7732011` against Go 1.27.0 `src/time/time.go`. February follows the Gregorian leap rule. Other months use an alternation inverted starting in August. Returning 28 for every February failed on one row.

Pinned Go and Lean matched 15,552 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures passed. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/date-components/review` after building `godiff-time-date-components`.

The month helpers use civil months one through twelve, and normalization uses a positive base. Native replay used signed 64-bit machine fields. The direct date helper models the uint64 day word and its modular arithmetic.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DateComponents.lean) · [Comparison](../../../difftest/time/date-components/check.go)

Evidence SHA-256: `7a1518da8bf960aa55fb8290cdd6f8f8f1462ad34f116d2d84800ee75b25c01a`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b949700f509937cc69c6e03b037f1177cce3775a87bb7c14f5e2175f8b621a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc665d060f20efa489504f19a971b934a05910c03128358db2a0c531d4453d07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8ecf5803d9c4989cb1a21921be1a014cb0550e119ef06ae0c0f1099f3c7af86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5558cc75143a5c0873d5eac55c544e4f39a2fa5188abae8c72a1f675203acb8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f6d6484df10599103163e5a383f5d18bedbca8d1ec407e030e2ecc44d871cc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbd202517448ec84d957be9626f8ec338d1ad44129c71c0de767c10a0e0b1b82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b73324033cb06021e8068bd9a3f2c329c637373b09b1463d92ae68909b89f66e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4615e2ecb4fd98a617385fba2ae18e8003870183601c886d87fff99fd25b9b8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cde84beba13a7401f6dbde2a4a748253ae271aa68aa4a054bf4dd11e62803ad1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44401b8a27f89ebf45cd43ef94f04e791cde2409f11278be5748e517c395d852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce2c107028e37ef18ad64a95f292f4ed8ccd0659537996c205c7fe9cbdee0938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60df5b90337bd9433f7f3de11adf44d5c9cc4c7d6d41fd421f2cc66041056c8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adf03fc5caaf12930d5558bd4fa02637a22f9f95b888c085db4e7ab57500160f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c402b71ac5b728aded6c128e33420abd6c0a602c5384fb23f1e762422441c16e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a57fcd6875ccfe601811b82a6fd9b851f8a926e3590f0becedcd0787c79c88f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8cc1c9b24aa810887d896c40e15140f4db68506313b46111f6e82d018ccc42b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c64d8a8b9f0efaa6a0c32f6bf5ed9b338128d3ac3c7451868328e2c559eb9430`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6ac38d6d0d9a07f4c262ee17de1db0097ff54d46a22fcc820b91cdf4afde7d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `647e4cc38c600dc27f929ba0dc8c7439bf22059cc0db1e098c2964cd4333724c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3465fb7a7712286c2a96c3c1ba947aa094435bf94034af88d34bed7d30a4ec2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5e9b58d9e86313107a8e494ee65afa3447e1cce469485e9f6f9793e6f91f0ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74536d993f7af1ca3a10291d4957dd8031abfbfaa9ef7c4794ed53609b8b7664`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4af1fc6501e37869154bad86bbbb2d0d16d308058486688a8fcda9ae82b5fc3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79278aaafd97581834b0219ff914c912605cb8989c325f5489b32e238902023d`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. February uses the Gregorian leap predicate, and month parity flips in August. The control distinguishes the leap and common February lengths. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 15,552 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `9b9f0552c271ce86c1e97db978c3f4d8558e023e45f8522a1a105b1c0178ec74`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
