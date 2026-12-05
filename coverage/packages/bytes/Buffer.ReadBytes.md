# Independent review of `bytes.Buffer.ReadBytes`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferReadBytes.lean) · [Comparison](../../../difftest/bytes/buffer-read-bytes/check.go)

Evidence SHA-256: `9574aeabaa0fa919211d708febc3600ef81b0ff1cedeba1d6633e78d77c34c2f`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6ac81f27f38c34d030e1b44a54a4a94a920e3025cbd1fd2f4085cad406f7c816`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0cb70f3e5533471161ac8dc8546f6889ecebee43ecd23a8d4e08828448f129bd`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2b0ff01527e1dfa64391546dd5c5fabe919f89baa4a9dd82d421defefa3aea62`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `32ce72f329d3624f99bf3302ba2b8cd13cb1d7dc7f4c52ed312f98c14e5963af`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `16bbf7417028799e5fb8ba56f55fceb0cfcea5511ba961b30fb03089c1bade09`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `528892b3c914173e73b33123d3a675d976547262fa02b90eae6a1bd9f04ef87e`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8f5660af362f54002ddcdf06ab4471a6eeee83aa28cafba6db730e493b7695c2`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ea1c24defeebc713a6dcb74897ba4df8ba8fd37273c5359e099fa6ce9ca6647b`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `70ca93a9710a98823287c087eb7a6b6899dbf9c418e3ec7212b78da42c0ea906`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `d4c107d968c20f4c1a25cad32ba0addd40a0ccf4806738907b98b53f678916a6`.

I independently replayed 12,034 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64. The registered control passed. The reviewed model, driver and control match the integrated scoped files. The fixture observations and mutation results below still apply. Previous digest `eaf4b766a582344c2fe4796e636c2ea9e36a5fd3a3edfacefc1931724849f504`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8080e5ca472b5744ffc2d13323dc157bff41eda630325a291127f714395bcf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8620f406fea27904f7dd8c1ecf038fcb75cf68c6ac0619edba5938bf9f04a007`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e8a74f2764f888afbf1436a74d676d6634ed34a98606823a0114a6e1ddef8d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15bdd9c30d212f7151b278acb4ff2b5f8ca9a6ba8477d935836ab47d19d1dfc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c41a7dff28e73c91f1a4b0060af29e23d5c27b2727a62c991955883e11fb1b43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84fb50e16467668823f300612d6d1c3258e1c30d9f812740085aca4c92dd98c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1a1fc9aa8bfd22eea395459335f806915eec6512d2825c3f00e3649f9c48fce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70ba87a0db8e331d936282dd2966868677b2da109f15bfe5bd824aace233deec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b17ff721cc8ba9388f852d87664c7210770b158a33d68eec5c44feb6cc84341c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c268e12cc61d704185e20b1d76ddfea6c53579539c2b3efed031c782a85fe21d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27f7481e3eefd0a6eb425a3e04900c5fb20eb7ca3a5b50c51b3601d4abf20ef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00aeba09930cfc5949684456592a9c323c939504ed56772b6a85f127e1ee36d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f4901add3bcefa34cfe527ccff98da0b1c69cfe0bfb02855c5e8ebd4221bf5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76ebc94ddb7038423e0bbd281f00f626bf0d99cb363d8796171f8470dbc264cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6d8b19dda737c98fa45047adee3c587acc7d3ccd536df1ad9ebc617b13ff257`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9127d4b7c891cecd54ec2f4b66ecf2a8e279602ae234d80a58fffef3897f908`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcce321e328e732040b866c874f837f82e31125f5ae199b80f18c6e1ac1d1ce6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4997b9abfdce117d023d44ccdf324ceec50e2e34a8d6916639abaf1cd50f61c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37b5d98953325b74213324afa08b625a8b946eaf7d007e8193442d793e97a57a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42064c0beb8a46554d90c5aaf0d30185b40c2546e34ba575590227ee4f2dd346`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f6689e19d0c39af166588ef28ff2a354b04d48932949482e4e3c6a50ed37ecc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `344a2d7ca8851c4c7becbe64a3117bff40ebf885048346cf97e70b22175a8814`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85d04b084bd8d3204096094ef72a218f7322eda418b68a71dd2887d01ce39bb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dadc2011baed97b4f1ce283c46e62d011d0dda3c287b8f609be55555a0e6e61e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29190063740d6b2c019932d76a585fd4ce79795d605f653dcc30f1c03b3dac90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69db2b2202870765e9e097f611cc632b69f9e8b697a3dcdeb0ccd569bd0e8aba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `756a300dcd9c2db9153ef32d86315e569d567c6fd19e7c37941747aedb86ea50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4657ea042546ac8365ee9b6bbf779b836a68f76c7a90a212f2ac5fc04c2d402c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d10f8049daa3748a67bfb9395e202491897abc15e2ee779f198d442eeeb0c049`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab026b3ca95cbc2599a2343c2e7b7eb68602a94943e5a97e151f8f194aae0e34`.

Go 1.27.0 reads through the first delimiter of the unread suffix, or returns that entire suffix with io.EOF. Both paths move the cursor and set the ordinary read flag, including an empty EOF result. The outer append copies nonempty bytes into new storage and returns nil for an empty result. The model reproduces the copied bytes, rounded capacity and zero spare bytes through the stated successful 512-byte allocation bound. [Model](../../../lean/GoLean/Bytes/BufferReadBytes.lean)

Pinned Go and Lean matched all 12,034 boundaries and 60,000 samples using seeds 17, 2718 and 65537. Seven independent Go and Lean fixtures matched, including a delimiter before the cursor, one only in spare storage, an exact last-byte hit, and a nine-byte result rounded to capacity 16. The public control mutated the result without affecting its source, reused the buffer without affecting the result, and confirmed that an empty EOF reinstalls the ordinary read flag. Larger allocations and allocation failure remain outside scope. [Comparison](../../../difftest/bytes/buffer-read-bytes/check.go) · [Reviewer control](../../../difftest/bytes/buffer-read-bytes/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
