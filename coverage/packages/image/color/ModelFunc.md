# Independent review of `image/color.ModelFunc`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The control detects reuse of a wrapper, eager invocation, and replacing the stored callback. The proof expresses distinct identity through the allocation supply.

Evidence SHA-256: `1e0a54c59f78edb3330d8c4627f3c4100f1ea8749badf3f827d19f3863262a19`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `7849cce4b03c211f3eeb40e00e7d3121da81f80305ad0b52927396af27a35266`.


## Current independent review

The pinned implementation allocates a pointer wrapper containing the original opaque callback and makes no callback during construction. The equations retain the stored callback and advance the abstract identity supply. Go and Lean agreed on 75 boundaries and 60,000 samples observing comparable distinct pointer wrappers and callback behavior, including nil and panicking callbacks. All three native controls passed. Reusing the wrapper failed all three, and eagerly invoking a supplied callback failed two.

The comparison and control passed on Go 1.27.0 darwin/arm64. Sampled checks used seeds 17, 2718, and 65537. The replay ran `go run ./difftest/image/color/model-func/check.go` and `go run ./coverage/packages/image/color/controls/ModelFunc/main.go`. [Model](../../../../lean/GoLean/Image/Color/ModelFunc.lean) · [Comparison](../../../../difftest/image/color/model-func/check.go) · [Reviewer control](controls/ModelFunc/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. Checked distinct wrapper identity and no callback invocation, including a nil callback.

[Model](../../../../lean/GoLean/Image/Color/ModelFunc.lean) · [Comparison](../../../../difftest/image/color/model-func/check.go)

Previous evidence digest `a9ae80011dc645dfa1410aded5c05eb638af078d6bc5b2bf1141a7d7ab6f7d0d`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a4737f6558b98df1a1b9e8de6314064f2e2bf99e6ae99d87aebf398729b22e99`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1d1a17c886eab6f675f53e686e510ae5fc22df89601549d7bd5165d97f929cca`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `412792df0036f303400e21a9d74730ff8c24ce3728142dfd14aea3eb970cc830`.

## Independent review, 2026-11-28

Go stores the supplied function in a newly allocated pointer wrapper, including nil. Lean represents freshness by advancing the identity supply and proves callback preservation and successive identity inequality. The comparison uses 75 boundaries and 60,000 samples. Reusing wrappers fails all three controls, calling immediately fails two, omitting nil wrappers fails one, and replacing the callback fails two.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `c7ac0236f5590c62cfbe719be78db596834860e9c88f03a1958587c0adefa6e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d4c5cae922d8be9e9dd0f262fedd9a74254578ffb758e6240e83356a9b39850`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f59ec8277ef125e9cf83ad375a86dffdcc69d90a2595535c3850e6cd609f7e46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce3d2762d5260b8e818452f98b3485f913d41fd12dac403c15509a74361811c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47af5d19a30d0299b99f8689b7730913de3b0295c42f8850d75f72e8ad374329`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `720173ba4defca4db282cfa3cf6dac822da55cce2c7e091c30c4b8a14d4852f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e0db73bf7ede30a2ba644c6cfa25de24d2fb5dd1747e06526273b73868afa69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec168a9a11545e9846239e1fe888f8f451ae87fd76de405f38c97b5b8b843dca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f86d80c44f6f9775f7f8c92180b21209ab390fc2cac853f9eed457e65ac51d32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6d2b8fe822219e40bbb0d4aa56e2af3df1a60bb413c14794a40f78cc620e221`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6f6740792e69910a1ddfc288681f4c1218537b080b5c268ea2ea67ceca78625`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2ab52ab8e2059747ec79f3e63f9bf43e437b4e2656c6fec0ecd00c7c703c102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f2a85eb54aa70cc6ed4f04a3118fdb97ff33a99d94d5ce921e415ba9387bcfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6937158ff7aff7de747c171d9b1cdb460ba426c4ce0fd8fddeb623562330f612`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b43fee7929be43d18a1c8a9ac78ea686c4a2d4df7096210cf54cd31d82245540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ccc523742de69e79f8a6906f9a08e38692d91135ad9a225f784acbd73dea387`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98d39a26c2ab5f698c803f6f965526fb14ad8dd0d5343735cf0d3fb4e3d8bed5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a5b31454eac880ba2daca68cd2d893cd6b8d6533e0ed588752a3ec080eab99d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9c678e47751d27eeb7aae3ed0339e57d39c79d09fafc22654bb13a4f0d715dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1805b6a724e8c292989c431992136e4b5985664e552b3089b2ffd4ffbef57c1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56a763d0a0b0dd4418ac48b37daf8f1adf83d276fdceff1a743cb73bd9fa7ae2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dd58a5de288c5239341e8f6b364f9dac73dc648d777558d9c871d41b01ab2be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51870ae3131a2890b60c3be569c7c3d805513fa665c058214fdbea1857217fa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8528fccb1751dddd2777636dea6c4c11afc2ebfde631451f3ab46cf25e239da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `000312dae3f7dfd06adadddfc2f4de18a7375d84bbed76565772bbdf0262ebf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3893b5fbc0a908458d73075ed20c0cfd396a9f084fa3252cc9ec4c1da454e823`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8a4935e9b702235443d53bae099ad2d5b746319dd9d245995b1902bc17fb03a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06e57f36a2347e84906e380087448e8f1672aeef55694bb8a65e18cbc1ce7d63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6ae38d8d79697b06227af640095094b5a5b66c5d5ce36f9bd0a9f260cad1673`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f9553c7d38f7d0ca90294d9d578fe98ebc934753b52d2645cd3673a867b1739`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b285583c6dd7f5970aa1f8400b696bcc0248dc78897a33b35f594885ec85940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `837c57bc1c38613d4630b34537c8b1e10923788218b712d8f8ec75e2fcdd85c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be7b99fece6330a63d2d226c2a4d1c32ee4e784ad081580178497b071a994365`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c73f83bb6edc14a0f0fb981dba627a9418e6ffe09b2dc508c616e7764df37c74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61b399b54a150434075f17986a1828020f41d60792e90cdd56609743f2fb705e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d93c9275d281627716bfc3b00537bce24c2a939e7be181455c866e92ce09713`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da15de13ee8c951db68c81f7a392076a305e5ff61ae350257997202cbcf02816`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `340ca80b0849165771dfd2e794b6a4afafb0cc2d866e5ff5f8b497e71900a9f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c145e61fab6093669233e691953bb519f34fb55d37be1e0d1e7eae2d3338f041`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `befc6997caca2b898947aa4fa469f2c6d4707b9024bfc70389a0e38e655efa62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `806fb51e5e15fb34a6c18e58fb5bf8f3f1e5808859c917561e947fb439736966`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51532e1d0ab722fbd71985b7c50a68487d032230cc00326cd8d532f07ad7629e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7387af8762c502b296a609f531becc1175865b82b257bed5bb4dbb2b30ac58fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d11cf4a09769ee4c757232c77a17aa5f9373bdcca24589ee8a9a079c6916dcc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6513a599a2ed6b6f4607c1f94a053420017a142435fb0536c3faec180f0b124`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5066d050172b3c3617a77b6af3124c0843053906f392661e506d1d9c74ab5cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01f9c7fd223fbd33dd708481f944bb14dc82b23d9aa87738f6532118771b11e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdcd169ce85616304bc106a54fa3a7b53caa41e1f2c8eb7ebcf9669b07f6f732`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a993e0d7fd43cd7d8b04d03a357e00804e753bd2423b7b6bb84e9db5a302363c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `699a501887a66b8fc475d369d7dd92e763be88466bbbb0722f629d365f4fc0ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc48749e8432a16eafc01363e3bc8d8668cc6ff5ec161294420ba5bbbcc4a7b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d971657b9a889d429838b815107a55eae3be20e8566e5842967821a51bbfea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5e5ed4fe3bc752c7f64fbc25ba5078007efb0809f4fa0b72d64421ff4234a52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `142c6472e729149b47f2438a8bebf8d9db81a263b1de9b282c6a47f252b5d4b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d63ae86d7e846958fc8021a42a447c312f23f24b28c447b7638a5c82cef05db5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8905e37aba52ed86d40ed44652acbb1c23e92b02639e27f906a784df55c9bb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28d7026b1515b1e9cd0a9ee82be92a7a82e150322d5655acbde45b2395dfdcea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89a1942a9d59ecdffa1cac3c8788dffad2e00fc7358e6b73256b314b9c492352`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7af911f3dbaad2dc5c8514ad2395d0cfb07cebee2ac6676f5381a6f5f8015241`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bb009b9176776a42943d530c07aca7013c5cebdd696c88c5dc4427edd3b5cd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b3ce136d2c50a8dd5eeceb650678357ba1fcd4458b4d292b346183f72240a25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d020e97b5ad22a90de799b14a2f3b2233d0ab2bd88c048433c380a76ea0806e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e3958a869e3cd5541c5acf56fa20d8b00cd276d224f9ef65ce808ce91e71185`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7e5840a8c8d27b56537c069d534e4f2c3180e9625bc477a6e1276a5ea581741`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c619d4b2d9fcbb45d4e3b8eb346bd0f2474e4a178aadbd09aa7c1fabc08707d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1386463ac735b2f39f8c1a20959115957e74c0510d1bf31ed625135adeab84bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `324d4ef7c07114100f9328ddea12366ed8fb5e687673978bddfee0a573761f22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f99a7416086e8fa4378ede22b7acc8888c48ba7391e2a48edd844895609c2c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d11be86deeab68eb6464da3f32e46017ce6c8e135bb1d1f0a297881c5a906e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f21017ba5bb53f8fc40dcea0d568774ea794e8fa706a93855ee98709f9d448b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `892fee48155abb3f7c33b53c7ddfba3a82d63607c7dbfa1abba3ea1768727574`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dfa263e92c04138d464862b9028bd55505fdd9dec82beb8f78ec8a3f02ff466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b3389f37bcb0bbeb4addfe89633a45bf8d595f61cbf4f5d1e829677298ad7a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `345d6e926e30fea2cd3504122b6ec759ff8f3c4adb8bd5521ebca3d327d483dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `329929af5339db0bc97835e5d8d758efcf4b53f2c9dec7c4bac66cd2111f4179`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `928748e9a15db1ec778e3d0807536e45ad2375d0da2a672c934000c3e9ffe87e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8250f9a174bd12a2972bfaa7fe801ca413587c94dd7c0fd7810d2d24f72c7fa`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2984c6d155ace54e5884a768285585787ec58c75e8748ae2f0f97e039993393`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `726160d1401fce23466d92e89a72c009afc734b9ac74f73672f87a2470ad51e0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9d2e02192a517be4a2062c68c8b6dc1acfca6baddd8a10f044aae7186c87977`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c72c1a8ba78b309af30a466bc8c3d3ae0b800a8ceff2a27e4462338f5b6cf36a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d3b53e7ad82d676c031c97dd1e7fa15d43ce77fa2c5b5d96eff17795d248a758`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec27333d788ce00ad52b5d54acadf16c61b25e7c1a84b7b537e0688842b8ab83`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36039510cf35f8e709e969237a990c7a02256bc0bc07aef6c78c810a36e532f8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f357e5449871491e1918abfadf963b443f26d1e63ffce1f9a108ac4ad45f8d09`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5ce90f6cd2e9dcd9df6e32c658d76f38158e40d04c85303524be660788a22ba`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0672c0a9bc14522fa984a24488e7d9afc032a0cd6671f27563730e600dae06ce`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9037ad4e1a01b146b8ca0fe49c090da846cd4497bf275efc54a62ab8c8e002ae`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7bdb90c17214e9c603fe382aa7ab9d06ccfd15276aa59ba682c6fb1c0ae079e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83802d4f70d811ee3de55be4c118765a4e311f93f2c47d86df1ad713382cad9b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `591aeba2feb53607af51f93043cb1d31d9d671c99c70989ff6013e8ee1152220`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e00c984708f3ce0db9c6d862d47f51b5aa197af6d806b0819ac2e06b7c93a1b4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a9936f0657da85d1ff2148633df0ca04b8a023d310821c9a3f068bb9c04d5f4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `003f677ac479c45eba96fbfd6e99977ae7018a12469d15cfd2bf0c4d819e695b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f12de3cd673ba369b1d806b11418fa11f2c971da5ec8723da2ed5b9ea72c1055`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e93b9cf995879b6a065995a12d2bb5a1c7fb8a3017cd3ba413703e27cfe6f7ab`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0016c69a0492b0fa95ed9e525fe4774e3bfa85da1b9611c9ed9c034a5df7302a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e04fe58a98316a0223643b38b5c444273e045f63449c9c27f769a6ab0a74e72b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f4ec1697fbbc8d01323891b8ff2ce11da094cb574cb044e139131dcba9d9fba5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `86b2c88b3dfaec34454b282b97251554fcdc65b93d86c6c9d840b72be1a9c6ca`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48b5286f162d3816c150e1ac40f0c4632636ddecda58e47eb579fab6d6f8ec2e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89385ef67f7f6a470e9e1e7a9c67bd66de4cf28acf5e02670dde91a80f0c622e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `662bf827788b768aa48b178bb1edd5c4b1ce8ad28f914cbb4cae192c74593450`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b55b8055f6a0c9dadda0a5fa72974d0c3aa4f0b2712c435cc028342cf18c99e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb053a78cf7c867516058cf33228a48599eec4d777a564f984721aea7b3ad721`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2932049a446a4d6c08a32660dae75874df2b54eff1a46a796b698f9f70106396`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c613474b07ba5ea7968e0e1e3b1116abe822b1fe4396667a8ce63ddf4018c7c3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e12904413bc48ebacc860f6b1aa1729873e8c8f4ac3bca72de4600b8be244f96`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dfefe373e9fca3a12973cf5fdb170e1537ed1549bea5443514f52f42dda36893`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b071c6c6b6d79e17497d25029427bd1435f0d46a2b413a343d1d8732ca5c59be`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4066e58aaa293bf322617e4ff5e7659e8b69d80503c454b4290d51810e01cd29`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d8ba858f7292ad7aaf7eb9dbae57f6b9fe224fe4d1b767dba915c05990dfe69`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87265aa7aacfedaaaf653200b55bd527aa45f029aadeee98ae9dfd890a1ed114`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3481cdba4cb823431335c7151944db6f62bfc22a1489a1da86d75e61c184be7c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84b48efb8fe2b18189d2e3fa0245285da3d6c8b0d83254c92bb8d566386c6f86`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81a198cfede8dba6576e1135acaf265410cde21ce487d5963f8454eb1ba52193`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8b0d82b90eb8cbe0479644eb6994576bcd9643825b7187f1a2c6bee2b657c78`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b3710f30c4a15f82e163eaf7fa261c48e48e0e195c0b5d935dbb34fe1987cf8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `528d509678719b580f5daa21958b212ee10cd4312bcb346c0fff12201aa28a1c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `34380ab8023b9aa37a987510a03c93f5007f4742ec643cdf3f52eacbdfc37a7b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `612cab1f9d33271084e455dddd07a52386990abb00f634e3b8dd025fc3bf8f00`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `984e22a8db74a7210f6abd8e974fb723d60e14bc77353f670dd38b1ec36b4a0f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `10b0ece3773d18d1433ef4ab5ba0bf1bb4189f0d7f4a40750631c43cc6fbf8a7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `639fc77c1b90cfeed7e48ca02b9299ef947bb4c718f10a53f8fc7f8554edb572`.

The pinned constructor returns the address of a new wrapper containing the supplied callback. The pointer type makes the resulting interface comparable. The wrapper is nonnil even when the stored function is nil. No call occurs during construction. Lean stores the opaque callback and takes the next identity from an abstract allocation supply. Its theorems prove callback preservation and unequal identities for successive allocations. Concrete addresses and allocator behavior are outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L146-L162) · [Lean model](../../../../lean/GoLean/Image/Color/ModelFunc.lean)

The differential comparison checks the concrete pointer type and nilness, interface equality, and the absence of construction-time calls. It then exercises both wrappers with the same input and checks arguments, call counts, return values, and the panic category or typed payload. Go 1.27.0 and Lean agreed on 75 boundary cases and 60,000 samples on darwin/arm64, with 20,000 samples each from seeds 17, 2718 and 65537. [Differential comparison](../../../../difftest/image/color/model-func/check.go)

Independent fixtures for nil, returning and panicking callbacks all passed. Reusing one wrapper failed all three. Eager callback invocation failed two. Returning a nil interface for a nil callback failed one. Replacing the stored callback failed two, including a fixture where the supplied callback returns a distinct pointer with the same contents as the argument. [Reviewer control](controls/ModelFunc/main.go)

```sh
make verify TARGET=image/color
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/image/color/controls/ModelFunc/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `fd3c2e7b3a22836cf41eaa1fd3794905bd49b932710b8bfb5c9532bceae5b84b`.
