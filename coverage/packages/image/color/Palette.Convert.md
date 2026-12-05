# Independent review of `image/color.Palette.Convert`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The control confirms that an empty palette skips the query and that a nonempty call reads the selected slot after callbacks. Taking the slot snapshot early disagreed on three of eight fixtures.

Evidence SHA-256: `92b533e869444bac0c817a36d9d5d7e9dbf20bc53120d31eed36210c353d703e`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `59aebf9a30c09bd9fc0ed2e9bc79f57622699b8947f2438c711f597e0409dfe6`.


## Current independent review

The pinned empty-palette branch returns nil before accessing the query. The nonempty branch calls Index and reads the selected slot after callbacks. Theorems cover the nil result, delegated panic payload, and the final slot value under a valid selected index. Go and Lean agreed on 14 boundaries and 60,000 seeded cases. All eight native controls passed. Snapshotting the slots before selection failed three fixtures, including an entry replacing its own selected slot.

The comparison and control passed on Go 1.27.0 darwin/arm64. Sampled checks used seeds 17, 2718, and 65537. The replay ran `go run ./difftest/image/color/palette-convert/check.go` and `go run ./coverage/packages/image/color/controls/PaletteConvert/main.go`. [Model](../../../../lean/GoLean/Image/Color/PaletteConvert.lean) · [Comparison](../../../../difftest/image/color/palette-convert/check.go) · [Reviewer control](controls/PaletteConvert/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. Confirmed that selection reads the palette slot after callbacks and that an empty palette skips the query.

[Model](../../../../lean/GoLean/Image/Color/PaletteConvert.lean) · [Comparison](../../../../difftest/image/color/palette-convert/check.go)

Previous evidence digest `ffa542fd17fe40eab3237b96ca7ea1327ce09505094cbfec9ab119a2eafb18be`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `df50dc8865eb4e5596f6eb3f45551cdf5bdaf8b7674ac36b6b00979fe40b619d`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `82bfef1d219391a707bf909752eafee66870c781b8a2b55c75ab4f2f83f81e4b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `31ed20b09d206259813b27acd8660fa18da960ea7cb895d0b073cc57ac79e488`.

## Independent review, 2026-11-28

Go returns nil immediately on an empty palette and otherwise indexes the palette after Index completes. Lean separates the callback observed for selection from the slot value at return and proves the selected or panic outcome. The check uses 14 boundaries and 60,000 samples. Early slot reads fail three of eight controls, unconditional query visits fail seven, and swallowing panic fails two.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `b6de1ccebb32153f38c93e1a25f279243bcee982b0691a585a48fc7dfbebb0cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c811faead68ec86f559a4dffc639e2e029ff1e7bc42784919133d080848fed7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0edfcd999b1e22d4507ea25a2aadabba8302faa6d8bbfb55e7c343277280f675`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76d5599cb69748b5a9f23acd13d53ad00242a520482355a6be13a8a2ea80dd69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6582b4abe1c12adeee2516dc37e8b5e2b873c65b229eb2981e41b00a7b314ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4617f78f33a9aab9a4b9f23178cf9e1fb51b981a6081e26cd108573bfe4edada`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d02d5fc1209027d5462fc9059ad8a40ac378fe8c819f09f22f33298f833ac6e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92dd05b1b21b35541b964a3e1bdccbdd74cb5d62d62e724abc317afa6f7234cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66cff32e29e0ef2d2cbcede700bf9e2b69296ef168c03cc14a75ea294b10cde0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82c78a15dcfb5f0612aa860dfaa34722ccc313e7cac8bd0096cb028cf56a2e7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2a86d7bbdf0061ebe3098c238c7b8cee25f590fc90d8b9610319960fcd4177a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7deff42859635aa5d0572d825a617087c42a729d9f2ba909f65023dfac9387ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d760196a5f16bb7aa6b1a8c32d5c2bbb4cc259148c14aef77ed60c53445a661`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ac612a40133c7cd50170ed2be8b26b2f444e17b3c4f4c66bd31fa19f5fb9ac7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb2bf2a88ea2f75f4a8b8cfcbcc525d5a6633efe56f26c06f382ed8d829a4ccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f88a96f5ced258b7e75859235bc22b3610aeb34abf4675e43faec3cab8ef43eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e925161474d9720801d088cca05a8e53d5088f757be2d276e8e33914a39a2e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4599ffdbbbd3803269cf57f6ac973ecbc05004871faafa436982a04af8fa8227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce889219ec12be753506fd9194191009ad8030bc48452a39d28b9db6c7a1be7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54ed147d42ab373e0d2fc63a6720f70b05ef897a571e9f44ef4b03f37712eadf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d859a84fa1463210471a02de1cd5fe4953f3ca128b8a342a51204fabd4465937`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fde9f318b79397c81a56d34a5458c59ef805ade8aac342ebe54abaf41e6a982`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6465f307ba4f4fd7a7935539f1a553851f1dadd963169e6dbda30d389b313c23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `171e3ec85bf152cb5ee1128c26896edbb000a901ed42dbb2158bd74557090893`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbc018e27620057865ba35102ea052f6bad5a6a35aa14d124b0c5490361c29e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b690104b6429b5f0e0aeb537122388bbaa720475e05d2073ab0f66195e3abf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `865570061541255a0ce5b7a408d194bb14ec4062e9289dc2494b293dc437aadd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff0cfd7fe6080bf1c42718e98172ae609a9fa7ca9a87aa5426244df3bfffcaa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a46a9ff5b66f2315d40d43365a146efb641a57888b959d93b9e1edd5af8269eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bbdd51af9f8b55b05d2fc76fb091f339e1409559dfbf8a745a47973508881d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e4304a82717c1e234d124c0d5c13807d8d127b8b0aba109bd57cf531c3003ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34d0c4e6070d3ccd9ddeb4423d6c24defb15e35a31e513a159a1e1a3bc8bb84c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a1ef17366b2f09d4ef659a3c99e26d8a391a30b2d54ac7473e1a95722239532`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1062898bfaa00565795b6652c77f46f2008472821857df64ad5faeff0a68c57f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2780e19e8758711ef079cb13c8770ae53e06e10693081a47bb08d16a395407a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25aec2a4e98b280351ad80a53e5a6b8a92afcc833b0cd8ea088852163ee9447b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `808c5ec4fc3754b7a7d1e35a7a77d84b73af568b5da6d8b95b79893271e209ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30b5cdf5c9bc5fb8b8aa6823159be0b6c3399f2a4b90415e3935f205ca9afb0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ef0f8f5da9b39059b8518d2cf1c8889aac9e16f1ea85d229fbc9554bc489e14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d97eca0968a3ab4349ae1b1fca91ce500d74cb56408771b266e6d815942d093`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceb6e91606a580860b68af80e4ac82c59eef937d7282af3b72bf2b359513bccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da3ac23734c6e635ddcd565b4e4498da2446b47b52b1f6f3b4c68c5f9a5e6266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ecd92b26557612571759ba53b72d2135a7f3098e4b5cfa2c31fbad5ca764daa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e830628ddc153b03e3dd9979406144012f463b5a424b1f41c2ef02577942f138`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b727e9484d29134fa7a0bea1cf3c06a511ba684d1538a5c6410b27db98bed248`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c72ab6e7b6596c88685c45b270e4d20e0ff75c465264559b000487ee83151241`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ac7750fc494f50c2e1bbaed33a596665c7c9662ab6a9e4f87f88d89b73d828b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba352d8778a8a69c7aafa82e060d78ea4df481ddda144e6cfb0df81fa929ee26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `584530d9a2032df69ae53c0ea50ec4899f024d137c87a64dac7c4356d96c6a31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44876143a585e4b9e683cae3d9e924d185bf2197de33d6d44f4b4f5e6ec700ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea4817cf7b6535e801abb8d843b07db011bd874a9e0e1c18f8469af356780e1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e65dbae4d108fa6e68d2a3c9eca56eb4a38a1f672de34470f749d8d3934af7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7ef1b8441b60f5e72410ba01ba7c89303d37a8104d37b106b331c2ceba54b12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cac3977406b4970e1336d05094722e76af38c6d8927570224a5af74014c58e36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d1ef363b926d52c104a7117007cbc1269384059891e04a9828875008703f1f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81efe264e36cda5f5dcebe11b7b36cf269db30617df1cd99212aaeb8bf138032`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bce8f5eeaf9c59403431f18955fb347de8f0cad262c597cde65528b1547298b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8caad6a71394d2ed93e4209b3ba21335ea5d31625cd5f72077f4d65a51e5ce70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `069f4e96a5f40313cc8c2cb5b5af6319d4493ec651d594425bdf3bccdd9840bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `416dbcb8fff68e4178c688e7c32465de6d9372f92ce92f280a860bb191f39c43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6aa33c65471efa80c662197df9e49007b49cb2a3c7dfd82b1ce3af873abb18f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05334bd3c3d9362afa0165ca58e16a029de52a89cc8a94345f0e09211d3f277d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a92733f385d6bf4cef250eb397c3fffd6f3638764ccf0512799a30f80bc57e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1a8007048aad68336bd1785fdb3ea46e27741bc4368fc40ac57bc00b574bcaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f3f87a2ca542f8a43e0dabc854e1c1c442f5245d0861324bfe7bac510cc706b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39aa8a1c35b33017e9482c2461d723642cf7b30492c0dd7059a46b309e638996`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae9d133adc9affafe08fdcd454735b30db9191c45bd5aaf352b4ec95398c9eb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c41e74f73ff820e6a1c11b93349f87fe431dda4a0b28e4a75a645e87a055e33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3857f911f6c630feeb832dfae9dd6b576e9629febb6a268aa9d2d816ea21e83b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f54cdd792a9040131c3d169e5df701420b279d685e0df288038408a66d75b9b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af29b38ab0ab5b5bb5e32d28196f0d189c9677dc3ef5c344c9020c68b8e9d4aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7160e9c65891e0f4fd7cdfc9914b4cb7f718f12197d8b685a9e32dba6e3f33ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43f05b163c4236ba41ad691bb2d4197b5f4b57e909ab8176b51104385e8d4c37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c10c28aa9dc1d5801ab312dd5ab88578cdd6b80de0fd52ba176a72d52102ca8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f59dc35298c8354311ed2c7a0f3007487bc255f9cbc656f18d9a8a67b8dfa210`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e8ae38013ce9db90402c0ee5929cb45fb668dae3b96cc0cd6b9646049b74369`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7aa04f2cac7e442a5c50e2707883ebab682c7c8cbe98a1346350c37851f880e6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2392c8e47914777a9dcaf59db4b0ee210aa1b743e09575f822034e20e3d70ec`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6074310e5484df3cc4a8132ed9539da826681b34310eb2b36ea958e5c521fc92`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6329788cabe9e37a94f4c0b83a2302868f3069a521d72fe12069c47865acefc5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68e31b309290a395f2b4516c5dd155cf037dab643626d3585e3328cc9a448fc3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f8545945cda6eafae25cd7bd3229abf7bd973559bf3f0bc64c645e2b699f2e9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06e27909ed3de44c87284a368c8c0afa627a86f3467872af33e69164a412a721`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `971310a237236c08003b32076980b0f9001b8324772f96b75d5fd0b9fd18c326`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `245da9a90361ae31b9a15e520ff9e8b83c81be1cbd00298bae0764ae58b0c028`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2e8caaeffb438bfb341dfb91127b6a25191fe6edeab42ac7b7d44e9a183273e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e2d883f3d4cbbdeaa296012c82da0d5db8491c486f51583e67362acabac50d2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `82ab3c8be1f4c9bf41110fd598c6fc5b0e0ac9d2b003010250bc6ee56d379f25`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `884123c8b8f9122a272782c834bfe3b876a5c5e03dead5350a27325edd92b255`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `657f142f709c0593226ea9459a93ca1b2e9da5f7e23e7f61ba24f06fcbd64012`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c46a47552947d200a5b1a30074e0f457c9312503b24ab39fdaa99f8c55669ea`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad2f6f38f8a648c0176b88bfe17d0d2ea12c88b3f8bdbec9ee0ade882196be62`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b76d2cad9fdccc592fd32c82a2e168d8b984094023bdd44e97d8aacc14b05243`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0cd4a3e7665d69dbb1f03312a07de4133740d4aadea3ff9d04ebd652a9ef76cb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4dcade9e4d202ce62d0fed6af76f419857f31c0b8cf98ad190865564740a170e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `943deeb2132fe76da0203f5f146a745f4e16756717903da6199770c94b7ab501`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c14d745b7d82a11738e0fb0775c58b84688b8f25bfdb6d75817746295c8c8a4a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d82e9d1b9bf04be6f732f104b1217203a54b64b8fdf7a464375dd7805d4dda08`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70e5d213938da49236a4d6046c73e085fa3484ac007a75a3ee5c8d9edb5f388b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ebcde57b7d7197dfd7923bb23bfe6363c795a30dda677823651592ff8e90a8aa`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e7b8926a1654ef8fbd33b964da9ea7cbe6ff6cd7768ad99a2fed8277ff7e9e8f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf765a58aeae2835d4c664342cba5381c25a4be99bf1a28f03967b164f76ae6c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b90aa92deb2b0ee50bacc4ccc1194ed517ebec3e6d81e8ed26459167a7f328d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `826c8be40c4a8da4bca821b7d37c213571d86508cae9500123645fb51d532c3f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd477f908af8a3b759ba4c2120cfbf062b968e58328cc94b456390cb930d0a72`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50dd93868f3322c5225678ef70784494f2c49fbc5fc679764b3462536991ad56`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba04ae4f067ed8aeba945eb52d6f5a897839bdabc7180338e6e75affac414edd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9967435e259fe0f41b01a43f55d658c0ddbc943406a0c0d896b5286837793a27`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98ead5eb0bb36e98047a5859f1cfc8ca18b319d2f860441ba52336e3f56a9636`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd73f3730cc4ca6e4a5ac22a259934424ae4f94a8f1065933e15fdd1b64d295d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `399bd807d36d9e881dbdfa1ab152bbfc5d8f70810f429cf79daaa3b08f8fc07a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b12e83be5cd3dfc762dcdc9c771a46d2e2f624968eaddbf86fc7d75c022777e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0741e8ac07a7473b4c0cb8ba1d4cf69e2b694d47ebbfb76dfc06c936941c607e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d0ee4df87f8145bc984871712dc960254b465a33bc7d802bd3b06bbdb7ecad4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b73fa691679083d2bcd6ff82f6b14132d86d4da412e67b00e6ec05f5584c0f9c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff7b8b3cb92162d7c0d64d4348b52fdfb45a1494c62f9663b70f7da0fce0199b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07aed2540220ea55dd25b719a1a88c400efd888d2b2c462a699130bd7a7ad392`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae4818bb2f42ca90c87057fd8aa63121c2983e6f5c95fbacb00678e3ac908855`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06da2714610ec299717d90468836cb3e5f5d0de67c4b4615129c1cd28467c86a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf87291cd290ab845b8f9b0a02c98217116ee658eec0afec094595faf23b7114`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87e34ead123626fdef71c9bdfe29715aeea8240e35938a8be8832fbd4b1359f3`.

The empty branch returns a nil Color without calling the query. The nonempty branch calls `Index` and then reads the selected interface from the palette. Go can observe a different slot value from the callback that supplied its score. The Lean model represents each callback outcome and the post-selection value separately. Its theorems establish the empty result, selected value at a valid slot, and propagation of the callback trace and panic. The selected-slot theorem assumes the returned index is in range. For a nonempty palette, Go initializes the index to zero and can replace it only with a range-loop index. The proof abstracts callback effects outside the recorded trace, outcomes and post-selection slot value. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L279-L308) · [Lean model](../../../../lean/GoLean/Image/Color/PaletteConvert.lean)

The Go comparison checks nil and nonnil empty palettes, returned interface identities, ordered callback traces, replacement of a visited slot, and outcomes for panic and nil interfaces. Its oracle selects a slot by an independent per-channel distance calculation for premultiplied colors. Go 1.27.0 and Lean agreed on 14 boundaries and 60,000 samples on darwin/arm64. Each of seeds 17, 2718 and 65537 supplied 20,000 cases. [Differential comparison](../../../../difftest/image/color/palette-convert/check.go)

Go passed all eight independent fixtures. Caching the original slot value failed three fixtures, including a later callback replacing a previously selected slot before the search finishes. Eagerly calling the query failed seven cases by violating the empty fast path or repeating a query callback. Swallowing panics failed two cases. The control compares exact pointer identity of returned objects and callback panic payloads. [Reviewer control](controls/PaletteConvert/main.go)

```sh
make verify TARGET=image/color
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/image/color/controls/PaletteConvert/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `d43a2a5480d0d59e2f20a5138d20f1bbb4923002308ec7c73eca2b3e6df86d29`.
