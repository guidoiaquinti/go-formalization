# Independent review of `time.Duration.Nanoseconds`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DurationNumeric.lean) · [Comparison](../../../difftest/time/duration-numeric/check.go)

Evidence SHA-256: `0dfa6094c9ba724232b68840e4f744e5029f211824b384297641b8b68acb189d`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e85cb0bee7b1a16d34735778ab6dbdd4a6ea2bb7ed614972576a8583585855d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04dfcdcd1e7c80f070b85dc2371b7fa320923592f7ac185c403b8de5718a17c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d278505c413dc8d49bb3bc340f660b253cb6e396a263b70aeb36bda9e5e5ecd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9e57ba7268060580765ceb31b47070e9658b3164218f2cc13b1145c0ac3fa4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98fcf8038599fba4464b38fe1b9e5d391363abec2dc1524b958fe7dd01cd07c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `293a21e5db15a9ac7af6f9752209a6b199c652564bc1f2d9851dc5715dbca6d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c9764e8105d68aac70759643d2e8747882d50272b186069c07c4c9a1600860e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `839565280b70fcb1754ef9165bb7e129a723030dcda81ea50bbd1870dd5a79ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `764dc51193a5a0bc561348cb3f055880e2b4121ffb4d63ebed4a9fbc37a1378e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `027805540ee9596e85f80d4287442a4816800beb6b6049b2a84243b7f08e17dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e7d836d6e1488ecaba8a28d26bed849f9615b86f952e92cf144fcf8ad6b4d65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `643ed8b7cca9e60ab6151ae9fd14906fe9e342436e0e00abfed86316b3582ffa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0498f0779f5141d575e4def73993cdbb25c92d5e59f5d0dbfc6bbf0e630c501f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7d01947468c7238a3bd0ac504e2900c65f446b21849f20a9eb1801cd8bc3704`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c82f1741695e2055b0b9bc8a0a276955d0542e1030ceb2c30b4404591186e45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ed7f940acfa8945f9bfec2d999992d5a4b0db5fe7077034e9d8a3b59d9ba1a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b8365443672bd3d4b004b50de09abe67a007d3ca48b381b5a7f8ad7868acde6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fde565bf432016ef16e9af6791b36e30b0141780fd79f5ffd4d2c5e4d4e1956f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `add586d789c369ed819a38880b9c2cfe41c3a42f032c98da69da1f310881cd5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb39db8236c27442fe91cacd47e2b54f78a129b721809cc8e3191c7def2b1394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd46c245e12fedaf9b4becb0bd83c1d1244e815758864cb6784884b42c0970a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf80fafa4691c962b758748109c85aa1ed55f861e7fe7a04c8840da49d4cb560`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccc30fc206c8e6035659612ecab2a1ecd9996b014ee00337243e84a16c1ed02b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12a424f8587e650f2cd6bda5af6a4765f9e14e9760230d474a0bfd40372f8a48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c910ced660b6831361db62cc92214d5658cfc9126c5bf41b96e900c952ae0c48`.

I checked evidence commit `c98bc74` against pinned Go 1.27.0 `src/time/time.go`. The source returns the signed int64 representation directly. The identity theorem covers the modeled domain. The minimum duration rejects exposing the raw word as an unsigned result.

The direct pinned Go and Lean comparison and independent oracles passed 712 deterministic cases and 20,000 cases per seed using 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/time/duration-numeric`. Nine independently selected fixtures passed with `go run ./difftest/time/duration-numeric/review`, and twelve wrong observations across the group were rejected. The modeled input scope is signed int64 durations and divisors. [Independent control](../../../difftest/time/duration-numeric/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model returns the signed nanosecond word. The control distinguishes the minimum duration from its unsigned interpretation. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 712 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `6995876b9d1d8aa0194714af07b49614edc283929606bed1c836d4be91e5f801`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
