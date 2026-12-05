# Independent review of `image/color.Palette.Index`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The control distinguishes channelwise truncation from truncation after summation, earliest from last minimum, and an immediate zero-score return from continuing the callback trace.

Evidence SHA-256: `3c0bd4b8f2cd5362895c30d9ccb832f31e2d252a6f038785a9be1d86499632da`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `91fe500670657c2a9d35b1e56f75aea56eb62d7023b1dd5832acf8cdd19b482f`.


## Current independent review

The source visits the query and entries in order, compares scores strictly, and returns at zero. The model preserves the four separate truncated squares and 32-bit arithmetic. The general return theorem fixes earliest selection for normally returning inputs, with separate equations for the empty palette, query failures, and a zero-scoring first entry. The full callback trace is compared in Go, including a zero after a nonzero candidate. Go and Lean agreed on 11 boundaries and 60,000 seeded cases. All eight native controls passed. Preferring the last tie and truncating after summing each failed one fixture. Scanning beyond zero failed two.

The comparison and control passed on Go 1.27.0 darwin/arm64. Sampled checks used seeds 17, 2718, and 65537. The replay ran `go run ./difftest/image/color/palette-index/check.go` and `go run ./coverage/packages/image/color/controls/PaletteIndex/main.go`. [Model](../../../../lean/GoLean/Image/Color/PaletteIndex.lean) · [Comparison](../../../../difftest/image/color/palette-index/check.go) · [Reviewer control](controls/PaletteIndex/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. Confirmed strict tie handling, per-channel truncation, and stopping at zero. Each corresponding control mutation failed.

[Model](../../../../lean/GoLean/Image/Color/PaletteIndex.lean) · [Comparison](../../../../difftest/image/color/palette-index/check.go)

Previous evidence digest `692fa640d2be5a551e4c7c466f36f8e24480e91b73b3fd27a2da703a10328954`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `afb86463f1bea04a9787e799b1dbba6a5b2a833e1efdc53ba8bf1308d3f4808a`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `0cfc4e4f93c20d85876058c6deae0ae86f9f31b6d471616dd584c60bb23f2e0f`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `032a39275c1e66ba7c15de9f873fab377e63dc2a425020db7867b2c2f80ba271`.

## Independent review, 2026-11-28

Go obtains the query even with an empty palette, scans in order, compares uint32 scores strictly and returns immediately on zero. Lean carries the per-channel truncated scores, callback visits and failure outcomes. The return theorem relates normal callbacks to the strict-minimum fold. The comparison uses 11 boundaries and 60,000 samples. On eight control fixtures, preferring the last tie and truncating after summation each fail one, and continuing past zero fails two.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `108315639e6b3fc55cf3936728377c951218641b6aab02ec852bea9d589b5820`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d9f03543b0d621ac28b102c58055c0c79529342e5525c1b8fc81dd1f6b24e9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `837bf9761ea358b139f43a413f15eee9462d551f810b3ed2377aacf1a11048ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aead1226129721acf360c256d23d6ddb84cb9213f08e69dc748fc573c181ab86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c5a36b0516fff32f8f2a895b21727637effb71d8cfe620b728454433cd3c86c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28ad60cc4505f7fbe9291a2bb0f30f7c1c442bfd5edd3046fce587e53631b34e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99beac0a5c4a77d602d98205a3c861d743329483e6ce0a63a99be83bda2d7df0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e578047b12f7f2162ef14a6e2d579be260eb56ebb647f05baf804f1bd8cc49b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b6b3727ed12f668eac15c13bacd13fe161339612a7acb3eee1a11bf9709dbae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccc412075f068e2f0bf162980e076d95e8f256d2f9ebc741e5ccfbe7096c4e8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cc6f98b86a050a306664d184270ea64b787e6a110b84b989f743c8602b83749`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5dd7b1e3f9a2ea0d8bd0bbcf46987d7a0bde7ad57bccca453d7bd307e468d8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56fb57ec6e0bb350652e732b4a2af0cf50e32b6acd17629844265f0e87ac2cbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d87f231bcf2f5956249d44c245b16caf37b163e336a1aafec9ba7aec7e5f357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad64774741900279df5cde761fe3804d6817931623b4b8d4f2115d179b276160`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6864f09e4e39d6c8867c5ed5e2d98e49151b2b47c972d5be61e4b2e6c0111bff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10c65543d607dbed82a034035d3ac9080c213976f565d5bfdbc1fb06776867a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30551227ff4f54755c4f44736d04dc80856eff78b9a19cd57bdab82bcfff7a3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff3fe4ab91a181f00a22ee1f0725d4b40af09fc93663a98800cbb1e77f81ae00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d49bc5227bf17787bda4aeca5c54cced9bf61f85d0c3ad8c59dd202f76df7d35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b041c521e0d36ead8bdba7e7a4c6901b81b57c80f571a5f260ffa7fc3fa1de96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b7f479c071974fa5564a5f1c39722bbafc217cfc803baad106c1f2c1c555c3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f88216aa9162f5bc9c194a761c71d5ddee38cbea4a3f955bd8a21d3f7b29a32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `501d6f181dc494ee3858c803f888491b645d584d7acc2b9344570f40574968ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cdb8a6ba0321267d5272f095e290d719ef09b1405b0e01a178749f1158c029c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de8823096cac13b8f7ec290e526dc2ed20384d50d5779692261f9b40ec431d81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `366bdddff5baaaa9e56c7a95131c18998ad8f048faa62bd34cbb2f9f6a9ddda7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5003716d53ad9111e6b1d7c6b1ca238a01b0d4d7ccc9e3bdc8b7dbc106eb1f6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55d90e790a9d26352d4cfbd5172343adf6dde45b87b7353d9d232cdfe01f8f9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcd2d410af21c657e5e4cd7633fd216e479cc7f54bc7501ba29e720af4da6133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c8815b5e77ed562bedab6dfa5efac47a764dc843393821dc886fb3be337b2af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81e7e5e469d5c15c032092341754e4444e645279963329e48103be399a83e0b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc343f4074595ce896167842700f86a73ecc9a388dc525126d2e90569811c365`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fea8ce3997279fe4dc093eeb68558cdece04fb55c8ca20c6c8b35fa7847ed48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45ebebe6c2f677902ff0643c939ecf9250624a5eea6176ee95334f74364c42bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36edc1a9e6277dcc3704fafa872145d0e1260a0bd642129405ac8e22a67d9287`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db3c420c0fd40a11271a63d6d7ec538c40baad16383866e93b5747c74a85ff64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d0471a4cb70dee56fbeaf4b83ddf4fed375f3e2040eff1e3eba1fa1aedd6bb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce6dd5e16175fb8375c71b2d2844afe8605ae4e883925b7908059ae77b39c94c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a7dc2b0a8e0540aab784ffabf3355040f598c71b433a9c21a6155d97a4e5374`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9cd0a97826e832a80a3d32eda05a290f71dc15d5a82cb66a00ff8e0cdadf06c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faab7410f6e9f44613f7e9a3fccff780292aed2f4aa3ccb4de2aa339f7863388`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37f661f70f68a1fb5b8389fbabc93f9190ecbc9caa6dabc7d7e8d399a585b241`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `830215c16390a017ef4f2f892af06611dbecea60a5d659a2bde0e961bda62633`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ca15768f3cd41e50be48c1bf9d2ec6e45cfdc5e2ba43004965dbf130a7a1a2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec165adda2c7dfe3197d55cfb56f0d1a78dfc0e6eacad07da3bbdce2418a1427`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7fcb63ca44135fe31fbab0154105a20c6bb30bbbab8e24e0acc664d1d6ab498`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `664b9efed149a690ad3ef071698acaadc5a46ce73bc37e812c67aa75fefee4b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc15a65047aceb768d60cfedb84fafbe334368e4c32fdceaed29044ebd76b25d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12bb0aea8b34a9885c6b2658cec91f3a48373a4c099c6539734051315f8499e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e297a971d968c5c421a351afb37ac572f249c61e004df73dd934131f4e87196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37316d785f84d0a15bfe30ff088a764a8800dbaef11ca9979d4ff860a7b4d21c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64a5970b963a86c7bc497765a7890847031cd9bfa219bf62eee5baa99d482432`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `338c159a3186aba307f18779c06cc0adc3dd39ab106e9b4e84f5a472a4cc60f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `067666222fc06472e9a55a8dd2e382462b698df19e39ed0947e39bbd82296feb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4225a7c24913cf7ce1b49697a9d469a459f51b639cf9df1f537740efeedec231`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1f1b8003bdc496dce4b8c151a2146187e22375f86d735addf3d9b61578eb4db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab609c489678054244fc0e0a9ace4af7b76c3bae3f408baca906f350b5bf42b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf86e5b6ce59996d8a711a4a3a710a85dd15dd13bf55f617e74ea7862879164e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57e77cddf05668b536df948bbbbb94ced7e17fa83bedc85c856e840e12ecc693`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efffd21ed1c04366ee1c7145d92f253eb6d844849d1640b2638072710aefa07c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `228d24658d3d91efe7bd94234b53ff169658c8615bc9f666e777fc14bbd57466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df89548e891580c2c650640608de800c90ca78b301d26aff708eb82085819007`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c598848b73b9847fe202e934d9d7e30433531e0c59e7d578b052012bfe2d272c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65a34abdb7b7c613622ff5693d32f299f80ec8d9ab80d324f6beb1bdfa4b7bbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39fe4b2991c3799049a0d30483d11a544b4f63360598464d4ae22303d8dcb045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f6b44e138f871717eec2816ea06a44b671eb27c252d2b00bfd4927c6231aa28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6824fb2767aed3dbfc0d7b9c90b6c506bc6fd80bf7b05d6d43c7918fe6ec26e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99ae4e938061e2c725ccaf5f6d53ef112e013b556366bc2b3955145f24220703`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `114ee1dc9a22a1308cba6d38fcfa78861052ad4493531f8bc6a0e730f7491d55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55136206a805c2137291fda62d0e308057e62b959b9e7e4753de736eb8d5aa36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `923c0902f3815fb6f2023868907d2158b000cb0f1aca305ffbf3f94e5f52f087`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aeacc559c185d7543f7c2a3d29eb807070790038534d51300355a65aec28264f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c9ef42d2b604db8c7b120ce7b3f1d0a99514a43c429af9e116b3006e5fbd479`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d91d557e620153424d982ea093908f71f44e032fbd912296c6314462f7f5ae18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `774ef2647ce07814db295298aa0108e084224f24ff5a2432b00b5afb44878eeb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1472580b3727218feb9cfae4daea9c496d2b3c7bb7a66d2495d8ec81b0bd9772`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eaea84082aacce0c401664e96a7e1fa068c46c14750dbcf6cf12e58be207700d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f4b9d4238e7795bb1d911ff1df0707e4c03b0d0a642da6b1ba8af471ba9bd924`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe7b2e39a972c292e2fa424d53d82aa59556050c0b2cea40ace42b6116a773d5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39436a3634acab1e2231f3571f8e4e9b51da591ee9df1bfacd81e449d86fc336`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9ee8c5d87851c1e48e366cad4161a0dd814aaa6a3d2116ce292d3230d5a5b17`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `04b8b54a98b6056a5a1330031e31d664b011f4201b52e9b29f277043bedd6da5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf0bccf9d9a3fb481e661d9b7ab33799717d661d33be577078c0f4f503cde7be`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `901d7f7016152db213f687f66530a5c28a188d54fced5d90c52403fae83a5f9d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1c5de3b8a94185374259a348cdd6444bd1f8992340759d060028bf0b8dd0fb8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `56dbc4065c2d25914b12fc99b538ee672a547ccc8f6cc495ca9cc74c805ba231`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27311af7a4debc4b4c8a00d7f4e23be74bcdce5c639e1c091887736cd51d17bc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24147e85b6e6ba36999726a01b441c5b08262cabc2348dca390f2031f0245aed`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c7e7a39bf3d3d6bf4a6233af03df5f40326fe682707a4eb13a1424695003ca03`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30720acc1776935a92ee2cc707140e084a1c792b722de08b59044ab336bd26ec`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `99f98ca5e4d689ad007b72106e3e213daa2e2b8b807da545e8056b0d10efd378`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `495ba0b074be8f278c2a6754f2daaa137988d953cb5065af13b3a1be7937a085`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `582294ec1dbca1562ce55d4c0ac56e3255f852de5f79732f22921b7187721d49`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `891a087a9f25830bb292cfef040eb594ec6fb1a5ea649f7b9172b7ba970e679f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `899e81b19d9f18e09205b9c6e8e8b6ee24dad9ac71f4c7bb9a337987f82498e5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5129b53d0625d915b16fb940c90e2a913d1499026f7fb7b9a77ed19241164e06`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `932e9ee9e84549bcea154310f62309d3b14fd97760bbfc667c0fb99cc97a9bb5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19adbab0c64fe25a671af59ede9ced23078fd098ae372e9b4b5ab0f22a1ac4cc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fab1d24b6c25d1a4c7314d7a7684d355aabef0ec2d0a0f7da248ff969de79a50`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3fe8d367987de6b3a5eaab2acbc52a9f5200c81413d10868e7da2d70fedd98ee`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1f1acf8031dee1bcbd6e457302f3b987b978e3d5e850b8d2f753e26f7f03b93`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d915a73e3f01bf08e27d5dfcda5e33eca98d4055c9e6504aa505816109a59fe0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `29aacba6b1de278efc8647415129af7722dca7452f735e0b19ce9e61c5f56d86`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9859b7b6d356dfde6f90fe311dfaaed65e43690ab3fb2278595bec7c3b36671f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3a759fe7c38574f146eb4dcf24248e15879a6f296d62d3010bbbc59ca7b86df7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `917e608d23e76ed8525676d8450e8447bafdf17f9ecf3fe6e7417231f48eec6a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `120497419e8d63d9c4ffbfef3c9ce25e7d8e70ab7ce75e07a4bc38739b1385c8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6be9f55d9f969ccbb40361c75efba26b80810c1db823c5e0957b8af6ec90de17`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c0ea0563d73006ee7e983fed1f3d6fdaf886cf69d607e2ccd964f745e040b31`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `10443a22d0ef9cf1e1ac6d99aec5a1fc9c7299226c0e1e20cf3352085e0ec4a5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1475817bc0245d3f7fe3dc6ae60bd074f7360fa72b466c53763e84f717df51b9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f3ef62178f5098fef758aa451c554cf8a6d037c662d3b4ec26da8eefc2da1f3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `772fe12ab5115154879c95becf73228578529238e6f7ba174fb1313d99d1281c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28b02b5bd52c58a175ef06d9bffc263d95cd706053a0334c4688e8b5f1ca42b1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6c70bfb45b0174b7faa1c366183b6b4502b72e554bc90bd2cfb11e41a8838dd3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b2bd0855c95d8a82a6455647d2869a537b7419c82016ee9b44eb6e174b2e2ef0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48361cb6d825939e8b797642a3869354f73e98aa0a0ebd63ce383fbc02b4230f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72daaed85397faf64e303f3e3433fb0d202c021395d2f44e9ff199be10b69234`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00685c06f9ecef72bffd97016194d311d24ca2eebbdfb3c2d6def0898d97e117`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `837c159ed705a1da332c37e7e19ada56d8c2647d2e8ecb0a3c61512374228949`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f3ab5783751cb21ab78daa7016de5c89ae28a8f9ce739b42e60d927a8041590`.

The pinned function calls the query, then visits entries in slice order. Each score sums four separately truncated squared differences. The square is evaluated in uint32, and shifting it by two before adding limits each term to at most 2^30 − 1. A strict improvement updates the index, so a tie retains the earlier entry. A zero score exits immediately and can arise even for distinct channels. Lean models the callback outcomes, accumulated trace and uint32 arithmetic. Its general return theorem compares normally returning inputs with a strict-minimum fold. Additional theorems cover query failure, the empty palette and stopping at a zero-scoring first entry. The broader callback trace and panic behavior are checked in Go. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L290-L339) · [Lean model](../../../../lean/GoLean/Image/Color/PaletteIndex.lean)

The oracle computes the signed channel differences and squares in a wider representation, reduces each square to uint32, then truncates and sums. Go 1.27.0 and Lean agreed on 11 boundaries and 60,000 sampled inputs on darwin/arm64, using seeds 17, 2718 and 65537. Inputs cover contract-valid premultiplied colors and synthetic callbacks returning arbitrary uint32s. The comparison checks the returned index, nil-interface and callback panic outcomes, and the ordered trace. The model abstracts callback effects beyond those observations. [Differential comparison](../../../../difftest/image/color/palette-index/check.go)

Go passed all eight independent fixtures. Selecting the last tie failed once. Truncating after summing failed on the fixture where four differences of one have a zero score and the next callback would panic. Continuing after zero failed twice, including when a synthetic channel difference of 65536 squares to zero after uint32 wrapping. The control also checks pointer identity of a propagated callback panic and the absence of a callback call on a nil Color interface. [Reviewer control](controls/PaletteIndex/main.go)

```sh
make verify TARGET=image/color
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/image/color/controls/PaletteIndex/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `a686959b9021fb7edf3c48e8b71266e6d079a9ef51acd75e8bf244283fd19106`.
