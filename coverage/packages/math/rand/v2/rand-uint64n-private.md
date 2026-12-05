# Independent review of `math/rand/v2.Rand.uint64n`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/bounded/check.go)

Evidence SHA-256: `0cece425a868e697b1bb19e0e17535287edd32e477bce9453e433792bb21108d`

## Independent review, 2026-11-28

On the tested 64-bit host, Go masks a power-of-two bound or uses the high and low words of a 64-bit product. The source only computes the threshold when the low product word is below the bound. Lean checks the threshold directly, which is equivalent because the threshold is smaller than the bound, and records each retry. The private zero case exercises wrapping mask behavior. Native 32-bit dispatch was outside this replay. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish accepting the first rejected draw, retrying a draw exactly on threshold, and miscounting a source panic.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `2ce6754b6e2c86da82c86b7d1eeb211c439a26d7b6ad039bbf2f21fb26977231`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ac270f6f5c7390ca9bcc7f28e9d6f04639fae8e68c283bf9c6ce8f3c5ac009a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b3644b5f4f023e5f24ea2e113691ba9ae0b7825c1e708ab2d67f58a0e96b588`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30c8221b334b4d2ae5848ae6a05dc1f90e77fc377838d2e4757b7d4d1f3dcf19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec948524cdd6e1a2b74d870694aae41383d530af14acb701af1bf2210aa19279`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29f3fabb004946c96d2d4c91d2508717d7626f84909d49379666a146265039bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3369f27c5f060d5a9fdc1efffaf4dbd2d1dd9d73b85d72e364d7978f668f03e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2328049e68972196887007b56de6631390bbe28db4c16e79a29ee7d87ebc615`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `149d1d7c593e074aba4a2cdaaa616dced3c46e2d48552bf0f0e208128d18943e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf0be128261dbd93f336dc8fca6b98658b2568f1456d4c59c8cd59e69ce61d9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a34b5ad8f6c3f82e6f69b905baf3f58d747a3d47ce09a5d93a90b245628356e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6179cedc9993f71785910579c2137a94de8d85d3aa32f2780ba8b7a0927c84e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26a18b7dda8f0e4ac2cfe9c31b1acbf22034dd93acb6bb2e57e49b31b2df04b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51898b2db031d7a39ac1491de07d0c41d1c1c9203350141b3cd1aeb5b2a4d9ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebf02769a9f9e42ec55f2f3e31e13d82d1efc3cc44e965dc5999c870ec1473e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e755a3aad0a3f2ead967d395c99d6787437fa581470af8e6bcf2d04058f0e6b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b88c4654d699b15cdad1dac58f327293ab823865dc05efffc7211e8f82952c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6d2e6d2d6a5f85ad4cfc03453b90a9a05c62a72207ca4e9c3d7ec9b9ecfee12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d090057c5e01708dcb700d48bce54e71deca259e1e185d8b1d2aead03fc80e34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04f5e47c685f597fbaed72927c050d055c66b05e0847dd4f1e981e8fcf6b72a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2a84996b13d7a2867fb200f822b82b7c41c68b83f83acdad8e34b249ac92560`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6df52845f3345fc7c0c988838c67572531c280e144860f56b2589193427c3c17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `967a8316120faa0e87c23d84eb75ef278e91a1e8eae1f112941af9c003d73dff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc91089c3849d6e602175401dbbbd14cd72623b9a26f77345cb25f5cbfa28eea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4adf81f5748f88f86173736f7494961d36c8b4ba012f27a0161c89248009a742`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dcc123a01b8f50b845b947d4bdaa38057f51d799d5ae240bf4196a7bcb7a598`.

The private helper treats zero as a wrapped all-ones mask. Non-power bounds reject low products below the threshold and accept at equality. On the pinned 64-bit profile, private zero returns the full source word. Pinned Go, Lean and an independent big-integer oracle agreed on 61,536 author cases per native instantiation at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../difftest/math/rand/v2/bounded/check.go)

Eight independent native and Lean fixtures passed. The shared control rejects skipping rejection, rejecting at equality, undercounting the exhausting draw, and treating checked zero as a valid one-draw bound. The review used native 64-bit Go. [Reviewer control](../../../../difftest/math/rand/v2/bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
