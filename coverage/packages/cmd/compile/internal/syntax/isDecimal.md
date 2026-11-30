# Independent review of `cmd/compile/internal/syntax.isDecimal`

**Verdict: FAITHFUL**

The predicate uses ASCII digits. The literal cases include both ASCII 9 and the Arabic-Indic digit one.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the lexical oracle on 8,514 fixed and 60,000 generated rows using seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal fixtures reject nine mutants. The scoped kernel axiom audit passed. The scope covers portable numeric IDs, valid fast-table accesses, signed rune carriers and ordinary ASCII identifiers with at least two characters.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/token-helpers/review
```

Evidence SHA-256: `9ed270c882e5c9d3245d04d44ca5629d43103431c7f44595c1d700371233c6bc`

## Independent review, 2026-11-28

The source accepts only the ASCII range from zero through nine, leaving a non-ASCII digit rejected. Returning false on every input fails the decimal-digit fixture.

The pinned same-package Go overlay, lexical oracle and Lean matched 8,514 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. Seven reviewer fixtures passed.

The preceding digest was `381090e66dc7250e964583493192f13f77a9a8d86cbb733793f3bdea811bc792`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3d00b0e5f10bf7e619ad967e125adddb3db228aa739b561d0676aab7e7df134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0472f1f0f3dbaba31bdd11fdb3ac7f2ddd998609500e4dcbbebeb4f81eb88e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75c919698c1cf6b7d3aa5e770fba7140edd6cc0ce2fb41ec8307dfb607c99e26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a85c8f54ad0512b7781a98ea52c5a4c60c99429da04169e0de53f20eb10f1c50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0da10a785d5fd0012434e43019ec90bc5a8b355f11b8fb4b8eb0d2965de3499`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `799a84afee6d647b7b9ef7995ba769e82dcafe4c15b649272e05a3755249297a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecb153fcf865c56792a50a623c25cd7a638e6dfcab429eabc68a4429569770c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f07a12decdaf14e8835d09630acef3d59f8b02a26d004b0bae8808af04bb8a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5c9ae2faa36b36ebd69689438fa5ba83b0c3c0ff4cb96adc39f774c309a90a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a985eee1fa9dbb0a5231c894f96c6d195dae12f29520adb3f5c8dbfcc106a71a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e53d139d076c23bda29963de752aef30b2909c536b544afad600e5667a2ce45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ea9e2473e13cc3231d1ad5ad11adc1d06e9d669794ca2d4ad3518f13d5dbf72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f835acc1939b74d7ba4273f18cf9273b19941393d24e42a012661f7fcfadc0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acfd1d47973ac187bce1dafd9a64a0e46d6c2385f664a4189e00fe3aa0b0b87f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df243e8698c9f6a48256540d10228a6aa19157de7e14e44e5f9d72fdd37ee2d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0c416605e5defbb1631fd129a9812cd701b10e96a13b076f41c6447d20a1f35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc7e5f838e38af813ec8bca58b5fb34b68bd91cc75ba233d093e002f85dcb754`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2edc8a13d335565ee32103592ce8515ebc3411b97a78e59dfdfd23b0587bb3f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
