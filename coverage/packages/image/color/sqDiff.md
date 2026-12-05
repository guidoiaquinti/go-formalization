# Independent review of `image/color.sqDiff`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The bounded theorem assumes valid 16-bit channel values and preserves truncation after the squared difference. The differential swept both subtraction orders across every channel difference.

Evidence SHA-256: `2fcbba05f95292873e3d4b99f4875a5220e10503e8f10adf085934997f5724d5`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `e63f6d62ef8dc997f4ffbe732f6b1cd30b860c308aa73c018c429bcbb09f6322`.


## Current independent review

The model uses modular subtraction and multiplication followed by the two-bit shift, as the pinned source does. The theorem normalizes either subtraction order to integer division of the squared absolute difference throughout the 16-bit channel range. Go and Lean agreed on 100 boundary pairs, 131,072 ordered difference profiles, and 60,000 sampled pairs. The native control passed all 11 fixtures. Dividing the difference early failed six, and rounding the final result up failed eight.

The comparison and control passed on Go 1.27.0 darwin/arm64. Sampled checks used seeds 17, 2718, and 65537. The replay ran `go run ./difftest/image/color/sq-diff/check.go` and `go run ./difftest/image/color/sq-diff/control/main.go`. [Model](../../../../lean/GoLean/Image/Color/SqDiff.lean) · [Comparison](../../../../difftest/image/color/sq-diff/check.go) · [Reviewer control](../../../../difftest/image/color/sq-diff/control/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected dividing the squared difference by two.

[Model](../../../../lean/GoLean/Image/Color/SqDiff.lean) · [Comparison](../../../../difftest/image/color/sq-diff/check.go)

Previous evidence digest `7bd812ab3e3093b41db7ce13ddc7379190f8167771856d8d46521e721f58e145`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `2744d2de26099358166d507af7f569a0e2517c00571fffa98d2f294bac408d0b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a49daeabc79f73de3e6ee4e85594a580c39a9888917e70a784ef868222c392e1`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `5f72a1f8757f617f6e3c7eec410748fcd20ef36f510d7e78683f0af0137e5a4c`.

## Independent review, 2026-11-28

Go intentionally wraps subtraction and squaring before shifting by two. With both inputs at most 65535, Lean proves either subtraction order reduces to the same representable absolute-difference square. The check covers 100 boundary pairs, 131,072 directional difference sweeps and 60,000 samples. Early division and rounding up failed six and eight of eleven controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `f2ab315d2309f0d6310c8d95c2e438b26c94b10e2d71c60b15fe17dbdb1ac581`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56c8276f4b56e857e989b419b882f0ebf9bbfc4156c7fff90a2733ab594db75a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f1fc099f9dc0173e948577db5c7244461bf596bac91192bd914ef9f521c8719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d0e05072f8357ae2a26efdb9f8e9ea3e824cf55b3105396d4acfa34962a1d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02117a9ca688f9c91dd5e4fd430511bded8d057d7a72797bb0e78e874d686e9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b914ca892f4741dce1a1d9ec5ae953007fc843634db3a0bf70059843373766d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d91dec0132946e5921e4472554087a6ea787c3ba961b48bf1063a9fd649802c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ab7442accbdac91ccf4846f66b246a1907ec6b0148875fbb303e000f1007044`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5ee4b39faf2fbdf0e1adf7d3c91ce1eedf717b90c7db1e1288f73bb62cff5e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd5334a5f6273e9ea9fa70632fed473a64d29341c8ed998c6fccde0256d9f170`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6203a267b83554d1779c704affebe6ee7d1b474a0040891dc57fc45f642157f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcd25e6e0a9cff656d0c6b844f88047bf09571e3976cabb24aa715273eec9d1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a9058ef7968eee09f7a063b74225c0ead26bba248b4be7c433e15d3e5ed9cd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41d12a13002ad4da89b2331e18d122051a1cb24f450cf6367564cba11017568d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46a8059dd74f328ac856eb6dcb01c5bad0745fa688344744d7ff02fdf09a7860`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f4b69c6840abd975f3b4e972d449b18b706c2c72ee63deb7ddcbd4d1a841a85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cab0d85c46b4e2e931bf7210edcd879f6998acbdfc9dbc51400ba8b455a4ec9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0175708d6928695a8af07131b0b99e819a54b8f6f1b22f4f24532ff414c2dbfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d387b6bea3b1f3e74062b131fe2f2906ec1e7c4239077df793139452243d0ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21bb937fbbcdc0a50c8448bd6a22c3d6eed6cd4a463cfe51dbe8903119a130c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d49b784a82e1f70d57583cc40325757c58414499b1d695324b94637b4093f113`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50fb7a5bdd650bfb67946425b9ee27254dafa0f53df35e814c9b609ad5c6ab7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f56bc21c7c1ed6eae270bccc4939acab22a33017bd65ffebcc65543f89eee5b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `461e6cb1f671912f1a302bfe6226f407f1a4a5c1cecdf382312a5bec446afb6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fd0900f29109f65b0a845fded1c5e1c87ef69a9943cc2b93abbd4e727b3dea1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c2a4b6a28241c9702b7044e5215e687a1745846258c93803cf5e3d5675bfbcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e91141491a0d7eda6bb4965f17069afb58229577311d296742237abfb78d652`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcda007c7cef126debc31f8810992f6c713ed237638a971e2410a1064d0d2cde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cdd73b66c5b913fd565b10af32805465d6f0e64be18d5224b17a00fea5be9ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b634a6baf721d915d13685c7d22379f403ecce9c36d3b9cacb9b6d1a781eac6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63fc4d312a2eb397326bdd7818b06c955e86af25a9a31a3a7fe471cb4793a02e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab7caaa96ecc6974983901d115e92a05338941beb013b513042659776280378c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c8397b6f833f729788857ba6397fd1d9783207eb026b443c86093c1222f6f74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eb022bc673172e3baefe132aa1a3f89a855c9fd1e3abba8604d09fdadaac4ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40fa7c5d30088cc84a65ac170b5c817bb91c4e512ec7708e34f9f05f07e3486a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e39daf71ebadbb7a700df8d3dd779c0178e86d07889936123b064e184b1598d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8ca8a9248a2a4024ad9536319723747c7074e9891150380f2ae835803af7e39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d21e9572be55917d4e9fe63f00572068eea5202db6426082f90ea596dc81b01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e625000ef3ba0f74d1f0bcf52d207a7dae7c17c77f40004bbcef0632a1e5629c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ca8d428c86475496d3468b0ce9c5f5d150e18e88fd870381ca13420cc31c7b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8dacdb48e800f2ce10fe874f9b9a10df1fde5d03f5862eec4b67e5aae774e9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a799fc9a052835f024659f27925f66d8e6f043b1b4979254ec4c9b5569a11b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4cbd5a09c09bb8cf71428aae310dc4e40d33b34418d6a19c160c309bd6c35a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64311d785f72239b1818033d3a80d045866de579889093eee6da84c99c480d27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `152124a60215303d6980347fa1358ead1a5f30ee758fce840b509d56e2f9c411`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9539c8aad8d8fe951f4191596a55344842ae15c6308fa34621bd0bc817407c99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75312b4d2588ab5204c9be81369903caa9fd2b3e276b54e626edf8918787b446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f16fdd57ed72dd6f0c78ab7f0800a0fa79fa05034ddab1d7c7911c9cf96d8adc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `439b1e4fe4cc3fe730faadb76cd9c66b3f399d8c4d3dc1acdfdde668332bf05d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `758a6a81f8df098aa2a0f19b37f3d473f66bca2bf61785c7d43f41c18cc23584`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `515acf07f9813cf142dedf7bf9233e9d5972eb56e65840d518a219a29a77de8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2146938d315d3b1b922fa567c314da3b8ac4d055dc7d8e5f2e7869b57929b52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d386f2e017022a13ad630613bcad12447297f63006959de4f0bd3dbccaf8be2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97c9bffd1ca8e927cd6341100d51e29c3412734ac29207ad677f70abd3d8beaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9a91bec72ec733f3d92c6fc584f539196b029de71f040870acf41185d0071ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9575eef6d266f32c0cb270559b07028ce4af46a0e85002881646117d05d9c58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7414a2ffa85e4f437a7e1a9d10d9f4495d588273325779b7634b31f55b0f465`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18a783729cafcbb56917e10b34637afca0fa9306750580b3c0ce50a1856eb1de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `752d82de5f41c32e21af13eef4445a74efa23c9d4c14eaddc72d50ed0e770454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c52924cacb1e1d4390d3446a9fc237d400febee7cf30da6526174696e5527e92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8835190ef5494d61999e11b8cc99445daaccedf6d5dccac202c2f8e4fb4d45a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `020b85d981c7508483fe3b3088b6518860f38cf09b9f9662ea618bda2876398a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a266595f1d19db2d6a0108185f3bbc8b97ce7475346ab682e3be1fbac6473909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06fba4e6385d7ca79967e2bfc1064808cac7affcae5bad733afa332aa42b7e0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d214af907789baa96a4610b362b6e004f552662f1ca0baa2e49d37e97d197bd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2749de3342a1674739db221baf1f29f1470594f678c6aac17442b99970b16ce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c9deb3520968ffac2a8cf5f85bc8ca1fa89204d520998de76739e326f498f6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ae58ab0ab1aeed1778b6f748f9d475bec764846912b24d32f0ee5001f34bad5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d2b26040f53176a0aefdb8c5371c63f5132f904e956e943e690aa661ca96e2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2642eb038da272f58e7822e2fd41a89de2898c9a4e6179a173f0015e8080fbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `045695817be7b63bbe0aa501c112e50254fa3581f6d3ad711edd134108f29cd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e72c771b9cb95019583e3abeff196752e89c303e0381301aac9678d6a1fc543`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `502540280f68b8435de8ac2d072324552d62c2362f76cb776d93b1e7f11ce050`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ebb08109ef8645a9246fabe07c7cdaca1385a45500ffbc7d2cb44cb2bba71f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `749cdcad5586bf644b0b95fb4c1b621c9798cde2859215e7f8cdbc1f4a195206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `467d09f1898af09491db156d5b86ee21684eb1d3b5940d5120e37de07aa45598`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf2cd59b9656fdad48f7b56b65fb8f890cbf8f939924ada9dc77a909f8b57624`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c2af94de1c21bd77b36363e5cfc7b1ac9b54bf0b3c29c7ec1842804f964f549`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ffbdb69723ba1d20387f36921dd7b3716c311ee8c15306bd9efb119c00175d84`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8fbbf68558ef47991f1ea3f6358dd6930ef0ea0e4dc12cceba3ebaad74bc1fe6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a51a987e20c7d3f7aaf25bd385b17ccba90a67030f0d8ca058d2dd07de036d67`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39441bd2985a35c17ac3ab709181b977c88caf971a8e78c876726b10bd703af7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5cf2b345fd2833fec9f0df9fc0e1ffd6a9253bbef307527c7a666c91ce7436de`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d20267dfb6e818e65a736f048150bec10c2159ef9c207cbcbb95ef82704352d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1fd32f7573cac3013df301f5de452cda6d52c6124ce9f7d238bfcf1780bd77a2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `375494d1fbb6a46cdf87bf50cfc236c8ae9622505f6b6984e6122406dd83faaf`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f4fa1ed94b98c39bed627aeb73e1ff0d6947d70a45401977013270a42b099e90`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ceeef4d6b6afe45f93bdda05bfdbe1575d5fe0a8e72d05f25bb34322cbd739d7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4e0040d79e949c7df961cb83a8fa7788f7683b03b43eddef8910019fc915bc3d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b9eae6a358652c8dd21f00ba3cda0a29dc349c0bf3f0722a2b1f0d1cff6078a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ad794ebc830c64368ffb8555436f533c93510269769a0cae4bdb5a373b1b415`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `137d8152885ed32fde833efe7f90a1fb72ea25c282c4af532c46ee957de9df02`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `99bb13b54bfc90dd9ae2593d76a2d6936fcba7e422766fa9e52a5d021ab57862`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb382a3e9016e60797b2e80936212d52648cd1cb1b36e3b8fec67d1b6dafac9c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a33165155f0be9c42f0a5dcb5b275b974592360ac8cad85ae5bf9b49d0bb39ad`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1e61e5d68ac1c15f117bfbc43bc4b7af59f16ac2077c670710735166edf1115`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6939c2c503c309df6924f2d2afed3bc7619f9311fe6f439e537d7f59be34f0cb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e97bb06891d1583f07e322d469e56dc47d5d467e5feb5b7d9e896a7caaddb43`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7d15c69d1600af426cbdea58661c2fc06be2737ea4719e347324a5acbb67e6b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `916b2bbc6b0b662a01893254c3eea4911e188b828132d8503f481f4e59ef9d0f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `58d128ab238e1bee1a580fb4f206112c452f58cc31952269674ad5d7c1bc84e7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a02248a795db79c59708a925d080acc2571e4564a0d9a3661022f265fddc44e0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07b7765a4508bb6df208bcce979a41084f24a8a8fe66be4c97afd6a193a2e242`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b0a5e72cc329f3059e2f4a56245e7b9d6f0b6d0d73d3072f60ae693f8c6e490`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `74f4d924fcfa27b1ecaef3a2e02e6755e359d79c740b4e5672b3fb58a146ecb7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89b5790d310fd36cd2eac286eb4a9bebb01e747c759fb5f8b288112fd2b4b99a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5762512204aec3972c5da859ff016e1ea99a85a9216ce30132d7151bc4c9cd8e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3adae80b24384b808c41616301808733ff3a6f73b06f8f32045f0446b0c3ca32`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98ea106628efd1655d850a540374910085a4f5e7ff0825922a59aacfaecb905e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b53544b44e1a950e318a0dde8a363b6be4415fe27acea3def8260c3d90dbac46`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `efcb334432b61eb02c677696b0bd573071d08a72655315919cf91c6a1a48a01c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78a7f4275bd92bdfcb9373f1f52cb664ea640a8333028a4eaa312c20eeb5de37`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a248217202c7e9aedae4b8536644c7656b29107490a3a8d0b438fbddc432ba33`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36a9d562203bd1952e24c1f7b4045883f66aa8f1b8d935367282006f1ca5359b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17eeaeb38d91aff6845fca97546b77d5d652c4ca5909e3e3f4deef8fb78542b8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `537bfdb933c78d0302da8b807b2bba1d32ff4dd2df17c2bebbbbab0358f9e9b6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `524ac1ffcf7bf29bdaa907c2e1ff33e2ee1c38c7c1600d0a701d5a657f6c1766`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24d152333a1889933aea533bd60d407e21cdc711e3a2045a684b7220788acbc3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af2d4f6b457100d01f678c1b5f02d9404b077daf813a5f12a15f33631597e728`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `56236389ae5a2a3202920f5bcefeaf15e703d27bec005281e4c1ed0dbd80d101`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb5d3d2bc9e2ea53bae8988666c4f18e62470ab12bb86155625153b110eb111a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a442ed7338b44a67cf637a618cc86802e0fc720214913e7d2079ca9ec72da921`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e33be616dc94481d3ea405380334ab2522bae8042858cba4e0b9fee32fb1edfe`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eea0812cf97c4be6233b72822c63210aca23ad06a0c7afff968c41ffa57f9b4b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `306ed6ab2b19c276bd010574b11532dcdba4dca20ebd35137466249c3ea57cb0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97ddeecd0ad193569db7b19596186b4efc17bf43665f91be77b6e61155f84f15`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b678ce0ef1797e8b813277be7b0b9210a95d3851aecd24977d9d678441fc8b6`.

On 2026-11-26, I checked the pinned same-package helper. The source subtracts and squares with wrapping uint32 arithmetic, then shifts the result right by two. The model retains those operations. The theorem proves that the wrapping square agrees with the ordinary square of the absolute difference under the documented 16-bit channel bound. In the reversed order the wrapping differences are additive inverses and have the same square. The square fits in uint32 because the absolute difference is at most 65,535. The palette caller uses channel words obtained from the Color.RGBA contract. [Pinned helper and call site](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L292-L339) · [Channel contract](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L8-L18)

The differential called the actual helper through a same-package overlay. Go and Lean agreed with the signed mathematical difference squared and divided by four on 100 boundary pairs, 131,072 difference sweeps and 60,000 sampled pairs using seeds 17, 2718 and 65537 on Go 1.27.0, darwin/arm64. The independent control passed all 11 explicit pairs. Dividing the difference before squaring failed six fixtures, including (0, 3), where the expected result is two. Rounding the square quotient up failed eight fixtures, including (1, 0), where the expected result is zero. [Reviewer program](../../../../difftest/image/color/sq-diff/control/main.go)

```sh
make diff TARGET=image/color
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/image/color/sq-diff/control
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `da101f85e48cf8540988b592229ed0bd39c4b0f00157604b61c27fb8c377b1bc`.
