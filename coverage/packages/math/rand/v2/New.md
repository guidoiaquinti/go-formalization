# Independent review of `math/rand/v2.New`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../../difftest/math/rand/v2/word/check.go)

Evidence SHA-256: `ba0511480f69b2e5d8b5b0075b8a8603db248474282744a3f68078ed0b437b62`

## Independent review, 2026-11-28

Go returns a fresh Rand pointer retaining the supplied interface without invoking it. Lean proves retention and the native overlay also checks fresh identity. The control distinguishes an eager draw on 68 nonnil inputs and dropping the nil-source constructor on one. The comparison covers 1,536 boundaries and 60,000 samples.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `7b751f59b5f58747d14ede7acba6a87a3fe876a2799c33ccaeea1ea6d26c61f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0388a09e9cfee7d2b46f599fcceddd4116c16bc3ca6e2ac3c5645c88014c7ceb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `112ab4552ce8a0914a784896574ccb88aa7db2af29502da5d7be7ee1ad9fe5f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d11aa88d67159552823277d210148225286524259056f1fbd61d29f2346d712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `435a3a238dec9ffb2067fb2a8013b5981390da29fe085a3ae52d5d42bdb00bea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ffc4a670926b321651e321e4ddfc818a5018e6f25689903d776bd57a3319786`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4712c7fa6b0637e386d8fd89b8b40c338376bf0c89dbff8fb388f8b53b960899`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c249a58ca6b66e1cc872b137cba095222258c635e5dd8f3b43c1fb9a797ea01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dbc0cc8da41d8fe3ea0e2b69e73114feaaa1ee56a4dda1da9b0e8f28bcdf59e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b474b4d2115d5f09c8841d979774f18668263274a3e6ae89f912cdcd78b1dc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f376939264c18c1cd32eb1d7fe4cb9090cd4fa2724a943c53c2e07e1fde002c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ee41627a175a275a49ae5e429609d08e3b198da6271b0cbb0875b7398c30212`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7da65d404fcdd91a103ac9c3eb2b45d5e2dd163b74b1b45b94c872240548b76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be97cfd270d4ae295cce36f4cba6664f56c1590175703cfbe21caea1d0885ce0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `595152428dca946bcbc36137a9e32f473e201f6eb61d3674bcb2c3691d7c43f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41b69c55af0566d60f32b328e1090409962cbfdc61a6f8503049b07f94b00bf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed532507e2c1335687995e971df68ec4e4c80025db375287d56bb8104828cc2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf4f0be3f5ebbbe6d9061354bc4c53fdf10fb4cc050cc9c690693510032b62ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86fe279f442e6d6f47a3eda1de1007e26b5f27f858b3ac7fee89c2fb0fedf50f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `459d8401253c868cde4b8b80a96c54dc95f4881595e6a33faf3a6e293e0a3854`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dbc5dd1ee5e84ea8ec8879ade460a2572a36248d40a50bf00911bcfd351d8e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d5574291976a017761ee0ecde1467dcc0063d9676b49f242af784bca50f39e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96159658865be755df98c1270ae2738bb7eaf358411a33152c7741fbae16661b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `362b38d7891140c95d342261539abf506bcfa96f79a3154ef6a6d30bcd23b7d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `695bfc07b0e6077f79d04b126f99d652a0a1710d20a20419b4296f55f28de6b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36426fce5d47a6b6acb0d3880ce26a16979ca48c4ca3aec99d9af25c72984087`.

The native constructor creates a distinct Rand and keeps the exact supplied source interface without pulling a word. A nil interface is stored unchanged. All 61,536 author cases and 69 independent native and Lean cases passed. The author seeds were 17, 2718 and 65537. The reviewer control includes zero, all ones, and all 64 one-hot words. [Model](../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../difftest/math/rand/v2/word/check.go)

Native 32-bit execution and arbitrary callback effects are outside the review scope. [Reviewer control](../../../../difftest/math/rand/v2/word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
