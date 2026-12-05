# Independent review of `compress/flate.reverseBits`

**Verdict: FAITHFUL**

## Current revalidation

The registered comparison and control passed on Go 1.27.0 darwin/arm64. The replay passed 9,728 boundaries and 60,000 sampled profiles. The proof follows the pinned byte-width masked shift and reversal. Six control fixtures distinguish three altered shift or reversal behaviors.

Evidence SHA-256: `7fe904aa06351e7c590e9e3817e52879b045d0b900182feba1aea63cfb685d23`


Previous evidence digest `fd51ced6ab61898b01d3008131554a8017f03a4c68df1a94f37ca10ecc90d3d0`.

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5c2325d3ad23dd73f1052de45e594d54d79f4c525d0f5fa98a3b3e410c803dfd`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bd7a1d5e24d04b792b1b246cad8972e2fe6acf3e3768d57d6a4ff298fdaaf9f8`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2e4b67c60d3ac4147d99a36937add945958d567cfb3decaecc89c4816298296c`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `94291cc3de0ae9787689e65c449f17c60c752e8eae564eec14052ccae1d418c3`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `57f9945e00c64d42ae50e6f7bc1828dde3ee3fe3b225c626c85a50c7586e948b`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9967b0c98f7dbdddc7ae0c74d3b445247a25627dcfbc202a5839adb4995ed781`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `bc0ebaa0a0a5a97bd9836ef17d4f113a92348f8d2d38a6f6236f93807f5a2cc8`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d0301fd684f75145005052b8f5f4af691f766214cb31a9a9313ca12b93d981b9`.

I independently replayed 9,728 boundary rows and 60,000 sampled rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Sample seeds were 17, 2718 and 65537. The registered reviewer control passed its literal fixtures and mutation checks. The scoped model, differential and reviewer control match the integrated files. Previous digest `71c64f89db45468601d2f40bc222bf6a257ab8a24f1d225b4796edcadab06b83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2328524d723a177443e2298f898cd56bb5e8bfe800972c4287b807a1e8ebde2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b33c01d5af3214a12cea81509ecc43436a584b80933dab6736c0e5018937271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `653bde8f84ab1afd2cf10ec2c034f277a104e76a8fab7f9786527789abb948a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `322e1908643669f3481984305550b143dca8428cebf56b93721a9054319ee1ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afb42626f92a989f0496650b6cb90bc27665e8515a450a560623b33bca3eed74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07b8d0ee1a789d949fe49f535e79443f44ba9e43d3de3214569f6e7cc450ca2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bfee0a205244e1741198955ce35b66ed885f1c33588cbef1c869b97747864b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3108398132c899513c5b6ec36b4f978ccd77c6c901b1f1c10d5dc0f9758dbdea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e80afb128f0e89a1d4e58ff01941cd98c119f7ccde88d718bcc7ab964af86d11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6b4a36ffb8f10f59560935d594e134de513cdcec01a53e76a7db00bdd1457b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da906cd7aa56fa8fc7cbae84eaee08ed787c3bd9bfff7086890016fb7dad7dac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5f95bee297e2ae0ad540dae47d43d981f2d171da5e59eb26c107a3dd87ef17f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3bf7dfafb53c881265a15a23c7420201adcb4d10fe3950f5d18f46f5fb3a524`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5d13f8187ce47bfa3bdf9494a804a382101d818e653ea629e9af10de7598ed1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2bae180be2879877e88a3c9944d09d10f928a84a3e2b53afa7ae75c9c88e098`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7536f01b78332a31945f47b31dbee947e8477df6ee5ec25a672aacece6a21c03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b54f3d4275984420d3cac5cecce8d580ead44a170c5681b8c44d90b23d07cc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `896a6b965aba22da9055f6866a4e46ea4be860307b7872d1dcee8348fa0d343f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94c300a3997247fe3d527f32a5daec292ff2a8c62a00100e19f211e41d25deb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0858cde4ad90a5e3d7478f19c801752d715afe2c9edb66f5365733f4a50ccb8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b31e710b317eb0953e5b2a0beb2eb75462ce2d2a6228eaccbb505891d900447`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a45d209bc3c7873bd2e7698c0e78d16508a94aefb19abe2eb55b7add1ed4018`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d67c0db2b069eaeaf0c830b66ad33e880f780fb29552c25da3f00dd19dc036b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e60a14be707e0b3d3c5e53d9816bb22576e829339cf916b3e976962f53b2ea01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85a04dc863761c26494e3b3e16dbf081d960f1a12f074cf4675168e6c7dd2702`.

I checked evidence commit `9848145` against Go 1.27.0 `src/compress/flate/huffman_code.go` and the reused Lean word reversal. The byte subtraction wraps before masking the shift with 15. The word shifts in 16 bits and then reverses. The Lean theorem identifies the source bit or shifted-out zero for each output position. The pinned Go checks independently compare the full word against reversal of the selected low bits, with 16 bits selected when the count is a multiple of 16.

I ran `go run ./difftest/compress/flate/reverse-bits` on darwin/arm64. All 9,728 boundary cases covered the 256 count values, and 20,000 sampled cases each passed with seeds 17, 2718 and 65537. Six independent native and Lean fixtures passed with `go run ./difftest/compress/flate/reverse-bits/review`. Omitting the shift mask, ignoring the requested width and treating zero residue as a zero-bit selection failed four, four and two fixtures respectively. Scope covers every typed input to the helper. Huffman table construction is outside scope. [Independent control](../../../../difftest/compress/flate/reverse-bits/review/main.go)
