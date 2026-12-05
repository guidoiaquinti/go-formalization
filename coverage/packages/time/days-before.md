# Independent review of `time.daysBefore`

**Verdict: FAITHFUL**

Reviewed author commit `7732011` against Go 1.27.0 `src/time/time.go`. Returns the nonleap prefix count for each civil month. Omitting the post-February correction failed on three rows.

Pinned Go and Lean matched 15,552 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures passed. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/date-components/review` after building `godiff-time-date-components`.

The month helpers use civil months one through twelve, and normalization uses a positive base. Native replay used signed 64-bit machine fields. The direct date helper models the uint64 day word and its modular arithmetic.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DateComponents.lean) · [Comparison](../../../difftest/time/date-components/check.go)

Evidence SHA-256: `64a4d7973a9bca6bd1057583e46d8279533dbcab1002b7fb4e19ad8726d812b3`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4514b1e7cba88495783db98eaa621d98d21acc60b7a52bf8277d408cff51681`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f07a324adcb9dee945279c72b8a8b770f585f274954aed7e5867fa30a42f17e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45f45fdcb5c8dbce900f7f717f38f1d2d6630843c813f716fd3f4f021a749738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5661ccf359d96614645325eb34da9fa4936c7e6b7db4641e0ba03e451cf0a0b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c968a99e48165015dca35f81fc9b7f198ad8b0ff062b560b1f2a26468e565153`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a339ef815adda9f84121372fd2bb7d1998891e3fcb35e50606a2de51fcd34cc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b249ec99eb83f6accad27cce47d674e80c97532ec7cad08991874a70fcfc026`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ee94077d6b5a70a17548c25493143f8e6f833dee5858edfdddce0504ce3fcc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d7b2d4daa08f34f8531e26ce4c2e75de766cc939b017e33b286eff67afcb8e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e14ac2cb22ede21929bae08c8629a37d39c7045cf5c8ef9dd74db408a6b09828`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12837352328f29b93d482681ec96ca883f9c100775930d0fbf88dadd8a4497cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `604a632641fba6f0f9238c949d3fa3e4f249cf05f1883477c8543ebe1635d962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29639b9449a7316779aed7204942d6cee09eda0db56f32caae39304a86e23dd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ff93ab4b536eaf0f7e785bc5ce1b6b02a81963ba6e670f723220e2d2551bb63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c818264cffd4d5e670186b30bf13ea5da5eb5b05b22e8d293ff8834d3449417f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fab9834929b85e05a1d74cf7895d945346251abde19db1aee1d643b2659b5e90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a5d9da68e7abe4aae6b1c309f3ea6abc71052570507118184a21c44f29910e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40ab79133a6a02a674e350c07a9777e6c90940ffc211bd717e755af44cbf129f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07a009d915a2be239e65178602e228e9680d662eb6555de92eb425c729676538`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78177d748d54602f67e7049013a4a4cc4e4b152125acda5711cd2b0614934938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ab525c37482caa63f96dac44f1e444233366aac86359bf966ab11a5faedc362`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c78c8d7d126ed6e0ec3f118635e073882cd31de5086f2f4427f454db31498222`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b55bdbf3583e4e70022ef6a7a1b84332e21e7e08ddbe00a6d93937e12c9ebdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8b50297ef05b3f389ef84421d2941ad927c9b9de0c08772d970751126f68da7`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The arithmetic computes the non-leap month prefix length with a two-day adjustment starting in March. Independent month-table controls distinguish omitting the adjustment. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 15,552 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `eb2a11597f4a09f16e2ba38c31f90d33418842eb35c61fe86728489ae6ccc4f3`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
