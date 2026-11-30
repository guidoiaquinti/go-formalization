# Independent review of `archive/zip.Writer.SetOffset`

**Verdict: FAITHFUL**

The source permits any signed int64 offset when the count is zero, including negative values and the minimum signed word. The exact zero-count update is proved. Any prior nonzero count raises the pinned panic before writing, including a previously configured negative offset on a writer that has never emitted any bytes. The native trace checks count writer identity, count and unchanged comment after panic.

The author scope covers metadata configuration for nil or synthetic writer states, raw comment bytes, signed counters and failures. Archive output, I/O and concurrency are outside scope. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 360 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal controls and a native state trace also passed. The trace checks fresh oversize errors, unaffected prior state and the guard on a repeated offset update.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/writer-config/review
```

Evidence SHA-256: `197649784caa725e9ee7a81bdea5fe4c0677aee482561c53f9a124a05460690a`

Only a zero count admits an offset assignment. The pinned trace checks negative and positive offsets and preserves the original count and comment on a nonzero-count panic.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 60,360 rows using seeds 17, 2718 and 65537. Seven fixed controls and native mutation traces passed.

Previous fingerprint `10639ee51c7a3bc680656f56e8b75fb75fa4ca539e49940f1ab83526a72bf240`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a845b23fa5bd1526603a5eb06db9e8575fbf1cbda8dc2345b2fa895007efe48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d14fcfd50a26a18d42865ec015b3fe2077401e3f0e51dc974e39199c5b5233b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bd4eec1b0b3644b315cf65f62b68d8186f260d694cedcf02855d11fa30d51a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04b5f2b530e75ed4d25e11c4c04677e38c02982c40b3b6ff080c9e9a0b1d2628`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c3eb3de22daa7e55625dd3650c003fc8533425f0d4eaec1272640b15ad898c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9b5617a9268bd0bb5313147dbb9839968799caab6c1e605a43d7d9622811492`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7a1f691f30c0d7367a230bd08b4577d776fd70cbe99100456584d0345093bf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d03acbc03855c9b1963c4de08afe0c291511b7e2654d23f6bbe9bd98a9d42e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `434cb00873ee426261777dac5eaf5ec9c9809e7a51f562d8873f0e1327ddcd26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `072e7016d61d3f9c46fbd8c10eb48ad5abd4b5649697916c6ba3a74256500e3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a403227922351810f7570ef9cce163ed3c5e1e07a81266ae83923bbe8c53a8c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4209f2fb4b04af5c75a3d864a10a81b8d6081ee53d2877a356e4b4df1e04e7ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10235bd6b4a99c969e5ff8394b7f1cd7ef1091e040a98a5acd46da86b66f929f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `759cacc102d9c10a22c895fd8f4888106b39d09938210ad925cb3684dcc1190c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e566ab90cfbb68acab7aef2d7f9a28e25b0fad5a8181da214ea038328cfcae19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eead2fb17b663161ed8a93d2624411dd7042d1e78a1ebd0b00c9ad82cd4a2241`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `694769c688e9d9c079d1e066de331e6a018c7b18a34f162d7229b3a040a51f92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2354245b26515cf1bdef5eefa0a811011ad5b5d8ca574d8d03ce17467a630a12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4ade3e47bc535d6a0db5803c53d819b7ab2dc5f35779b9ecc3904c1b51f6075`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74b4bea7d65829045aea0445212edfbdcef6206a4c48e89fcc27babbf5491359`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f93301a263a97db8a8b325f9117b7d4d06b2f59849edca7c24eb0d1fe300b03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfe4d38f887a04fdd7634a6b6d455a5925f7c3ed99f93b22557a3daad5bf9224`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fe06d3d89c10af1aa9515fd81a4fe691f993957384da21d96dc18a856da9f59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0d7a262eed19b45cd084dda417706693c7b8f619c316bba2c5be9a5a6fd2778`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80af5c29162e5863e2184a68cd46591ad914fb518cbf6f4c48643cf839a1f98f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
