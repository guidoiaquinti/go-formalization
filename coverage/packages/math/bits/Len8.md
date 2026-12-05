# Independent review of `math/bits.Len8`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes the least unsigned width using powers of two, with width zero for input zero. The native evidence distinguishes width from the population and checks high-word boundaries where applicable.

Evidence SHA-256: `d2d116e511a9123ace4e5f694fb5fe7f58113727d08323189e9aa49a27bfe583`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Length.lean) · [Comparison](../../../../difftest/math/bits/len8/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `103bbffd86ed1128c2751f99400d35bfa4145049b61b24ecf83e60d2f41430ba`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `594b026cb413cbcd36ab296b219ba5c329cae14db7b5f200e1a235a589ae7ad9`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1812cef25f2ff9aa143c94e6069b2a48556d66e3d51414f5dc64bd7636fbfe57`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `078d49cb06e87eb4696864149176594f073a078354fb698eb212ed6b0c48fffd`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `4745f50d2d6dc5faa152c150d0a86f23463680d03645b37c9c4b6aba68338e44`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `2746e24f686b0a4a3456b10c33c9369642fcb4a2ce19d1a3ac93689904c97769`.

## Independent review, 2026-11-28

The pinned Go function looks up the generated table entry. The generator counts unsigned right shifts until the byte is zero. Lean uses the same loop with eight iterations of fuel, which exhausts even an input with its highest bit set. The theorem characterizes the minimum width by the fit equivalence for every candidate width. The driver chooses the first fitting width and the control independently checks the equivalence at every width through eight. Go passed every case. Returning population count failed 247 cases and returning a fixed width of eight failed 128.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both default lowering and source fallback agreed with the oracle for all 256 inputs.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `87b2bf0aba42023934df3fabcf2b62082411cc112760d683e863339d2dc1dec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33a48c2aad15f2d363b35ffd9af490b5e9141f35c35d867fa28903a6fdd3e8a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb0b9571c425263f71a361fbd95111f65110dadfe58b349f57a44e59843b5fba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb18c1b5e9d7394ee8c95d579b6bf9e40b8ce9d684aa311e831c9f5434604ea3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a1b909670d3c867742e0f549054e94db5d6e643401168f0c271964583ec282a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6065eaa12213b474f5e1204979f62fcb8d64938b9e8881203319b26bca5a3464`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79afc9c7802ed04ad8072bee7dc240853931651661a2fdb974b065704a7d65f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53b7d906856dc4587d8c5c8ecfbd26d67bd39c11b306d6e63a3cc1e0863f2adf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8763855c8e42cdaccfdc49a6b4fa7e43e7ef1c63c09bc09a1c57d15d13899b90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa529f1cc0d7fa97fae5ae30984e1127960e7a036b8f97718507d71fb6b3c13c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dca5a8350627de3e59e66aea11f062349392f5655ce6d3f95fbb1e7e2490b32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37c25bb4e1cffe3b407e1ebd9cc5069438c4173a981ef3ce6341262bb065b336`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e36a5590735539bb6922daf15f5e448a779b24a6ce29845e7925e26a24fde3aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8be2e831b891c41e8d3fbc3d34b35d2451fc618232e64b227c75d1f3b238cd4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c81c7c4e222f138d76e97a2c068362a828c84e0288011b5f200b2a0c427e6578`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55f9e41c389e1734e7a1c5c65ac45c585efb7f7212ba4cdfdb5720dc1af982dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `639ba1f0738599a3be6aa598f84959a5e3f2b6e335656449e1107ae1c3bc219e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f434324b0150164a3aa2ec12632c136f3c690d19e9d88c35577cccf6632a3a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feb81b7fcf46ba9ca6d90dc25ed5547aac589ffaeb96b1351e63a43b0617bcc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d48a00a4c0f67e4844b569ced40da7b91c565f45bd39bc6e80355b4d6da23eb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86acaf9de2d52ea1a328d690cc080de1b7c2e003751011405cec2e0cc3afdd95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9199e240bd77791564a59a2b34b7c1573bb096f331789b017e968279f7e9c53c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d351f6bbb32530d4afbefa9ed98f134227b86c15c1b308b1cdb39d267e93b86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b00e0ee49a7cf5a154cb7b5cab80dcee84d6a331add38dddd30c32c494cce98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f49b03d644c9840c99cff80a3330ddbe8f8065d9569421ac569bfa6a7a837f18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8d2a7ff01456c26e239a742a94b6b4f56a3a68b20b1b1d3c122651786a2ee5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1756a088f1561455f48885039dc725f8724555246ba1f273e27e9d932b6bbfd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89527a483b2f6882cda398e5a328c31d43f19aa30c03dab97e4f5347e5d0f47a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b8d7588985453e4a501ab3017f1c24f4dc0a3ed08c564a06a99786605e1c961`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09b90db6a44d2af90a87a65437958a79307799cd36bcfbadef750e4bf5435ab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffce6ae9de027ac682f839cdf47332a073438e9ee0b44740a507bd8e47330764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93ad30144e0eb7a39d140e3ac79e5defac9560962c985802e2ad317cb4e50b6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20f4f34134c32615203d7b9a1bae0e8591fa7c2dca5d558d35ee293482003ec4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f030d78bed392b23034f61de11d0f90a2cfb1c62c560e0e303d39e4b8447d06b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9540ab5158f7d646ccda844ffaec53bdbb3032a800924aa7215a97da9d288116`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07bad8b44963463e99d85641eff869e42d3821a319e934290e94b46e326991ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `825da9629951b80f1f600395644c57c390f809c77498c5acc561b978884aa630`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4df81e59e37897f83e2a6999b745281238b2e2be93cf676f7689c288e67434f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e04c6315030b1b2ca35ab0fab877ff1f7a556f9a56592d7e653a65bd7fbb4e2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae4c4ad290b5c928ad1540fa1527f45f70eba54575722379ab0a15bf2bf3af8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a18b7435a1e3db3df071be990c7f04cca1a570ca107923f831d421c3be019f5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `958cfc862fc8b8c6d5602fa743ede2c6a9a5f37bdf797b5b56e2399095c69fea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `115b2400430565f2454ddf9380877afcbdfd517b5b3ec63baf9368117e0882dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d81b43f4306c2107c148f22ee95e2d8ac5d2f72d643b0f60d6919c09d8ef5662`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5bb23b3616c98a238d025e95eb8ea477fbb7762298f914bbab649cc76b6c42d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bee22e22f3d859c9f6cbba46cb11aa62c0529e239d4eea6d5d023c28cf621af9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1421053b59ec5ce1bc1b73ff9468e89f19394a2ad8afda4b5f4d17d2df4a6774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d44067602735d3e9be4c661e717b312164562917274637c4cfb5c0e9658e877`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b961d864d1e50e133812db9edd03cc6066b05fb876d4f735ad1b2b4d35f1e04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5be9ac393e6f47321206c122e607406596649bf226a8bbec5427e3b0fdec95cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a510a5972522d2c35f549042c10acdb7d9dc05d4bf8eb96471e367c3897cb13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58e237b78aa90592d3019def4b246151861bfa21de6dc68bbf0347ddc3f00090`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23dedef01a32165071bb8edc06cfd42fd3793336b75ed0294e580666a1a4371b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89a8b6430cda9534ed0bbf8232ac99435c2fe708b190c39bb7085c276b8ea7ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac55ff5d0c0f11f141978a1d220ddb6b0bc2148af864d00fd5805750b7398156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22194456f777428ae1b47a6536a290a2a8513c8acf85f703ecb1123f7058ac89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fefdeef32e659a8a14be8302add23baf52c0bdb3c372d66ae61c42f66ea1102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1864ad5bd71c1ac096cd4b0b0b076d1f8cdd01be9eddf55d7fa225abf9a2d8d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0d23c26a5a0f41454e127580af048c68181fb9b27177a5b9679e98915a0d7c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10872c5c41b9b4d6caccb66c916cb76f05a9354b26c41222a7eb0f2c54e340b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f89e738081936beb5b31f1222f74f27311f493774a5b1ead0fba6d75878e10ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `315f41b30041eafa352c682456cac799d45fbc0aeb25a62708988ce5796d9598`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2422cc4219b5e5f8538087de0adc1ce79dfe7b76ecfebebadea8320a4503c7a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e7c1ac70ecca87f4480dae3ba54c643f006c334d8d41ea4a5dd50a0cd91d793`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e07e077d0259fc5dec1451dd258978a2778613cb515499f448a97882d9d8c9d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `973e6b7f32a1be37652e94ed72e820c2101078ca4a15a2b82c5c0db02675710e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd00267e4b4ad36c8f4f26254cb8c446e1d6b334f9148e3c12919924b4a8684e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8750fb05633e0679f6041522a0d5ac1ae3a3b47438c42c27b1026743b80308c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c893e415e79c0a702e5b8444a00804b349b2b16e52f59f0f213c0e2b0140642`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e61db1d98779be51885458edf7c2997291d757709896cf028d0ac9d58f2aafb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3374553acee6448d32962b99ea54e6a39bd586bd21b8b3bf00375bc94d69304b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2ac673b64c12728048e83f4c87ed4b42865663cd2feba1c3b90e75d7129fdda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f57a59b9c774f66bf51d8d7442f8e3216fe5e4b64e9881d92a00f124f433cfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56ea53580f01d2411bb7eef70b3f371d279b817c1d24063793b2e77b8bbaddff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35b22cd3d5b3f352b5b423260bdb14149e85c4dc6792dc583c05917c74aba079`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34773a031925303526a0cd0c37c112e58ab79c99a1046d05e8a882e484d3e59d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f4183ea831094decc03d0632742148842418039823f86789c228ce89e37e4280`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba517b156fd0150bbeb68edf350621af261e80af55978b8bde5c8df23a3fdf7d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e32cfd19fb9dcff446e26d71fb93c73481247d32b7a6ab71bc11b944339b1aa`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69389544483715f3d7f0e41de70c6be04b3d30c177cfff121c5a780658922c99`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45e190db3f5bc8e78b5987da9451b28ae95862c4d4c8fb59d8a0ee658ae083e1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `138b343be86f273d3402e39ae3b6cdab03ce3738a8e7d612a6d1fcdebc98a7aa`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `effe2926d29e5351524867c71a7bda843ea1df8b764c207a633e22c4498cea48`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `383c46a7de51608009fa68d8bad374136fccc05e45c76a305c312764b4ec543e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `370ae0d23122af5567c336cef961d0458a2ef441660fa1a420749766929d06c4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de56f9f75d456b0923dfbab90f1e58da654d0c13d1f7a053c2aa4b378b4a85ce`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27fabfcd811febb1422e6df1c359654f56627f6625a591ecd157c806d5d1ae39`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `131bae6e4fb8309a9023e0f346dbfbf2240af6653e8694f14d214a3711e55c1f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `981a862033acadb80aae9e121d8a9631bac72a8fa59b1d9ba12a275ffb5db8b4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6101bcd185cc899dcd3772385c817dddb6564c060a928ec064204648cdbaa7c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9088fa27a227f0fb7acaab1eb690c1a910a9f2ff3faa140f0462f4f0bee16850`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97a79c5a7af87ce60463929b4395ed3068396697daa55806bc06c05826bae1c5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a6bfa2a687658132482fae97d9ab31ce5b8250297dc5495f54d204e220f1d9f9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6ec1e81a3f95c810f0707954316b274f4d9be94d1af9d06ebdf7ed8d013d5cc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a0c992170b028a75cb8f0a5f4a96529f01ca436ce45e92b59a2959cda218ec4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41cc4b0a7b9b711446d065b75d02e2b5fb61563d579ddaf6741244125c5e602c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `43e3a7fb65f3e9a47c135165bb8ce01f9fcee378c687bf0e1e6fac4b4592baa7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3391bbba6ed1344d468a83d85abfadac25f39a04bdc4650e051b69521b015fd8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a6053bd800fc2be49b808c9ec0d6779c02eb25ddd9cb0e11de9b96385362ea5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `717ffd1fadaae6063d528f780281bbe456103ba6bf26cd54d4a9cec93fc6cefd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4c3d02767f610a6132fb731d68aea52d3ba2aa9314d32634a06c52293f741be`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d0b842e837ee02e36422002b19d0029ddf9a504d4abfc706ed9e23292dbdfde`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `295ed14b41552a5aaf03e8a295a0eedb8c9ab20d08f1a6dc4a9aee6e095f00fd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44181124f0bed377602afe212bdeb44f8e056b08a28f6650ed4b02dd8062e20b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7bbe8fe933cf5e704d6ffb425f62b56e6300eb0ad6badfd854de0ea97a45289`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ad4bb898060816fdb013db33a5fb290f17f498625c16fa1a51ce55891f7fb4b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `adfe3abad2d1c18f1cde25fbf607304686004a46b61070c0247bacb86e5ed2e6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff213d2b8adfe8c404e0539fa3e867c6e6e77515e7e9ab71741eca4ec1621d74`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `659553a560be60b3b87dc89c5ebdeecb576e6426e94e4ccb43dfce002fa809ec`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `86ce4138b0dff549a5ae6efeb169116e503fa0ad3be12268df65dab05aa16d5d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c32dfacbb372426901296c372908444dd32354d0cf17f72b1e19eccb71dbdebb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c2908492b1e7f4d54f0573682d25df88eec526cf073ca22acc02e6ab6319b9c5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bc322b1a81d39809c52edf814baf2f6c508aaf313202645d863d5e8b9901e639`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `defdf60a4a617bcb26926e4d2f975c0c8ec2e02e263e974339712f92a38c9369`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b9b5c645495a330d28489d61e4fcb7088531b36a57aa59ad4dc01af823208ba7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `65fb4eb57efb63cfd97e720789fd1f3c61f5e2a739333fe0c15fdabfb5b900b2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8cf9e3d9b42f79b1613d0237bce40d636ddeb6b0379c03ec860cd9a2df93896c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7cf048d26ea48cb4c47c39488c5f9124e28a3726bf8b4d1e8663a75fa8218022`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c836e5809ded2130a39f9a21d88938e0ae2b1d94a17eade57b69fc21733e709f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7b36738b50cc04a6d3741855371c1ef1fc5d90dc5b5de83b3344ce175643362d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `54990163bad8d15b8947dbd3984ce2d6adfd99e15c31338ffae8f300f5b039cb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `48a020bf5b1825add40f3bb4de31eb931732d1b648be03aa100098fe87e3f73d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `af25007280c0cb6b3aeb171835fdf96168c29111a71b64423f00acb0d9d72df6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `145a5595cd00fba68a208b789008446ccce58d734c968c6d059978d3800b3fc3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5ad7189283fd7275e3774db6f6f7daae78d3a2b5e9e85208f8206e4039cad074`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ed304d56d6b3bbecd0c65f19fc7521c9878cabc097bf588db6687f1ffd785845`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9c8a02bfae69ab35db41e2d4aeda2dbfb585694cc78fe323e242cb3a93f7ebfa`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8c265474a5c9bc9d8b48f970ae50a130225ee90831cab08a8c795c80b8b9cf23`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b2bd3f8797ee03dc1cfd00a32eae5ea6f914bd11907f067e972cfef7e5b7da1f`.

On 2026-11-26, I checked the pinned table lookup against the generator and reproduced the generated Go table byte for byte in scratch. The model matches the generator by shifting a byte right until zero and counting shifts. Eight iterations suffice for every byte. The theorem characterizes the result by the exact criterion that an unsigned word fits in k bits if and only if the reported length is at most k, including length zero for input zero. [Pinned lookup](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L308-L312) · [Table generator](https://github.com/golang/go/blob/go1.27.0/src/math/bits/make_tables.go#L85-L91)

Go and Lean passed all 256 uint8 inputs under both normal and intrinsics-disabled compilation on Go 1.27.0, darwin/arm64. The driver finds the first width whose unsigned range contains the input. The independent control checked the fit criterion at every width from zero to eight. The result is bounded by eight, so both sides of the criterion remain true above that width. Go passed every case. The population-count mutant failed on 247 inputs, including 0x80, which needs eight bits and has only one set bit. The fixed-width mutant failed on 128 inputs, including zero. [Reviewer program](controls/Length/main.go)

```sh
make diff TARGET=math/bits
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/math/bits/controls/Length/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
