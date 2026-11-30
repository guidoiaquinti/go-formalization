# Independent review of `net/url.URL.Clone`

**Verdict: FAITHFUL**

Evidence SHA-256: `4142c6f8aeddabd7cb5c394aef9fb75bdcc74365d5f799ce5764ca539e09f7c6`

Go returns nil for nil and otherwise duplicates the URL and its present Userinfo separately. The Lean model preserves all copied fields and represents fresh references explicitly. Go tests mutation isolation and identity.

The current replay passed 49 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. The controls reject returning the original URL and sharing its Userinfo pointer.

Previous fingerprint `5b9ac440b2605ecc234e8850e629721bc395e4d1c133fa7a93810f51f24fc16b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b96d3831fda3ba9e0272fb50db2db89f97e32c9b9265cac19c81edba31fe8738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `580da07a034822c5118abc490f7f341973ebfcfc1aa5824a77f928ce897595a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1290dc6a242321594bd753eb39fdb35f3fbd99136d1e5a446dc2a5699c7a71b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df4e53fc89b04909d27938f2d3ace389e176283e875e4b261a4c9846f732e55a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3d0be20603e7ac20d5d1e10261a12ef5b900cf496e694ac2b7b61f54a59f819`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44d638f979e13ba1c9123704b1c6f0751d909aaaf6fed8fff8d4b856693a512f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a24570a6fa713cd54509919a9269a1ebbe40de5ff5ea90868eb543d95814bc8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2d8bb5ea980937c0b94ab0bc9dd393ebd11722b5b25361073b6f3f387bc7675`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e547ec5f26e090f128272405d2fe99a5d577e753743adf113e15ce520386347`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ddc1544a56f8ff9f21f5402de78df45cdf000462fb941f37dd4b47efd7c1af8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18004f1502639fbb1551b6ddab1accef2fe50c6b1ee145b4d012b04969cc8b59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c22ab9f64015a0c49bfafdbbba8eff69f473b9cc006712f1835c4893be56ac1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6a616465792c3722c8b76826d04d5778505763b8354c950580c9b72ff49a725`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afb3d0b36a7a9e3ebe19fb7c7d35c2fc756f3ed93d8c5d0793b24646d37d28b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abcaeea8e15a68d3b6caa1a4ab090e121a8bc54ceb304d7467f85164e36152c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66ceb242563bd641a30d45e0d082775898cbd3e3e1477cd15545fb0e4ad6188b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37469e1dc197b5a7ea04b14d806f3c1f0207f5d67333dc31581affa9b0d3113d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9df466503fac78ac8e69eb5a99a7e6162980044708f17d3e40ef679aa7b20480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d95303dd5b1000ec10ae14a1b8610e3a50ad164a1c8c21c623bd12fef63eb30f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f046999c7241e5739820d26da073fd757280f8a76a790071aa179a6f52710bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4f459eb8de4c4501c1039dd3d9f42f82429bd523f733d479bdc7277930e6b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7421ddbcd4429f075c7e16671cb10539fdff2373fc0a544ef05f4b4740464cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `984808030879f812020586eaa37181398069b7e238b0f3635e69f22a2b44776c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3114e49e187e5f66889371c10440ca698b3597795a064eb43cb9814ed544cdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23f82b675c55cc6b1a686ac84ef2397d3a4f40660648d0746f63ef64aabe9b3c`.

I checked evidence commit `7ae5464` against pinned Go 1.27.0 `src/net/url/url.go`. A nil receiver returns nil. Otherwise Go copies the URL struct into a new allocation and separately copies nonnil userinfo. The Lean model copies all value fields and uses distinct abstract identities for the allocations. Its freshness theorem assumes the supplied abstract identities differ from the original ones, and the direct native check exercises both pointer inequalities.

The pinned Go and Lean comparison at `go run ./difftest/net/url/clone` passed 49 boundaries and 20,000 samples each for seeds 17, 2718 and 65537 on darwin/arm64. Four independent native and Lean fixtures from `go run ./difftest/net/url/clone/review` distinguish nil from an allocated zero URL, nil from empty userinfo, and an empty password present from one absent. The native fixture also changes several fields through the returned pointer while checking that the original retains its values. Six altered observations fail, including a shared userinfo pointer and an omitted raw path. Allocation layout and unsafe string sharing are outside scope. [Independent control](../../../../difftest/net/url/clone/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
