# Independent review of `net/url.Values.Get`

**Verdict: FAITHFUL**

Evidence SHA-256: `3c27ddd13153057b6ffd860ca51be2e2d2164c314ded0916a4200401e9cd8a78`

The exact-key lookup returns the first string. The ordered repeated-value fixture rejects returning the last string.

The Go 1.27.0 darwin/arm64 and Lean comparison passed 61,350 cases, including 20,000 samples at each of seeds 17, 2718 and 65537. The family control passed 6 fixed Go and Lean fixtures and rejected 7 mutations.

Previous fingerprint `fe29d1ffd2b71d57fdf8601f00a2d9e8f312b51227bcce9a3b3e7ec3d99147b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40a215071247d3db9debf50ad9d8ac9a2c5d2d846a10303149445e6f19165564`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2200bfa0c563e2a061f3edb0b5a0df4d8fa2dec0192b8fe748a4151e7e160f32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09b3dba180a4cca9bd4914876dfd4d9245f8d0c3562a65778bddf08ba4e35cf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccf6cc6c6ac0e1c49ebefb776ccdf9210647560b03b723070f87c8c165549c0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ecce54a967d20a47294c21d13f3e074070c3b90b8196126b2aeda66d5681bdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d094b01eca23aee9ec3d74629187d57051254defee14629e329593b284224592`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a356061247b446084135fd2f12cd3ca03df8998c0898d00a631036ca67939c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09cb57bab791ca506dc6af9e4722ad69a3b69e74cac67e594f8cc18e98c580eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c66f0f9002978f3c5fbbdc65f4967316c297343a70f53578d64a7609e9983dd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a00932b7b8fd2b3380aaed58ad25b68ace5241106fb699884f112b07fe8dc13a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18589ecb0a3d27f43dd7a65a7a44bbe12d676a4ae4a764a24b49baaa89c0c645`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81a31be042eed21d4f028b7c7346b20338558106dbe06b99f990446355ca9214`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f8e3593f7a480e04bb873dc7cbbf378cf86eced6fc3be38fd308adec55193dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdc9eb7bba2586d808fc9e02c490c4567231ee630448b946b0a580506abb089e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dea49c0e958844ba689feefed962ba446f87671402f8ab60b7ad23123a402a96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6cedc6bd7888f761a6b49b84654c47f9be0d3d290213f5b2cf01a78bcb49d14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4883959650d3c9042d53177994dbc872ce0801f725d210783be990ca2c8e329e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12b23a97e56fee58fa392ac50f3b14fb6dfb8081cf8666f9c82560486afc0b1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e11a468295eb611779e9111ea206c552bb1ca319b47edbaebd26781242c15581`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf68a33a7723754693e75cb1e89ecc6eb1913beba1cbcac61234b8405160711f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c81c1eb30263707fce454ce214c2897f268d7abb664e50bf6cc917006cfec2da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `284bf5b02d9878239c6d24a70076e74e2311a071eef2af0872732c3da6985545`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e02534040cb8c8e0624db99c62802099d7358567687186d65fb68dbcbbab8c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06970ba08558b11be530605a25d9ecbeea65a91892b6499d5a5a9deb4aebf9a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ef16e276f5e8eebd3c4d21e1fe3f446498c5e6cadb4d20036003c9a150bd2fb`.

Reviewed author commit `91920d8` against pinned Go 1.27.0 `src/net/url/url.go:898–904`. Reads only the first value at the exact key. Absent keys and nil or empty value lists return the empty string.

Six independent literal fixtures passed against native Go and compiled Lean. Returning the last value changed one fixture. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/url/values/review` from the repository root.

The author replay passed 1,350 boundaries and 60,000 sampled cases at seeds 17, 2718, and 65537. Scope is sequential finite maps with unique raw keys and feasible allocations. Capacity, concurrent access, and arbitrary external alias-state modeling remain outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
