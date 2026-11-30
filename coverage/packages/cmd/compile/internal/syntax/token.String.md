# Independent review of `cmd/compile/internal/syntax.token.String`

**Verdict: FAITHFUL**

Generated token spellings include an empty sentinel entry. Out-of-range IDs use numeric fallback formatting.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the lexical oracle on 8,514 fixed and 60,000 generated rows using seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal fixtures reject nine mutants. The scoped kernel axiom audit passed. The scope covers portable numeric IDs, valid fast-table accesses, signed rune carriers and ordinary ASCII identifiers with at least two characters.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/token-helpers/review
```

Evidence SHA-256: `3a8623d8c3c684b68aa3b752690cc6e243f45045c497dc40f969dff8aa91f43f`

## Independent review, 2026-11-28

For a valid token ID the generated index table picks the spelling, including the empty sentinel. Outside the table Go constructs the decimal fallback. Always using the fallback fails three literal fixtures.

The pinned same-package Go overlay, lexical oracle and Lean matched 8,514 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. Seven reviewer fixtures passed.

The preceding digest was `0ff7a9aeb5e208e127b3fa7ac76173c4e2e9d570e735fd44e7d55fa9424a6342`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `677d29919b04a3de3c187a5b230704aabfdb79ca1a0e82a35aa35c72d2eb5c78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `351cdacb5569f63a8d43278206f4bd20063ace18b37b0adf01d4da862c0a15f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24678b879fe44aedb9acee5a42be3c8abfa79742d34772abde3feb16cfa18142`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b943940e106bb30edd631d9213bb16e576224efe46a0b8883bd9ff90527056ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `356c6b7907115ad730f678a7d95cf56c3fa36d61c43d5e23284a8fcc1c10d4f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e21b7ddaa7d379674469e022baae3f0174a9126866821572ef86157b4837e2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c03eea371659d0e2055cc2b1ce45c58f51c1a6228b30bfd6b890da2108c7888f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9a5a6a893c87d6220acff76012214b1ca2ad6016c4a5f18132b847422c1a0ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7bff6e80af1c4256bf038669810dfdb5e2db1af559663d9194c42ad101bfd72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa221a1cba376b94bb0751bc3239d89962434f2669ea1983389979db784b9595`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aef79428855f9df84ca62729224eb0ff1a0dafe63a1d46143e070f51fe164aee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29b28128f8cdcf93b0fc21076427432ab76417b2ca21007f45ad260378d9cb09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f40724a84e456b705d750ed70c870aba36762096791032fc65ca71526a3476e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdb2caf7f3e80fac486c02d287dbf5d3322535f23f1a5ba509443ed56ad3b293`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14594f6418e78d5a0108b03755a1d1d5909d6de189efe02acd80c06adf426c9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `795a21e98eb71c3df35875b41072f297c1e733ef9a98fa5dc4f45120d28a648f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e3cdc27cd3112d24e215e7b211332f4e8e645c54768f39fc741d9b15b7cfbb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3592b04cdd56b7eba38e47fa0c9ecf44842513d55216af569bb9d5a701715267`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
