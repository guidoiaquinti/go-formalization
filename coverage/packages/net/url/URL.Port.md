# Independent review of `net/url.URL.Port`

**Verdict: FAITHFUL**

Evidence SHA-256: `987f8619b1b0a10ddaeabcfdc670f98a5cd3a13eb4a9742015c8c8b238c86657`

The pinned method projects the port text without converting it to a number. Lean preserves that spelling and the nil receiver outcome.

The current replay passed 66,608 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 11 fixed reviewer fixtures passed against Go and Lean. Normalizing 080 to 80 failed a fixed fixture.

Previous fingerprint `1d2080c46576ef84729b65932537dbfe0cebf9061df54de226ad04b5159d7cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c13277cdefbcba549e4d4a8c4879c7e6bec133fbcd3a50b278d1ff71f2958354`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fc2b5d3cf59e2e4f5aa877cb200c6afcacf12e1190edcb3bcbfb031225ce4e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b425314036007e8fba596db2c9626036eb7bf3cf9a001e2b1678ab01ae52c422`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72003fa4d522b478c296357ed797592c57b5219a6f2a7a7d4872c925ab54ce39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `286b2cb0a8181dd1fde5fce9cf0546c9b084a7d7be09888263494f781c4c2609`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aa4160d098493bcbf287c5fe4335c05bd2ecc7f71e7f68f62694f6f1912ff03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3490c631c578cb49ba3933253f9efc7c05b8a840bf594a42e7ebc75533117ccf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c62d9ef112fced316b72d89973b3b3c9848e15e3390f9012e7a692d4d30a0ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce3c017a7355c2eebe9fa05091bd0cc8f56b8a18a05bd119da2ab3389406bdff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd66bb5601a38ce55f7dde1a504d51c48d270538afa98f43a0f1424b0e25b2c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7223284714d3780a6a31a9e659e2169760d674a9612a9594bcb2791a3e09366e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2293e2aa1977c764b024fcd901f59fbb42ad14a7c57b8f2429bc00b82e43259c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2a7ba7410918224c2e64939f33f5af0a4d727ad2abf9e4ccfbb1aba98586b0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfae3ee9bff2b5aa1b90a21dbc4acc4d95601ad3c82f17445a97e5eede882840`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68f05de939294ca93f1ca7ebc4b5a19c82841b40c5515477fd2949ed2097ecbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd625613c22be2cf51792fbd7e7f0a6f86fc7ccf723a50628aa71015b6abb03f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `543945d809ac450e84a6df8100ac16db4c0a14aee87a79787d604c4eeb7c727f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f416c172da3a2e3534bb5b78dd016e99cf7332848628017e7b8be628a8a97b86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `175964d576fb4ebbef7add620479cb442d16a9c05b633af94f8a8c3323676ba9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a101b5e357cc0fe6b2dcffd34423157021ea6161578084fdef8d5295c25a5bb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6b2dd862ba4e681cd823bf81e52257e2d5bc51838069b63e06396c706a83792`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2017d5c39c4a33756f84af66c61f0cff75f299f3786f5060e13f1e088849c906`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f257888ec9095f80b0f6aae07d29ef4ef98dc75b0578d8fbef6cbe18bc75d38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79ffa5ba9394318900c16b4d44d5d7933f91cdc3eaa5a608ffcc1ec2180cd2d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51bb749718b81a44ad0c8fd9de12d33b0ce79dd24cfe90886df3109b1552e60a`.

Preserves the exact original digits, including leading zeros. An invalid port leaves the result empty and a nil receiver panics. Pinned native Go 1.27.0 and Lean agreed on 126,608 author inputs, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Net/Url/Lexical.lean) · [Comparison](../../../difftest/net/url/lexical/check.go)

The independent replay, `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/url/lexical/review`, passed 11 native and Lean fixtures and rejected 12 altered outcomes across the group. The scope uses feasible raw byte strings and excludes allocation and concurrency. [Reviewer control](../../../difftest/net/url/lexical/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
