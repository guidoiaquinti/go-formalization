# Independent review of `cmd/compile/internal/types.Type.IsPtr`

**Verdict: FAITHFUL**

Regular pointers match while unsafe pointers are a distinct kind.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the oracle on 60,600 cases with seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent fixed fixtures reject twelve mutants. The control also compares 60,000 full-width nonnegative array bounds at seeds 59, 149 and 307. The scoped Lean kernel axiom audit passed. The review covers ordinary initialized type metadata and the valid kinds for each accessor.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/composite-access/review
```

Evidence SHA-256: `0e7940f305ca9a8ec62ce3b23cec3d88c85ea6093488f3c3cf46842b8d465cff`

The current Go 1.27.0 darwin/arm64 replay passed 60,600 Go and Lean rows at seeds 17, 2718 and 65537. Thirteen fixed controls passed and rejected mutations with counts [1, 1, 2, 3, 1, 1, 1, 1, 1, 1, 1, 2], and 60,000 additional full-width array bounds matched in the reviewer run. The exact element pointer and channel direction remain part of the comparison.

Previous fingerprint `6a7442c93a64b2db090ee484257de6e2c34b71dc7b5e5034a4e42bb8188fed65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f1c34217373a1456990f321bb036d36a5a4ed9b59d2003d5b1d5e63ab20db63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da3d601e77a7d12482ccf0df89329e724a85c66c15f0b199afff27b0a82193f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d64f03ac20fe818f5c89b2c68f73ecf63240501ee10289fcda8958b5ab19eef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6459f9c66f6db1862d9c909a52e5fd08045822dec56840ef962bac622b1a125c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d282fb34054673a103edd8f229649313881967ced45e4bd3f0477927e21d69f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7750297e4f1d2ad1ac8fdf00a689bca8cfa60695aba5c610fa3582e537edf0dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f68c16c155f6b41190733112460a39db1cb417b05c0c045b28caf885cbe6f682`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34d9bd53b2964996278f97cf63ca9513f7e26f0a9a423c4607cc59f3679da22c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66e60743ea984315b1b6af5038155fe5077647b844116e302b87a32587f4776c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e8fe60ca2e9d5507c97ec00bbea991955ebd3bb349dc7a25f2882a690248dbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e54d58353e48fd949ef40a92e99d02be88eebdd4bca4e5462d021be3c46efb23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f69fac55b6dcb20f5d4c133e789a8d8adb25e7f6585231d64dfb68c70758782f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a38f73281a5e3c2f2510764834ffd56bcce47cdb208ca171c75c75acd8e41401`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81c55ae7c59e0f80dec93237be6695931a75a08da8c7c5c36ed02b3041efd637`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7c8881245cd36ddecbf52449cbb4de58132ff125347a5eb444aff6d33d92f73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ca4c485c8eaf700cdd9e95ff4a95ba7d4f0d7a7532f04e6d5d56480567197d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35057e347351d5848e76125602ebbc1ed622ab0f5451361d8874c6e7cca3188a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd28f9e8a6168622e71c8f22fedbc7f7583ac33dd041f4e32085c93337473dcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f31a516496e862f70ca97cd1b610ea382dc197ff75ae49caa8d4150209a12ad3`.
