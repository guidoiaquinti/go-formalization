# Independent review of `go/types.TypeList.Types`

**Verdict: FAITHFUL**

Reviewed author commit `11c0a2c` against pinned Go 1.27.0. A nil entry is delivered, and the first false callback stops the iteration immediately after it.

Pinned Go and Lean agreed on 60,630 cases using seeds 17, 2718 and 65537. Five independent fixtures rejected nine incorrect results. The Lean model observes type identities, nil slices, bounds outcomes and the ordered prefix of yields. Native Go checks backing identity. Panic details, concurrent mutations and arbitrary callback effects are outside scope.

Run the [reviewer control](../../../../difftest/go/types/type-lists/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/type-lists/review`.

Evidence SHA-256: `952c7ccf3e8d1a19cb2c140e45401dc6b40da6e2a1773a765952d3f4dbef30a0`

The current Go 1.27.0 darwin/arm64 replay passed 60,630 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed and rejected nine altered outcomes. The check distinguishes preserved slice and element identities, nil and nonnil empty storage, bounds panics, and early termination on callback false.

Previous fingerprint `91852641f73181c8f43d7a31e64d9bd6d4709a3bb56363fc474fdecbb55960f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ebb49f8f25f11909efc8884910db7f8fb5b67cdc18ba2e9cc5c08e47e55a4f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `302d61f425c63ca9883b29a0ef2cb45076f8744538d317d05e01e3553176fe1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `449d71e1135f06c2f746d64481c1f3749de250ffac5ed41bf617b590e2f61010`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40a2059424cf2d7a7614be5ce8a1bd20202cc4497936a8ec48c76c3db35aaf86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd7dfa5c9e3a5c76d5610bbe92c2998fbd31bdc1ad40ab9f5f3b8213d4a1a12d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e71e19e24066167bfc0260eeb6a0025e761956bb6278418cc58b60c5f2f492da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `970490bffd05ba4892dae489ef60a6ba94b8a3c037120567b935bf357925118b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94c69202c65d13fed94f2a41a2acef77d9ece337c5fccce3aeafdb8923720b46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38068e46800004069036fa24ec79f06cfb1d0e784b58cc4af64065c9f1199169`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0203ed51a2ef60fcb014bead58ec60484a8be32f92901bbf74dea2c8d53146d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16023242c41cc9c62d180ff0700a1a2b9fea3e93db4f37bd5ebe7a8306e4f91f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8796ab5149dcfadcca04b8741e21500abb168b57ccbb40d58bd3ea058b253c69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fb4c0c1b7f2bb57a18fe9ec4df8e8c8a88540fc5210ed0b35abdac9372aa570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3daccbe02892b5d6ee3720c6943c070e98cce6a07f36be0964a57bf0f813399b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d7dc1eae342206b383871cc9698258364a7b4ccd4dbcc69146823c76fdd8400`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b5dff25ccab74f6e1abadf1d4fe0b734e3edf4e63cb07fac7a7962740690f0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `367e75c0c90c2cd51f0aa6aef2c8ea9dd1e58e91cc486738722299e64ec20e4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `817c722dbeeecad41a695f664c1f92deee78b39fa6637e0484e869da87f465a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f1afafd3b4a411683736280109fe80e7b29101ad9fe9712edf2ea8d1ae52d16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb6ee575f8d3f4d3ab68bafc7e6c111fcbeae34ccaececbbd0ceb8d0228dad9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `573b0716e64f7e9dad198e3b602e9417be9be4f2126715059a8da932054a4916`.
