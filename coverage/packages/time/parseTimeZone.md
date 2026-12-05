# Independent review of `time.parseTimeZone`

**Verdict: FAITHFUL**

Reviewed author commit `53c6eaf` against pinned Go 1.27.0. The literal fixtures cover the WITA exception, rejection after six consecutive uppercase bytes, and accepted signed zero. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 1,324 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Eleven independent literal fixtures reject twelve incorrect observations across the six declarations. The comparison uses raw bytes and the host integer width. The direct bounds observations track panic occurrence.

Run the [reviewer control](../../../difftest/time/zone-lexical/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/zone-lexical/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneLexical.lean) · [Comparison](../../../difftest/time/zone-lexical/check.go)

Evidence SHA-256: `878924111592cbd3d904bc17595f38f431d71eec6ad761587973238e173f132b`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2f8522b06e426ddb2b4c32a3007557b82ea2e526965019f964502c94833fd8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc77d0e2154ef3aede2b5f1b2a4e8198be8c76a6cef5ed613f453e5c0a6858ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1e6abc31f426c988edc4d356c0d879106859f75d9aa51026ad9861660062273`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `629b043a95e51bdf8747c3e0fd1260f4b7bbef91d03eff92ae2f841f27aa9771`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77084d46311b6a31d75f5854fa9c08e17ae5c3b388654d8760c31e50ad4e492f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7f330ff9c2f2c2b53e83336435ca75d72413e828a6971f20d34baa46fe0e489`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ff492892e70e1dc74b1c2878aef4e340bd13d10dd051dd38b326b21058347ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42dbf63528516471d39dbdb442666662991a1aa178ffb9046f22670b47636356`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e4d97c521bfc19a08ed99874578021711bbee50c434429ce67ceb3c98a19ecc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `899e8b1e98706fdde66d209f5db3b235a6d07456bdfd15c2489d7cb35270cd77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69b796c241d34c1640e73fd52e6d3fc0e53b29638647e1f5a0415547a8a4949f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79cd3909c785c03d2a0ca9f962fea669a7b093a0f89eb530f977dfd8813a5334`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e869cfec4145bc847ed82195d89d0d65705cd11919aca8d7970cf7a65dd4965b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6887f7938826f4a3e7bc883d7eec25d49ca10a2062403071cc9ca2cce61864e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6e585d0f74c92c9397db2de4037957325e24bc79146e8a6355c1e40b41b98cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d350e5f078078a14cd6179281fce8a609ec81b5c73019597742e6917799dc6c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3968bd428f7cfe491381038f60d142a3d996dc571606949426c2b6cfa3339aff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88799167275025ed218af135557250170eda0a48ca3bb4c7ec3e3612868c0b04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6f7313c4d81d66f4fa4754511dc884817b635c22ab0a2e7f5ed9501a88f95c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `557ee5ad01ec60ea7e7da8e68387e564f02a4f4e65661ac4ebfdc1a43bf41846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `964825ebac84d9c49ab64e32cefdbc969507297ed134296d025a90b3f56e3cd6`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The scanner uses raw ASCII prefixes, special spellings and the restricted suffix for four- or five-letter zone names. The control distinguishes valid names, rejected suffixes and signed forms. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,324 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `6a0af2da941924f78cc61f7a68809ce04a186b06a906955f60b0c74f27678bbc`.
