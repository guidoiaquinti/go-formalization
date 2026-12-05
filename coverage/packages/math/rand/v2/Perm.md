# Independent review of `math/rand/v2.Perm`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalShuffle.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-shuffle/check.go)

Evidence SHA-256: `9d9228673c6c26b0d3b674e5097d4ba40a83b2339119994027c11f45e8d21aaa`

## Independent review, 2026-11-28

The pinned package wrapper calls the global Rand Perm method, which allocates indices and applies Shuffle. Lean proves direct delegation. The serial injected-source check compares the resulting permutation and exact pull count on 540 boundaries and 60,000 samples. The control rejects nil on an empty result and altered source-failure behavior.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `cdcc94090a77d70331a45c2b87a06fe40f6d51c6c7105774b0319fdae990c773`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce72a5828187b22c8bbb64dbfcd67c517ef2955c6fa89d1a8802b7195e65b0e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72ede5fe2483a00a45ebf1316844c2594bb04205aac357b58fbf0aff3abc85e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c9860f6a66cf4ae72d19ffe5d690178055e8ce92f2e6ba61ae423db768be48a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3301d973822c5b0719ea7c129525149a05f8d93974a28a5856948552cd13b64c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ae45e41cc42498a322a6a4ccd9919526197f15d70f6997d0934783e43704e61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca3ff8b8832008915b96ef1fff1d812c6faf40080c1057e1ec379079ba89b6fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `533de81ccf7b869427f779b4350b392746b743f784060984b24ea0cc8af59bb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61035bca168fc2a90b171264577e637295339dba591dc98f0ab4c8514733a511`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `919284028f9786d9071347d7021015a95648e3c46047791cb27df3dcac38f0d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0b7a4185b2d98bedec7c0a673261e8cbf250b29553fe46d98a004547a3203be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e02ea99f9f983050314321df0ead67b2d3e7e7b9a3c46ac975a4e9cd697f00fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f0330e713432bc612a836a537b4eb11198c8b0d41294025201f2dade6820dea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67ab03ed46286362973c0753dd95acbe4882e70aff150e14e68d8048b5808c2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c400715e8a389855ff4bfff2b622005a26f8d8cdbedd7184d8466c0c210786c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bf6c8f51be805136b6071e383afa53e769bd211d27266d3698c700e58f93949`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b855e8ea3e6fdc412e26d1a63e932b4a4ed6a4d8ba049a2b58169fb5115d111`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `649c86692b3ae0130210417073eae91430776df99a13ca395995cdf8fbb9bc67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eac3018bc948334e5d4714d16b1c8175644ae519b9d666ce000945698fc6a0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48b8351a2def48e7380cdf37d81f5cab87982e0f35960c6b99ca798815fffa24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efd3b200f36621d82bf15b13443186c3b46f593b487b784e9ba7b11f16c11e5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `119526a522f1c4296394a71c9b64afdd1e30b44d8578045284e8a86ddafa357b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a41ca5654c1662150de1dd0ee089cbad453cd06e14d92a02a25e478484b4dd2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0db7628658df6c09c4ed45bc5692c676a01fd15ccccdb42acd6e16defaf754b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edcf6f1db3161970767c6f6531ffcf73c1e79113c6edec6d6bf318942680175a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55ef6978c1e85f1f0c8cb87a48dadebab05a7f4a7f42a4fb10339760b858024e`.

Returns exact descending-swap permutation, including a nonnil empty result. An exhausting source or a negative length prevents a returned slice. The exact package-level Go entry ran against a temporary serial test source. All 60,540 author cases and eight independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalShuffle.lean) · [Comparison](../../../../difftest/math/rand/v2/global-shuffle/check.go)

The fixed controls reject reversing swap order, continuing after callback panic, miscounting the exhausting draw, checking a nil callback before a draw, and returning a nil empty permutation. The test overlay restores the original source on exit. This review covers the delegated behavior on native 64-bit Go with deterministic callbacks. Runtime generator output is outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-shuffle/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
