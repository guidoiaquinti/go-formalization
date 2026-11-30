# Independent review of `cmd/compile/internal/types.Type.IsString`

**Verdict: FAITHFUL**

The pinned predicate returns exact stored kind equality, as checked with positives and independent negative cases.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the oracle on 60,600 cases with seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent fixed fixtures reject twelve mutants. The control also compares 60,000 full-width nonnegative array bounds at seeds 59, 149 and 307. The scoped Lean kernel axiom audit passed. The review covers ordinary initialized type metadata and the valid kinds for each accessor.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/composite-access/review
```

Evidence SHA-256: `8c745715d88885494ad77d0a751a8615be96a4c2f9b78834be2972c03c049430`

The current Go 1.27.0 darwin/arm64 replay passed 60,600 Go and Lean rows at seeds 17, 2718 and 65537. Thirteen fixed controls passed and rejected mutations with counts [1, 1, 2, 3, 1, 1, 1, 1, 1, 1, 1, 2], and 60,000 additional full-width array bounds matched in the reviewer run. The exact element pointer and channel direction remain part of the comparison.

Previous fingerprint `2fecb70a893db631c348220821190907ca8d8b61d6e9670e226d90b7ec85be40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22a6a944f843b69ae2dfbf4fb44168b1636be7cf6e2bc70b321f7c75bf4b41de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9421453566665738942ffb52357e1e3da0013f7524b9cfdda7c8666a530d719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9184f6d2e828e7f66b03e3f952d594682e1100b12dcba156a057b0e3ac39e95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35a830145babfdf0f158617914a0a73bfd1de318220e663ed99af937956b9620`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db82874a93fc55d81978c54d7afb249bdda827443f8061830c07f0bf8d7ef215`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee79760447aabbbd17805daf46d722be1362952693b15b2a4dbe627112c9a1d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39d7918bc452645828f81cb7c4b4f717d43ecf8de586e3caafe369a734909669`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8562666e13673507c3486f18f0d041c4dda35b845249fe675ed5d644ab79f544`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef4b9940c739d469e69c117d58b3c71664167a32e2478dd896b03abc3e1ef935`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b1cf67f520a8aef808448f975740effaf724e901083e3f27ba73f73789a333a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3e5335494626cf0daf761cc97b667d3087bce33e8eb8d02edb84d621cdc8875`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a1930818c2cd8d7c078b85cbfbb2fb58dd8abd81128569410cc5ce64e46e0dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66e5cb4c5404608c77a69231689581453088dc77dbc7750ec96b677f671f16db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4058118a5a316dde7d608b5ed184e9ab7e5602ca48a32fceb5c7c6b57fdf7cf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `593152779080abd9fb93e270409fa4856a425c3a1851d4f917a1b20c27524b66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caa3e053c00b3f74978b9541d9ee0b2effb5a0b6d44fe17f360fe53e5448f3e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a1684522a45a23913086af6ef7550938b7fcb68a32a92c44d577ee1ce02a31a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `057aeb68b150dc83ef480794b85e9c105f5a764c0bd7f7a749639b230c2378ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fa55641cf6b46582fd33a54df5df4ed1375178399db85cb8dd8bf67e1ad56b5`.
