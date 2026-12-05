# Independent review of `internal/dag.Graph.Edges`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=internal/dag` passed 15 differential comparisons and the shared reviewer control on Go 1.27.0, darwin/arm64. The source gathers all keys before sorting by rank, including keys with false values. The proof and rank-indexed oracle operate on distinct ranks.

Evidence SHA-256: `bf7f1b7e7cf8050f4ebeb327561eea855379fd2856239ff7a1d886b69c1929a5`

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 15 comparisons and the shared control passed. This includes 23,402 exact-cover cases under the recorded topological insertion assumption. The unrestricted reduction gap remains tracked.

Previous evidence digest `0422ff9e7ee150d3237443eba7600d33e72ad5ba1e0d01aaab97a54680bbcd4f`.


## Current independent review

The source ranges over destination keys regardless of their values. The theorem fixes nil-receiver panic and the returned permutation sorted by distinct rank. The control demands the order z, a where z is a false-valued key with the smaller rank.

Go 1.27.0 on darwin/arm64 agreed with the compiled Lean evidence on 171 boundaries and 60,000 samples. The sampled cases used seeds 17, 2718, and 65537. The native comparison (`go run ./difftest/internal/dag/graph-edges`) and the independent control (`go run ./difftest/internal/dag/review`) both passed. [Model](../../../../lean/GoLean/Internal/Dag/Edges.lean) · [Comparison](../../../../difftest/internal/dag/graph-edges/check.go) · [Reviewer control](../../../../difftest/internal/dag/review/main.go)


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control checked rank order and inclusion of keys with false values.

[Model](../../../../lean/GoLean/Internal/Dag/Edges.lean) · [Comparison](../../../../difftest/internal/dag/graph-edges/check.go)

Previous evidence digest `61718ba8518bd6d1282a1896bde718876010a460a9aeefa383f9370b92089c9b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `44327f8dee5f4fc7dcc43184687a18aa24bfdbbe807959fbb42d56df81d78f40`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a438e76d3473556c688a9fce23637feeb11f2c23d4c57ab2fbaafe6104877263`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `22eb250c02c5b5ab4dd866b0ccf57f8fedc427a8f6e667e4b96bde210ced8cab`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 15 differential checks and the shared control with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `a205ada41a232eb09d8c2c6e64de9b57c108e341f5a70f6fd1b7eb6460702142`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 15 differentials and the shared reviewer control.

The preceding evidence digest was `d841e121112d2941266cbe910a7933ac009cb2c8f9c467fa1020ee78c4353194`.

## Independent review, 2026-11-28

Go iterates keys regardless of values and sorts by byLabel rank, including the zero default. Lean models the resulting permutation and proves rank order and uniqueness under the distinct-rank condition. The control detects dropping a false-valued destination.

The normalized `internal/dag` comparison and reviewer controls passed on Go 1.27.0, darwin/arm64. This comparison covered 171 boundary states and 60,000 samples. Samples used seeds 17, 2718 and 65537. The shared evidence changes add archive/zip and index/suffixarray declarations and extend net/url alias evidence. The internal/dag proof, model, driver and control sources are unchanged.

