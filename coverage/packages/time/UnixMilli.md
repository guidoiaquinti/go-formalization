# Independent review of `time.UnixMilli`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/EpochUnits.lean) · [Comparison](../../../difftest/time/epoch-units/check.go)

Evidence SHA-256: `13a72cc678899056495ff3961ed0b368788f4f2a1d5a9f9a720972e72cef63da`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f94cf606b60bcb899174ae080ac0480f78fe9c8e404e85198ec47fde7e21ba54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82ea775851fc07a16c746fde8e9b2a92f990b4adf40cd50cc46572f5bd0666d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac8fae4b9d1093af537d8aae5c6e66fb798d8e160d65d6a062f238e8d58d20f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ba0a5afa6d4faf7a92830203e6a02f898eeff165bb2f087c112a800b5a4f21d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5a24f1e754054b0a22f9603b0898f9fb612112d8fbc9358467a1db922434c00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0828e2b27f09b690b991dd488eedab794118ae72ed7945a386aac31e7f28d4e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba83ff2c1750757cd70fc5ab5901f0817588a2e9b9561217f5f06a14d163f93c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9d8e8bcc381ba09ec80a42c7263c1f8c7cde390aec00be875a60595e74fa6ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec57cfad12638faf6a698ec46d45638041f13313da6301436ea5310cedb28689`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41fbafd207945ae98c45a15669f2093b827870bb146c59fa651a58d361485a21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f7523234368bc8bf6fcfe35cc1814c7746c9f0f3819da2779b01eda3c479108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e65879b9be71d52e73b69dbf242ef92f12b627e932129c9efb705308352847f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97ea064762331ca6a737f2f557e425400a19bab7fb024e418051bad065ef7fe0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7160032ea3f99ff007aac0d221a8249691503ba9914a4f4924b0b162fbeaab88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0da9c6ef1eba93115357e26b67d8dea67a91b9d51ef78ca18a1b5f0e624d7090`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7654816065ba4027e6ab32a6d3dd0d8f21fc146c49e27482a3828639ea993d7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6b6679979b400808734b31aaecb0fb2aae0acdc351d34e3a5931f069c04eaab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7b1b13e9c21adbe4965c48ef2f7553009b58dd4f173dd34bd91c8069081d364`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f34ba103c1cd98cdef927c22c2eb146d0ee8f8ef2226199c87298eb94670311`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41cf8dae23bf4eb36466f0f6ab750bc17a358f7240963cbf66eacac9a7ac6cd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ae93919ad69b3c041100f20d210f1984d53af9bb5ef0e342349c81120089225`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4b55cf817ed47cb22f6456aa17b1cbf282eeb6bd0459217e4fa7b4631b69c1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b7b0b1664b3eb3282cb8a5a053ef968577d2fdceccbe556f2cd23fc4b36fe5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0678089d4070ce16532a7d1a93b8f0a3cb94b6c3e1ba423f8fceb4c69649a538`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb929e4c60175e706e23fad11d1faff6cf72c1418af05f4a331ff2f90ce56db0`.

I reviewed evidence commit `ff84bc7` against pinned Go 1.27.0 `src/time/time.go`. Pinned Go delegates after dividing signed milliseconds into seconds and fractional milliseconds. The constructors preserve a nonnegative fraction for negative input. The controls cover -1 millisecond and the minimum signed unit count.

Pinned Go and Lean agreed on 2,560 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/time/epoch-units`. Five independent native and Lean rows passed with `go run ./difftest/time/epoch-units/review` and detected eleven wrong outcomes across the group. The scoped kernel audit passed. Raw words outside public representable ranges describe the pinned implementation. Lean tracks time words and native comparison observes the exact Local location pointer. [Independent control](../../../difftest/time/epoch-units/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The constructor splits signed milliseconds and relies on Unix for a negative fraction borrow. Fixed rows distinguish composing only a truncated quotient. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,560 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `2d8398468564284110407564fecec295ad08f83b183d3fd29adcf5b2868ab4f3`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
