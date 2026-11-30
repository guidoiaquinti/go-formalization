# Independent review of `net/url.Userinfo.Password`

**Verdict: FAITHFUL**

Evidence SHA-256: `6ae5d7d8b892387266c7f390d7f2a81a5eaaedc1b16ca1cf1044805863f88d37`

The method returns the stored password and flag independently. Its nil case returns empty and false. The native fixture checks a synthetic nonempty stored password with the flag clear.

The current replay passed 66,043 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 7 fixed reviewer fixtures passed against Go and Lean. Returning an empty password whenever the flag is clear failed a literal case.

Previous fingerprint `5b49b2a8e19831b815114627f7d5985bb2fb105513858e0a66f91a252913f976`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd844f96910d8cc2057f945ec9fe3556095ad9706130fd574829f64b7b40e55d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56880240f7b42a1bd1213c025f51c2c51a0d8b331b8ed4ba1d25aeb7d8781338`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c09e19a481539d35c17eebb8a7d2e6905d64bc1c8f8439264d692193246af615`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df0c76eb14bacc2726bf4890b49ba580a2a328f8324b0003a4ffedff824cfeab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e7c62f4412f20c9e0b3b7973f5bb23ca24e047b5dd12baaae620f40fbad9268`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fd29b694e28201039cc94e08ec326241a3319ee4f5726937d7756442648cffe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9b7ef4d8461d165e79e25ad4fbecac204b0ca2d1bfbe7ff0f2cb651ef80f825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bea1094e44a5e1b38e24f6ea467c4e84186c2750027dc01de1b45719e336943`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ce2760943244ab9d34a19f55cee49c5e45480ef8d83ed41ff624c58f12069ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a493f06b6c5d8821a1fcf12b3a5cd6a05ec1c486adf0d1493b9689a1ba7f8058`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0375dd45a910efa9d4c31f82978913d29af16c6786a7b77162241d2b099cb6af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4143dbafc8d0d9d4fdb46ffe8eb0d445f7611dbdfcdcef436b5f4628e5aa52d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `716481b23e6b135dfa160e1cb1010af758a23d17d3290f82b6b9321321264f11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9939d9ec4c355ce515b0066761eeb7a2e1297f373665c3ee09a33d15b750b67b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a34c7969f253b8512747b54ec03a9d8edbabe565e3c63451f8b6e9610fe6546`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44e6db88d796e0b0262f5aee7bcbd71a2b4a2682f609248912973efd60f6e002`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77706e2269dbdd6e80bf7c8eb69c2c9ed9e8d08a4cfa8b92b9c8cceeba71a58d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c748264379c924e551b51059efd8fd6d3d6208105fb5e2126a92adfc9c3e2b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a677de60d1257a536b148d7f29d053b6a5b6a9fba1698df632abbd4b621e0b7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87c45c402ba1edf89c6978d83ebabcbf5755b0edb07f8dc4526f8be244c60bd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b9c20bb7a33288c285852f4d3e6c1193cb1b9bdbcc821f465213352e594e5fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e47b03c564fddb50765783a5fb35ae7e30846cf9d14e2eea2358ccf6cdad866c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caa1fa697e526ec671d612d74c05d485c1387f2887b44145b4406beba23c011e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `339d892f020393285f5f6256945bf94b0a00f519931d5569924dea830f2c07d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec235dd3b4606f29a07681a407e3932e1d0e3ac3af621e4e532fbb59f2aa5a60`.

Returns the raw stored password and presence flag independently, including a synthetic nonempty password with the flag cleared. A nil receiver returns empty and false. Pinned native Go and Lean agreed on all 126,043 author rows, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Net/Url/Userinfo.lean) · [Comparison](../../../difftest/net/url/userinfo/check.go)

Seven independent native and Lean cases passed and rejected seven altered observations in the shared evidence. The registered scope uses feasible raw strings, with constructor-reachable, nil and synthetic receiver states as applicable. [Reviewer control](../../../difftest/net/url/userinfo/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
