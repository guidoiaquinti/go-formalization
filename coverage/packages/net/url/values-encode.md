# Independent review of `net/url.Values.Encode`

**Verdict: FAITHFUL**

Evidence SHA-256: `aa12a26ff9d280c6e7c7cfd4fe6d8eb3fae2990a9f0b8d728bfad3c6bf6b072f`

Encoding orders keys by their raw text and emits each value list in its original order. The repeated-value fixture rejects reversing the emitted list.

The Go 1.27.0 darwin/arm64 and Lean comparison passed 61,350 cases, including 20,000 samples at each of seeds 17, 2718 and 65537. The family control passed 6 fixed Go and Lean fixtures and rejected 7 mutations.

Previous fingerprint `f34fcb6acb0864fbf0c1bc27680220588063ea7319419ab32a319fec4305cece`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd226ecdf3810b0f16d98dae199aa47dac73cddcf1cd1fe02196ce73b6a39116`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da1c190425df5c0da7ce033de235afef89a892722d4046bd126b89658eb40cdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d250f35757b21dd1a97c8422a5553164fb15444fa39cfea85d8541473613bec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0333135dd86de13e8e960cbf010da7d67eac4bcb5d720644638fdf6d3bea585`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dba4218001ca172e442e0c179beb998c683a3917584ed2497c522c030134791`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `383f194f0b470e4a4e4dae9ace5201856b790e09d318414b1c28bf51f72a9123`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `302d66ed89926ea62dd43d5783d9d4f3a414bf692138293240f2f0807f4cd5de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcb1808ef575053b318adb84ffcb5b91bc4a010ab7c3f1c0d723c66d8ca0ec21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df3b047406bc08b919ebd421d88d73efcd2c47ec8fd5270f8cb097aa80087f25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `528621c55dc58939dd44d800c13c0513aedd6721ce9bc3637c9a6dd33200af75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `586d1cc05a01e27becb7ddc76bc4b6b7c1e59ff53d2a9182123bbcad2dd32d4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b39496a782bfe49f9c16c7a09aad738e018ca4c40ad9c4a3b6e0284582912558`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7747f1bfe4f098097dcea92f625c9ff05a18dde301834eb59335899e48565ee3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8da8f01abac1ce9243db5bbefceee63edda948e7d1799f7ce611f96284b162ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7080b1ce3470e5c1cd2a455b94afdefa85ef7ac891ff5a7371157d7b617ec70d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17f2ffc8cb1fe35476162b46ab516634b0994317aa0a6a57829bb7a481927cf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2eed8bb49ebf9c82cfb44191ffe96fe68a9dce77ec9eca67cf5ef74592c01b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f05bfa62acc1ab201df73ea34274d419dee4697afa43d1ec129c9d5a86141d01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c601b3de3149459f3df399300575e8dbdca0e6a4193c9adc374e962ef86efcc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41d5a99cac64a83bca4b47487f628da0872b42b10bf976bda891687f9d8a82ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc756f094ef92755b826bbb2aba40efdac8710dc7aff733be0bf5b555e0864e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46ac5488733f5d5804388c0966030d7debc5d63337bc62a2b144ba4715d57b68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41497dbee35d366299cdcba496256117a41e76cb11b2c8cc1cbd1c237f6a5900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c068195c948e593fbc4f5643771dce300f56c21de9ea47ee7aad10a39e1b381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `157448c23e6228f00e16079198b58c59ba1bfeeb66b4708a38575490bb9cc55c`.

Reviewed author commit `91920d8` against pinned Go 1.27.0 `src/net/url/url.go:1015–1043`. Orders raw byte keys before escaping, preserves list order, and omits absent items. The fixtures distinguish literal plus from space, include an empty key and value, and require high-byte and NUL escapes.

Six independent literal fixtures passed against native Go and compiled Lean. Emitting the input entry order changed two fixtures. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/url/values/review` from the repository root.

The author replay passed 1,350 boundaries and 60,000 sampled cases at seeds 17, 2718, and 65537. Scope is sequential finite maps with unique raw keys and feasible allocations. Capacity, concurrent access, and arbitrary external alias-state modeling remain outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
