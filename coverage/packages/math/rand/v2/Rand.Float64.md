# Independent review of `math/rand/v2.Rand.Float64`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../../difftest/math/rand/v2/word/check.go)

Evidence SHA-256: `9cdfc7da62f9d96dc397982d546b6f9e2bef483a1cd6f6464fa9b0cbcb4d0b58`

## Independent review, 2026-11-28

Go selects the low 53 bits of one source draw with complementary shifts and scales by 2^-53. Lean records the exact numerator, which fits the binary64 significand, and the same source observations. The native overlay checks exact float bits and draw count. Taking the high 53 bits fails 64 of 69 controls.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The comparison checked 1,536 boundaries and 60,000 samples. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `0ab482499b25e2afbe99ee1f25d4a682960fb17c99aad9e85c374af8a71711de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e0085bb906289db350b71a66eec4f22c2cc605ed283152d15234de26658cd10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cfe11cfd268a43c7cf6fff9beb775a191c972691f0785b1cbf69813c1cfa334`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d98ff6b399aeb096ac52d6f186f5c192c8c5cfec1e10d1a9d76608078b47acfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e60d1e34a8ae5bf5c84b73b7a4941c16e6d1ed2a7ffe692a76c6a5b086bf1ff2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e7cbfa57e047a4b722d9ebd026b8ff6e6bc7d1a1c46c1dcfeae61889838044c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0a57e9f736ad2f71778d9218540931e90ab491d225f55422ffbb2152cd7f091`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7d695aec99c27181526e0a5f544f80f0a832dfe2d191dad9f66763b14d1946c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62217238bd67fe01ffa5e5e8b38b2b29b23584fdc6ad43556c1c7c6f2d41a244`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33c9c942c13725f5ded489fd8091fb4bbd49f8a05bec0e07d48925a1f811afd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9141820674516d472fd66992319282b04c4f44bc79e0a51d9aa005c42a4475ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a23c1c0c812e9a660c43998c888700d820a023400c99dcc58174b6e9184db7c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `547efe89f1615c33e5b8a17542ec16a55e6347b8b2577af2856aaa965be19e51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `541091f6b0eb8f10fe263cb5a2212257565a4c68418e74f95655a1dc3132778c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66eda5887bac1fc819f44e86261faffc341c10e14f33f6464c4ff0e05920c86b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd4a90eebc623530e11f94739144e5e2a64ba9f180c6e8559f05eea64e58e0f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b36fd3e9f9ae06a928461ac59dcd07bc8141c36b359cb08d8e6981a11889283b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9893bd75167bcfd6196ef14fc3dc49ae69a4d72a70c922bd065181b357748853`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84237ac65a9bef8fb520a151c6ce371fb2f8fbd73c71840dac36295a89fb8a49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80e34ec04f818e749f5aa763cdc0ba390f121a9abe59d50876fed1b3e923fb8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67a65bfb0c120b449ae237663d3bfe7a7af6777fe6ec38466fba7736926610be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac3f62174e51b3fabf5680fd50096af676b6fe2b2fe79ea6c1984a6d7ed220e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf04b956759dacad24923865922e58f6dc29969c9b3647277d96a421a17e32d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ca4e7c39d1599829afe4072d10a9f92dfed5c3e3d076ecf561e1a04c70ff2ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a50ebaa0ce0b11a338b65bd00bc0d161b8ec759dc3eebe5e4acab13944fd0a93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `297dafb58a2767027128bceb8ad5b8609ba742c9fe0341708ddcae355bbec692`.

One draw interprets the low 53 bits as an exact numerator over 2^53. Replacing the selected interval with the top 53 bits failed 64 basis cases. The native observer compares the exact binary64 bits. The native controls verified the identical source panic object after exactly one pull and nil dereference without a pull for nil source and receiver. All 61,536 author cases and 69 independent native and Lean cases passed. The author seeds were 17, 2718 and 65537. The reviewer control includes zero, all ones, and all 64 one-hot words. [Model](../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../difftest/math/rand/v2/word/check.go)

Native 32-bit execution and arbitrary callback effects are outside the review scope. [Reviewer control](../../../../difftest/math/rand/v2/word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
