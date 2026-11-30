# Independent review of `cmd/compile/internal/syntax.Operator.String`

**Verdict: FAITHFUL**

Generated operator spellings map ordinal IDs to exact punctuation. Zero and out-of-range IDs use numeric fallback formatting.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the lexical oracle on 8,514 fixed and 60,000 generated rows using seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal fixtures reject nine mutants. The scoped kernel axiom audit passed. The scope covers portable numeric IDs, valid fast-table accesses, signed rune carriers and ordinary ASCII identifiers with at least two characters.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/token-helpers/review
```

Evidence SHA-256: `aca26dc1ed751f71a1e9185ab6930d8bd9590a673a7914bb600bc2108240b400`

## Independent review, 2026-11-28

The generated operator table selects the spelling within bounds and formats the numeric operator fallback otherwise. Always using the fallback fails three literal fixtures.

The pinned same-package Go overlay, lexical oracle and Lean matched 8,514 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. Seven reviewer fixtures passed.

The preceding digest was `09d6bfd578b6825ca694847991ab7711ab2fd078f416a427233f6b158b7a5df0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7efe4d95232835a873f2a50948b5b1b7e71475e7f56f76a23ba1c60f8cef7a51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b62595e47188ecb076d3b2edec3d531175c635e78139f87f6f6b4b4e0faf2d09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `466ce49213f55f677a1750b131c62ece710937fc19186118df1dff28632df3ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89302d2e86b6656679080b63b4062b30d161da2c72289867b64980fd12b08d30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47ab9ba1b0ea08ce79a58908a7bfab951ad4d772255a152aa71dc0db71d93250`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f3d4802e1b6eb710e865fff97016ad2ca2b36ef298460f42b63119eaf94a449`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a1f27cffb6969f07616d1f67024548c6d4060a546bfe38ef75d0cc8c1ffe590`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc65998e0dbb56bbdf63627fea2a25febc368bf45b330493d8c1d7def0a76b8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3858ce617bf04ceb7bff067fd5b2f34b0cbe767c68f26d3f75a75fc30726078`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f850d9f7a1be84bae037167f1a879bc30d2c53ef655fe9a7e66313e66610567`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63fab0b59fb74a56513c5ca30b36f2400d27920883e6651588f33ba38f834735`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3cd31c262649c8cb4373ea54bc76416b8323ebe8f3734faa51f07a29432dfc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df233204ac7a9de64511d280fb0544d24835a0541fe875e820575907cbd14680`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9d2dafb4d240f0ac51bf543e94ff8389dce08849e503af101ad441c7d118e5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54083b8e1c8b02bc9300920ef656d80a0ef1853e0af641b00c32a39e57e03ca7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ff2f01e9467fb0f46d99b77d9a0c04f94b7e4130f499b73c17943df3df9be80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37ff49d284dc8fe21ddcb9a687b597694afddaaf3a7de3f6249513b028e43f8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81d6a7a28d5a99485394851913321964b35ec98131e1c97a23f6a3eae2a920bc`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
