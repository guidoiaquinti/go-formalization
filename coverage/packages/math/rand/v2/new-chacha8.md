# Independent review of `math/rand/v2.NewChaCha8`

**Verdict: FAITHFUL**

Reviewed author commit `56f4df4` against pinned Go 1.27.0 `src/math/rand/v2/chacha8.go:24–28 and internal/chacha8rand/chacha8.go:61–77`. A new stream serializes the seed in little-endian words and starts at position zero with no pending bytes. The first word and complete golden transcript exercise the initial generated block.

Eighteen pinned Go and Lean fixtures passed. The control checks both Uint64 and Read against the SHA-256 transcript published in Go's pinned `math/rand/v2/chacha8_test.go`, then exercises mixed calls and refill boundaries. Starting with a pending byte changed all 18 fixtures. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/math/rand/v2/chacha-stream/review` from the repository root.

Author evidence passed 1,800 boundaries and 60,000 samples at seeds 17, 2718, and 65537. All 32-byte seeds. Generated state and bytes are checked through initialized streams. Concurrency and resource allocation failure are outside scope.
## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/ChaChaStream.lean) · [Comparison](../../../../../difftest/math/rand/v2/chacha-stream/check.go)

Evidence SHA-256: `8f7c6c7c3d17926dce2c89ad88d6c2da33c47d9ec97b36eacb233654490e0f70`

## Independent review, 2026-11-28

Go initializes the stream from the provided seed and leaves no pending Read bytes. Lean proves the empty pending state and derives the seed-word order from pinned initialization. Reversing bytes within each seed word changes all 18 initial serializations in the control. The comparison covers 1,800 stream boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `63eee87d0da9b786c8415c0cea10ebb9120d96f208f9a25035e8c903e511c128`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71027a40f48abdc0800b30c8a61fc5a48f763a2fe3780c04e544569db7fe685f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9866f7301da485755debef6006389d8d168887c05e3e1c975c409b39e1a77d53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80ac1a690b645666466cacdf89efb684132b1138c78721af3e71a8bb874999b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec515197e0477734c671c58d20d0e6b9994d2c8c5c3bdb255b8cd2e193ebfdd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3c4e0efbef21b7e8496e9c41e10fc30888cb106aaf8df4cd26a4de56cf55c5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c6210a6c61650a5a7f8902a6f66efe870da1bf9308dd1f0124e68c0d9f125a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `584929e12fd3546315efca2c6141b37fe86d4e7e12dfb0a74423b78a9867bef1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52afa8ecd2cd6ce97463c62c588d8ebdf8dccfae77fb015725f50a27f9c9f9a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39ac70525c54832082f9d8b545d3f70db87b24ba611b40f1dee69dcb788d5d4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43860c173cb1f2561289e52785ee3d34d515f1960e84b4fd227ad23f2d701ff6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9431680fcaa51f31ca7005ceae9e8ab1a8a5b8a7eec1f623fe9613f76de6da9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b8d8036b94f61a63fcd7af51c11b35e98eb24a39f493bc68c7e71af3b8bcb42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10d08b6a5bfe7eb33ef9628e19ec9637765cf56d45021ef3e2fa95a5d279bad6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23f451124dfe85154ba1946692aaecf99e79f760a4e3003c54812a8f8758c988`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f5e0cb53d602f7bae9eac1f7bf9289649be6332f3ef5f842aafbd955db42bb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6473950cf0ba50f825e8387afdfcd1838b940ebb5d3ae35dac5326db178a4cef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d813e271d4fc42b8535e3570cee0fe4a9861e013b0d19dd9f56c299155253d0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93bdae43737155b8f3d60bb6d23b454faf86dffc12acbee0c1611a2c820b7e60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cdccd207d0526db2f79139dc2570a71aef2944f8dfa119e320748f25eb4dc69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79dc07a680f64f83d1a3dd1fe74e6e24c2d58aeb3cc15798f6cee0b8a679262f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f8ac154eaf38ab1eca20b0fd88c538c5d07163e054dac6d3ad89c5eaccbf268`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `707e08d7444a4e9ba11a2c479323826b5a366e660c1d49b3c1a1333462bb7592`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `949252069991c9e234bc14ad8850768d0c63ee8baa250b5720c16ae40111c68c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5357bff09420df32bfcf769f196f2f49960fc479882ba95d0914ef6ff4bac25f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4c1862cf21ea4fadf5f4abd1d82551620cbfe34b20423eec805ebe7e4220715`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