The preceding evidence digest was `009230e86c069466fad5f25aba81c905d8ae719a002b859719f7cbeee586b214`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b5f0931e15186cc4311fcba2f382a11a83e528f7ad133bf066ce857a8d1c0b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5507f11d4f260d1143211095b312901c2ae1c77e80a412dba3de19a6320ff41f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb34f19ad6229c3c8bd6a25680675e9a5fd0d58a42417947fbc6855c0206695b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e5f666e3b8cd246e8bedd1751581e4761fc73e717430daf3ccfc21b88467a0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4a880afe642c3f40431434b8708edf92953126a9404cddcd8080c403ce5cc03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32d7545f95f078a9f64b9b41b77c6cc8df5a7f29a9ef6f5dfb3557aa3d265ae0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9ce9e377c7122dc0cb285af3dc18c8c1c6fde9d76308f43987c4bc3de8f16d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7732ae5dd287266db7b1c542815da2c72c1132d0f5a41c05e24551493def107`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0efe2e7a9ccec2eb416c9842a2cab05e0f9b825b390c8dfb965b794998b3caa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3257ad075065d7ee0215223e5d1a80d258721b169d7d4a2f86d93216ce23818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9fbbe8ae8cd3c1aa758b94a03d9fe76371a3dcca5878e3e19aa84f5e51739da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b6650b7b8fc3a357d677bb0cb488f98cac9c974a62dfc4ac88084574d5e233`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1ac086a52d045614147de4533800e536cbf7aef6e81bec9c62648e6f6c98259`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cbceb59c7bcabff5006d8894c63a17fff7108b6362bfcf889bd9094efa4dc28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fc2eff4deed494b6e3c4148957eaf1b8c878cc8cdc170b067b6bed3cfc20f9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c2054050544d94d4426ea1ad16721a99b39e64af84723c19890126dfa985d31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68084cc8b4294b16fa2dcac885c178c07a825547bebe5a06d237f1ed49cc5a98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fbc6a5ee02e476773f1293585759ff29355bb6a6814ecc9a36dbb64b7f7c5aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f922e5d326a166828a418c99dcf3a600677152d9407f09730bd3a6b7765eabca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1831a72723017e15f30423cf0a78f62ed8b539af640e4211ee87d54d1320c91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9396cf5a6f9254cb94cb2a9358e1d0d4d3a54c6a0cea8d9b404c6ccaf2036c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ebbbffd969b1a26624be6064749e1448eda228d2ecf24a2fbdf87add3ab0bcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07f1b13e7194720cb52d3a274abc8bd38125b5adf8c542fa262f0481f6ddd334`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64f279ba661494df30cfa09c53f29085e08d2674fd4240907337d19551223846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9de68ff634b59456fa07c5fb6694a5adc1d74888d170dfd7a2fdaa940c720db8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66bb35d6ed937893f81e7d1dab78f0528441b468919759dca3f7460fdbcfff00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33de1cd2a8498f42c12c839264e80efa60c4ff1061ea02ea4836f03678c9f663`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bc04835c983b7856aef9283f2b40f3f1e59f39990bf5d19c6f99a8a7e423165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4d40e659ed1970901403eef92df3071db9ba0e3b645038b74754e276b3349d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4f7e61619f22b0d373bcfc9e706cb952f37c6779a8e73e0f19df0878658ef5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92cc729f6b86d58c8086b3e883f6df832caa7b90ab495e2ba270c4645215aa57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dd2984cbd1008331d1bb260b4a095dd8f325538a1c0d7c262af1e830596c7a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f55690d76c3cca70abe1bbfeda1715bd3a526d39ab2c0d401d99de3735643a7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8659d9df5f24be37dfa5dae6f7907336db7741e4a14efd21ec2b6112c11aca4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6041559611cd7fb4f09937cf1bcf3b7edfdb181422f62cbdbf0f742887e55baa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `448da26a84bf3bef2c9fa65ba5d19c07291a7db57c0dcf58bf6ed7be23cfa534`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4980b7809db5c8e9eb3dab1cdc96267230d07c23485cdcb8e4b7c9ef3daa4f98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdce6242e763abca4f553fb083e687c8844afe57fbbb3bf98c0cbc5f91581cc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a83e86d16e3df42cdc8999ec7f24fcde0c74f05b62b5d5b1bba7eaf590fbeae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d230d9bffdd23132a79b8204870e9f38587df03f2271c3542fe54d5003042191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a6d1e93c81aeeec18e4b9bfc92082fdeb92a4bb4236f6cd9c957980ace5243a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0889368da536fffba2f718135e974e3934de2f31417d7080577757a6dda85e6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1b358119b6c18ba2d9af586f5b2685072d103598815991833e4bac03bd8371f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f99b73c6474cbd5fcd66e811b1f5e3462a770bdd1dba2980f18f091dc16ffcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e436fa2339887c9190a91906e1fbccab2f6cb1f2cb0c8961a232fc5f681106d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cb36154a481cb9a9d8d6851adf844acb77288a19ab3a558430baa6111c73962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3725755868330c3ef02bbdf69bdfb3c09c3b2ff5288d3fe5a96ec558cb958423`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b51b5a3c12a0128d92caaf7bfbb697993cef9c9a67f48882c5a01af2622191e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d3f4585ef04b01a68bb935946303af350f64d10993184e3549d7b0df8e462b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aa6a1f534b1548163c5c7ded0926a07a72d861b584b8c393cfb22893d2a16e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a90e19af09ec7f8eab9d16f7519180fe31a61354862a610b0127e24b25f030a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08482df28cb875cffb336f6a007e9824140a6bc952e6d2d8153b406db0d17a2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31b5d0f8dc913c4f93fa035cc349b3a7b0112b4d1b5a80c675947b3a9f1aada8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18e0da28d3946b6559dda23f730c694583c9ca6395060010316d505346490383`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8da5a436ab4759b004cc7da45a2f5fd75810d12e39b5dc169c5a548e9ccf1d25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9671ead249c7b845acfaf2c2aff1013a1d5e70d86ce5b20e27edca17c45ba43d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7036676496dd316c37e7a358f84e45aeea1de1998215574d04addfc6fe4028f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aff30ca992399020495e91814d4864c98ad40fa1700f5a14bd372a68e7f4e07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8295fb696110f37ababd7f42faebb99bec8661cd70fa465859d063070e239a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6a62e0abd44b9b05e3303586ac708c64f0dbdb8508ac97798556c9f918572ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99028b152fc7e3ca79bb6ae21ce04d237395bb8698c88a67d7b80696db04337d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ccdf8586ccf236d1b52b60ca12164d8d4829fb7e6897784d1047b7ad3f8e609`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19a630817b999c2dab4e32e55edee3affe9010d0c9418c0e1333bb3175ca2314`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a421b1715b19fb84713c6ca0e8354c115ac1abab1e34c52e3c3b4e0116134e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9d6766b4d84eaaa2ab96f6a0169693209fc76ff14469e2f4684b9072bc8ec94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55d0304ed90de929b92d8fe7d7175e6ad7ba0042db2776d9484eead67d3899e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `218f362d7afd2add234f8cffe829481afa6d6f3d0b6b5ff98d7db18a5502781f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47ca1a5c3194bdbaf8b69cdc02c3691f78be5e04deeff59dce32bca8aedd2539`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da9193570e502f655bd4f192081c906fa1f025a12ca420b70265d0d907398091`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `883b81d1faa674668741d75aa146bbcd42dae1754b69fa9e625f7561cdf1e90e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ede2eaaeca16204cb9937f9a94b267f1710b50e79dbe0789b6be81731d06ce41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e762cfc8021f15df3134c98e33f30408507d4dc97d164c933b5cffe6585bd74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d90cc745a210d13fda8ff4afa294333e47851393e08fe5cce672c2f220cf51f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `186aece8d44abe368df5f11d2f489f46ab7fca28db0a75de799fbc84d6c501bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05440ceb1485bfe367db368025c01c2297f215f93a579fbf312ce9a4689f4fb1`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `58ffeb6d499cb96d0cd26f498b87d8b0b55aa1dd3311149d735ff70c836fa30e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ecc593e3f1bd85911c861fb3b09615f778cc4815f8c2687c90d9d49d2cd4ee01`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66dd3dec36c470f18e5ee378b3533b3996c5a4454f18daa8c04c341347a397ea`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c09578fd750f73b13cf2222414b2fa09c423ad85d2d5f3b7c586db2cecf8441`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa9111400adf87f0e70049c6081574778f7236f5a352505b4aaff944dea9d8ea`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a3cf2fb75d821fe8e69785e7754898bac3a942f4cac5c29bb896a780b1d3af65`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d874ceb92db974b26199f6bb7932864e1146495a6d257a6aebeca60f8a47bce6`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a19e41f215c586c07e037daf256b6b66f5f7b45c38b1485e005b53e9cdef2304`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `65af8928445051ddad4928926fe47b7f0ef94821c332cde698906f1ec589d24f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a20455af470513ff9b1e3436c766e778554db42a1cc6ac8072e4a9f30c7b44b`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6bd11c424a8e517657ea13a6f72e7178b8c1536865f3f85741b5c1a1f77d836c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e173490df0037ed3c8d5460f3c1eab5c8cb58c8a0c82eb7b80e5e985ee1635a6`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f6a4902a36a970e7dd4be61b85808bbc708ac335462214817087234a29bf059`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `364dc7be67d018d73f21d51a74c35593e64a50e767f6073c860c67e4ca5dd938`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d71df8dbc3b8865f2ff8167a5ee9f70c924c39eee794dafa1cc069d63084ec2c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ae99e0982cf8ba7db9caafea95ec1a13db163ad34cc6eb1b3dd46f883ba13ae`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f196e5fccfe809546e9ef4fd379dbfb3c48058cc1091b1c446876f8c87e2e99`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94b67fff157071bd810ad7bcff8e3f96ae79395c4eb9383d9d485efe44e12df2`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d68dc5e0d9a05d5dadc6d50f23aa0d1b569a7682c6f2d000f897f8f2a573b034`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff751b574921c7e4508ab19df92251ad4b81410124bbc7aedb4b928812bffc8c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e19c954948d98bcb8c93236559cb622db0b684dc54f2bb89de57269054388b5`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7617a25abeb0b991b43321ef2dfe482936ffaa6460a7516c24d55cce778c0e6a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5f919711e4ca370a2a9031a88ae815591ba131155a53057f7da04e894e05e3eb`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1a1dc2f191b69a03b634c7835f7ce04a33f5548a029fc34be8e7e59cad3374c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `600db3804ee7fa0e304f71b99af4099f9f21a3037963493ce46c34f9c660bc06`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f53cbb37787f6e41515179c0d9bb7c2dc8e1730b2c47a305f04289b208e97d60`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1ef8c1bf4007f4dcbd522bafc2ca9bb0aa0379f06a287ff07d57e92e11067120`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7a89bfbdf0453ae860c9c767720bbbefd82955a2c58d60c83f421c941219bb97`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `538224da7c672c37d4808f8d36ca6ee04166213832222b1cc39bda8f7ebd487a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `056617fe33cf340a1f9d609f7d82fb0a062ab6b2e3b13113a1b7f881fc0399b5`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b2e24087f62cd917d6e19bf65dad277e087a1316d738be42cd777f3bca1a981`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47ffc138181e76b82f807fed1eaef008df740549024dfcbd8f29433ba1485a1d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64a8c6d50f3fbfbf3d4da0429b0a517b91dbe884fdcd42b480307c0c915b89e9`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4022d85a9dd700c7a9ae0e47a7729ec773a6e39b7827c1f1809b3ef83883f5e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1b9dea8c1e419c3adebb8023eb7377f7b42176f1268639dfc562b6f6c8c8e797`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7736c9a4a8ccb9ef300811f5a574773e2be0459513073e91e026b8c2548c1307`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1c3499f877a20d6bea567e216a0f3ebbfa2c9d5236e7f1b3b27f46bec2653267`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6f4bf2296b6a11e504f55eff05435517b52f4db6cfc3cd75beed258a833b35af`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `273f3fced453923000fe41a79a415deb2c9a007346345e9e7a3f1e71c1c7c053`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `01ba0e725310487905be0fac695c2c36feaf2807f7f7ec9409a88ee495b01e28`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `16c62dff51de16431ff9c1389133b8ddc323ff8ab406bcb5c7f3d271c077b643`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0163a7e2894227abb8ad86431c79a1e5abece869a1ff26ae97faaafc17280728`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `71930a299dd2088f50c206334cad1d12ede94317e0a78d3cf387aa2a9ad72d20`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ca180eccff37a91fd66ab63784972b66a42cd3310e549ac6a52219d8dc684ee1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d6b015a253da730a1a34c57c1ea86a5159aa94b924bb52a6ace48258f6cb3156`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c20a0ca342fe5d36c48ab007d8017d8f5efff76607cbfc4dd2b46e20ed21d01d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cc32915df19ca8cf49f163861199558eeb047ff0033f89348fd225d014258f14`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ee450b4a91287be1e55be01ca9eaef3064f4846689499e8be48b64c9df1c9a6b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `623747059c1aee4ae9f879e2c031578fc076e9982cc5357622ed825296c62ffc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `09b62a4238bbdd05d81edfbce2d67cff834e1446b393d4692d5512dfe9fb4721`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7dcf037d86fc06b43f29564d4ed2dd0de621cc919199010ea9b824988ce73f43`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b2b16e690a2abd7047573750c028f3f7416fc4a4d2305375c04dd592b14a56ba`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `25769dee4223c926ad4b9397d8555e92bdba9f9e410aea53a060d9ede4be223b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f66e3dd0d09eeb109664c3cd275b993281374f4ad3b1c54b80e21c06d02dba93`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1323e34b88f16b7b729b1aa870ef596375cc1b2bab23d6362116ed9c4a432b82`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `148281b5f1f1889b6cbeeb8f635c860b125f2ef04184e789e70f59c8d09ef747`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `751bafb85b2b85a200cfd89e362a4dc944cd638c88f0acf19b69ea81d765ce93`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `2fa69e4ff260b9281a19b8a7ed7d8bbe3513c78eb24d7e946bfe0cd250507133`.

On 2026-11-26, a Codex reviewer who did not author the model checked the source correspondence and differential oracle. The model enumerates row keys before sorting by rank. The theorem gives permutation and sortedness, with distinct ranks fixing the order on the tested domain. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/dag/parse.go#L83-L92)

Pinned Go and Lean agreed on 171 boundary cases and 60,000 sampled cases on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The names z and a are returned in that order when their ranks are zero and one. A mutant that filters the false-valued z edge fails. [Reviewer program](../../../../difftest/internal/dag/review/main.go) · [Mutation fixtures](../../../../difftest/internal/dag/review/testdata/review_test.go)

```sh
make verify TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `1ffd811d7d1d4c7e10c21040dc69317ba469802cf53335f9728634bfd4e2dc87`.
