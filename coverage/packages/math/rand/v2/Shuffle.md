# Independent review of `math/rand/v2.Shuffle`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalShuffle.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-shuffle/check.go)

Evidence SHA-256: `2e763f992fed730a73d78d506b20124f2cc4da7f0d5d0068e5196284a98a48bc`

## Independent review, 2026-11-28

The package wrapper delegates to the current global Rand. Lean proves exact delegation and the overlay runs the wrapper against a serial injected finite source. The differential checks 540 boundaries and 60,000 samples. The controls reject reordered swaps, finishing after callback failure and checking nil before a source draw.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `afb8e58f57024a59389711ff8defb6b5c9f7aa836090748d6ef35da651f5b4e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6afdf97d975e16f73e43c71e35f3193d966877c37e2dfe968411e93cdfa77459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8bf8230fa1b9012d42dacdd2375783b3581936f24a6746575982da7602bdfdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `333131263ded9485b32141cc135c3aaf181645f70c21b298deda05ec31be6a03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6af3c3c526abee4108cff2b621f9a5469beb524279a5a5334373eb4f0f15665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `921e6cc48ab5bd118f73308b0665fa971467664b0a9118487e6738d1c2ee2b8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29426d0d0698a39ff5c269c019a07cdf651540ee9808aaf884ba629a616d7546`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6f8b7306c33f333a404b672ae2430f5d487ef615881e6d2b7c316e43a269935`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db932d13322ead52c63ab0898148fff099a769e4a91b5cd0947dd4ca472aa1a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92be44df455d52412a1b186cb86fe10674d7dea27d83bd671a27fd2d67709ded`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1832675fd34c385680dab58f41150152194194b43bf5fb83336e86e1681eaa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c684afdfb748429140e46cacc38849d9863607c2b24812345f26a250df23351`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71d3c366c31494999d26eb03696ecdb8bfd785f6beea9aaf601cb8dfec0bbfb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d27576599ca4cdc748129463c3ce0e77a783491e777e786c78ce9e831999fe3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90ade1ddee0c6ad9867657d1f58f62d5048d0291bc36d3c1682dacd544337bc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9463aa9c94b81864251dcbb85ea3f1437b2e4a7ef157c5a74c2fdd3384cbbb41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef94ba402b615affa48ff8ce7ce485eac3e4b145d25cc1adf97c31b362f12800`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0436122fc35f259b102fb7dadb3ba707acad35bb74ee6de11a2bb5a5f5437120`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01ebf8a9ab4e84df4b05e6cd6ed18ffad0e74ea0d5d6addd9e1bfbfcd0c127b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f97542a46ac13a7eec9f6e3d12e2a6d4cdafedaefebd559638329c473a3771f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `451442466a494d86b943d11e19b8a9dda9b9552bb6dba829ff0b908ab796667d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88b6a1886aa33010b302daf72392b98f96c21fac5d9b9bfa105ba106ce8382eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6b36112bc4bff54c9150ca4f363bca24391e7bb8c78eef4313dccac6e8ffc27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a948131f9ed49666cb63f82a642774bf9563ad8d5f1b813f7a07422d842bedc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8b06587a2eb1a9d9022fdc964513d7e994350c19be40d191a4801b3060fa2a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ead1254b3348bd408c80fda270bb652826993f435b5647086e1a4f86f23a48ba`.

Invokes descending swaps at the delegated indices. Rejection precedes a swap, and source exhaustion or callback panic stops the trace at the exact point with the corresponding panic payload. The exact package-level Go entry ran against a temporary serial test source. All 60,540 author cases and eight independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalShuffle.lean) · [Comparison](../../../../difftest/math/rand/v2/global-shuffle/check.go)

The fixed controls reject reversing swap order, continuing after callback panic, miscounting the exhausting draw, checking a nil callback before a draw, and returning a nil empty permutation. The test overlay restores the original source on exit. This review covers the delegated behavior on native 64-bit Go with deterministic callbacks. Runtime generator output is outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-shuffle/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
