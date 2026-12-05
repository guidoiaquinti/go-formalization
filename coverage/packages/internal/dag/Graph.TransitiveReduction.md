# Independent review of `internal/dag.Graph.TransitiveReduction`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=internal/dag` passed 15 differential comparisons and the shared reviewer control on Go 1.27.0, darwin/arm64. The theorem proves edge containment and retention of original covers. The oracle checks the sequential deletion scan. The known unrestricted exact-cover counterexample also replayed and retained the extra edge 1 → 3.

Evidence SHA-256: `03ce0aa450b7e9571ac06402e7b4c127806f9c5c6e96b9e17afcc4cbc77d6393`

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 15 comparisons and the shared control passed. This includes 23,402 exact-cover cases under the recorded topological insertion assumption. The unrestricted reduction gap remains tracked.

Previous evidence digest `0187b9a2c9a06b7a26e7cd1d6875526e2708c8f13e84bddb8fc9bf87bf5fc1d7`.


## Current independent review

The scan consults the current edge relation as it deletes. The theorem establishes deletion only and preservation of edges lacking any original two-hop witness. An independent mutable matrix checked the exact sequential result. The control distinguishes leaving the direct a→c edge when a→b→c is present. Exact equality with the cover relation passed on 23,402 cases with topological insertion order. The known unrestricted cover result remains a separate recorded finding.

Go 1.27.0 on darwin/arm64 agreed with the compiled Lean evidence on 1,590 boundary graphs and 60,000 sampled closed DAGs. The sampled cases used seeds 17, 2718, and 65537. The native comparison (`go run ./difftest/internal/dag/graph-transitive-reduction`) and the independent control (`go run ./difftest/internal/dag/review`) both passed. [Model](../../../../lean/GoLean/Internal/Dag/TransitiveReduction.lean) · [Comparison](../../../../difftest/internal/dag/graph-transitive-reduction/check.go) · [Reviewer control](../../../../difftest/internal/dag/review/main.go)


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control checked that the scan removes a two-hop shortcut and preserves both supporting edges.

[Model](../../../../lean/GoLean/Internal/Dag/TransitiveReduction.lean) · [Comparison](../../../../difftest/internal/dag/graph-transitive-reduction/check.go)

Previous evidence digest `bffaf4fb171ea1722b18c6a9b256fd088e6149945edc6151e834f709513ad4cf`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a1845d2fe3e7cbf572105726e8f403593b1c1737f77c84d938da5868d99769bc`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `5abede04ff030bbd2a7ebfa53ad10df4638eccb4b5d3ed332353045129c63e1b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `dffc3d781952550431b80dfaab7ee232ed5f5038a1c0bbe68957a615c0918904`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 15 differential checks and the shared control with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `bd89827f45211164cd9f56fe879adaedd84ce176d88af7fed178eb44e42e3016`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 15 differentials and the shared reviewer control.

The preceding evidence digest was `98b94688222de7674586e9214c3081b931f0ac6a24415af765ca5274e29d36c3`.

## Independent review, 2026-11-28

Lean follows the source’s three insertion-order scans and evaluates witnesses against the current edge set as each deletion occurs. The theorem proves that the output is a subset and that original edges without an original two-hop witness survive. The oracle compares the sequential scan and also verified exact-cover equality on 23,402 topological-insertion cases. A no-op fails the triangle control. The preserved four-node counterexample in FINDINGS.md limits exact-cover equality for other insertion orders.

The normalized `internal/dag` comparison and reviewer controls passed on Go 1.27.0, darwin/arm64. This comparison covered 1,590 boundary cases and 60,000 samples. Samples used seeds 17, 2718 and 65537. The shared evidence changes add archive/zip and index/suffixarray declarations and extend net/url alias evidence. The internal/dag proof, model, driver and control sources are unchanged.

The preceding evidence digest was `ad7d7d9ea6ce94721f1b36f2a0b62dde34182af45592986ee0ceb308e841c28f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `110aa36d9d10c80555a6702626dc1d3058ac94480dd37396582c41f4a4c8f4cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b211dd365bdaf124171b506b5f4d51793bda63f70a67bd375a4e46fddfeb748`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `105fa6e18fa96e4b303d1d92bd90c7ac72fa69d52058a973a6be4e988e92ab74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3b64addfb9f42b4a976ec457305e85e42d68850f648101400128e8e3f13fd13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb69b3f2850f097f3afe21b2e8725945a770c2c619a45524053848e260308215`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b637ddc087c7b170fd122c10670a1fa10bf46fb3e6e451fea611de88c5417785`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e03dfba32493dfdb33f23ad0729e993ef2ba2994498224df684b509c35a8bb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a78e3e198ca39d1ebd4177a27335b717e3563771abeaae0eaca1fecf2efb778a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1442f3429a4a792b5759d8dcb6e30fe2560ff61eb7baf4351322c255fd0efb8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09b38b42f3780d3ddac4755d2b612051e392229ad196c29db9c7fdf1eec648fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69130c2cab186a93dade30841029724a6cbc02c202d3866bab332eedf43cecf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6c42c25b969f0e6fc41fe8cc02154439b40586efa87f41dbbd730516d29ce72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c479c13c66dcaa4c08579f89beae5839d69d3fff89d840c389da348e461d8b5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65ed840187100eeef295b11a43e48623ec290b6cbac77bd9471a858f9e74cc6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1461bf81378597868854420b8afd9d937b008d459a2946a871b2304004ef530`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de8baccd920d3e13f3abc18e89d3f5da7edc3ab4d44df9cd2073a0a68bcbf129`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e964e21d171410e9f7e4f1bc05bba926ab7c89da39f584705b6b1de7602afd95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e88b5a13b9328e1a8e7a1d3fdba06dce7e2f9ccf1d56e71204c3ef6afc7aa2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18bf61d90cec69d09cbb664a938423a9878b7d1dcdcd244e49dd2315504b96d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `264371dd6f2e5ac3f2413ed3861ff38fddb128bbddf06947dc746a5d30e46f67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f09c1c4228097c5792e12e93888ab3361554580dae7096cf12a2ef24f870aca4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fee567c1d441d02ee57771d8c9fd1d105c4819f14c56d0abf5dadc281d5f70f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd804adf56c49f8acfd418b58991b49bc9f813ee6c8c770b3e68d398491aa92d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `280519fe5696add7f4a3db6a8fb0b0821008d272f67feeb5ef4a934e35a81a52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11445f1b6b6a8573a6c639c1cade9108fbeba4b30fc47503844d46752f3b2e9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c60f3fc9c3d8168327d46c9ced922ab3540e0517398fd2be68d6dc0a326cdc88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `202fdcd2fd2b264cf8cbb5a77ea2729301d7143f022eaecec9fa36768a951e89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d028db799bba5592f630ef2ce3f8ab27b2d4543db2c380b88d7febfaed4de6a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96ba1516da929c76b2f80c1d891bff9f5be77bdb19b5bf88cb615b9793c9aab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c9791972eda363526564586d0f1f76195f56a7374dc156067e13fe2fe288dbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db7cb4836f066b1bd5a61a199243c8cc5ca5534ccbcad513e1f2af68c97d4c55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41c106078f5a6516c5ea705f5ffc4e4462f12748ab8b5ba4ca4680be4760802e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12444a46f5479caaf552c041bdfa20fa15a5d664318389e7cf482ba96338c98b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e42998014109b583afed4d55eda61c6875a85adf005a0b05a7fbeb087688314b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9798addac43af2fcf2bc7f46a9948bd43fd41bc8fdcd5d485202fc64a0ada61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e57c5f6f75103a41d227416b20b53c37f84e309551732bd9b253253d67cd51e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7baac69d70e7956012f256c4d58daee82ba51be4db7a1042c9189aeda38aa3e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `273f396f2684183fab266313630c76a95201e5f5006be6af4d01d1ad14e47f58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `827f88459f7d8102e595228d9021b4bf4b8c0dc91f793b2bd94587ffccd2a268`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f9d3e46e5eaff411d0c10c1292b5f25722cbb703d3accc65a832ce0461d724d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b884edce1e0bbaba8da5c23b0b977d5702f4f7cdebf73dd960c74ef20c9d331`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a4ab2b2ba2b83dd1aaa0a834aefd48edc66f400b0b2e684f8dcbd66c81572fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e42d7d017dcd599e24152af56a4ef85a417a983c9be02337b2c7d70a5fa68b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `740c3de9bc763bfd8cebe1647932f2beb3c76f67a6c62a7080e054185dc61eaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a516f157b66a129c02764ec7085313636a20cbaf98a6bd68a9a0cd4c6b93de54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c248279dcfa064c0607343076bf70db95afdc8bc2114f506f1d74a1ab8480e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e291d753d6350e27294eeaa201e151e295d4df4468423a87a4e2de3c8d22eae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81d67f4804cbc269442f4f28eeeb998fdf610db7a7158d6c52965d390a3c305b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `713050f7312f4ba0e7bc7834ffb99ce6087e2e8bcf8d1417747bf78de6ebc280`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e185137a794fe1cd442ddcaf74879c70fb31f4136d6ef1f948c81a7a98e35e00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ce998502bedd0bb2bdc43505cddd40ef6aaf34451262e0c56aac3b754ed1735`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `583f0ba1e9a64f5095064de00b2883dc900ec0b1d012930f2cb16621f13772a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aea573a75d5934cafb21f7e3add34759012ab91286122022ce8bf376c1ebae3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9fab3286d740452990471301dd72bdfc764d10cb91581426ebc24842bf26030`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ecacced97e198c671d5c26991f79da85c4cd696b30fbaeafd150bc7c43572d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02b59acf050d369b32ec9af0b6e4c026d60d3770f353b4787ebf622c226b7ad1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8dadb9a5ddab6ad0190a905f8b7a00bc3afc63031fb71ab0bb19f14f4d085cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6e6b95432dbcac67bfa9998b3bf32073cc31662290f03f6e84ee5cbc9b3f4b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e7253efaaf94a4a2b1c801819fbc48190cd374252d577cd3b38f43b427dda7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `162d4c35fe34e6492abc062f192d15b9964c0e5bae985c1bd59721576f2b1c86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c65d4a8cf9698aa07be663bc92a8a709451e3829fd416fe3f22e84764cf3f936`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d32372f101a43edadd1413d44de420169a48703932dccced8387bdedee1bdb43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd8221adc2ac55deec9922581e2f8381b90ef8c0cc00e07ac1c7ce6a69d57d71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14d791aa702bdada753fc0be4df5bd703768015334842548b67497d42ef19fc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2bc8781a70bf772731e73400282a04d9efcc8fe3e478558368e216b21125c8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `266b65fa2a9391f8523eebbae13b209080a6569dfa433320171f14bf49fd7aa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3df78455862920a21acc0c930b64504ae924d6cf6dcd0f4dcbdb61c25e58c249`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d543e87a11935b2cf110c0b178fef6ec35cb39a5f5af9f3093aa89d4a85bce68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `266ab1cabc8b3f90dd35ac64c40c81a31d5c9a41586f20f5b6eb088a33596cc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af26e786b8af83e912ed74f823d5a0af23c3854cbe5667efe883952737c97569`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `447b4a13660176ab55c8401b801e674090949b1a9056ef890275ac884c45732c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b4a721e25e8a189710cabdc5d9190b1490b1c6816b90b28dc2310b750652baa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c52a71bf6c254cb8d23ff03273d53b1052e27ac7931f0015a81e8b29281246f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88cba645b1aed278675b06e0ce1d7b3984f29b18e44381d9b0c22e33260ef006`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `350305f94fcc11648e3cdeb0fab7732065ca71828f72fd25bfcc394ec2e6830f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00669243dfbb989e7776bab603deb2e632b02da13b0cab6c6c7e70b55857ece6`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0ab21a6defb006bc3d3166d98a38943ddcf640aeadee9db65f6a66b3b96ab6f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a839597d328b6d861ccd0a65ea06752ef38837e9dab337175fc95cf4308bfd51`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e61876c9d1b92b74cc3a6195a933794deb065d96b13dbaa2a820ef8e6bf7788b`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87cb8198225cea0eaf7a2a823d226bed614776a42d2da96527df032bfed3968a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c36e93361e1169900da3a3f4e9509679045e86167915f4c76c14ddb4e146b6a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `211b148a1cf464aea679f6e69b9342be050d1d32adca6aa86eed2e08f454ca43`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4407b2359a65335e2fbeb8497c5fede5400a755b511844f1fc8b4660112a176`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5140ee002ae084e595cd40dcfed0466076e8f3d1537302322f17bdba94d8bc3a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `864d155537856dc83338917a59932f46724e31140626bf37eb2c8765ed0a9419`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60d3ea3231a76ce989de0178fa7ea6ece09ad24aae8f0af6c5e118d6b20e1e38`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6a86fa3e08f0125b41e2d0d3c6efc2e268def09a3e7200f26e6e1a6963b98cf`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `396e358d5d7bec57583a62f8b4a654ff5908097fd1af18c738089f5914be9896`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c000fd725f1f6616f8caaebd2db40925ab11b3ba2f7db730c3172dd8f8f796da`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9e7275d82c4a61544a8f140d0067286ae7195b4f43725e469dcff64bf715162`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `695870582f8267988ffe1522a998b1a5b40c8aa4eaa1467c24bd66917e6e064d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a79af6acf644894b9f4fb153528fd576d0d6f88943cbb1cc3cb45cd8d0efaf44`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e3edb8dbdaf594710ff5a775c3e3a0620829163a47385e0dfe0b7485d6eae0c3`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d0878ad5a048d1999bced743fcedc017e41b626aa16f2a1b06b4a561066b5a3`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f4739f73ae740639fe24c66321a6d86422d7056f1bbf9611111153a97b1a4b5`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46102443e4df074ba1c5b1d759381b1c8422a434772693bca57a700f8b6d0507`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `319414c14fdc0203f68b7294a41df6c346a2f529f5fead8b4ea869e9cb34468c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2269bb2b1b9a75569c8e5bdeed50f3ed809b96ae81bcaeb55639211ebf9343f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8afee1ce0293e206ddd9cfeafd30a7adac5a5ec66d514a417edd9c69a81b3f72`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30f7fa8242883dff4be1aff63812315da4167f0a115dab8a9745edc3390e2631`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `848620c9af88e1ff2aebf2c87b188c95dc295bfb363d7350cfb7b66082a3076e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3aabadcfd5e466daaeafa0110fb4a60afa042f75bf33f67c33a8b85999f17d69`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c1dc7e21e3473f5f2df2dddc8c87ca820ef0d0b8ffbeab581c6ea854b5cda7f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5bfaadc125cbffba96bb24068f095292d2338dc4478f28fe1f475eb72d014b2`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b55d0f203d7dfcaf3d6f9f42256707f5637ee7782f408ec38798f790c4e8330`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18150f0ea380ec832038aedfe9918bdaaf800e2ac53cc1b4d0f1c554a0383b59`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0677217b455055980d246cd1331fd99ac3f7ed85692c28cf70898ec14979f08`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3416f0916eb1597f82f29caa5ed8e196d7752dcd3fcb975aadf405e083d686e2`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a15744290e205961861eb28cc4bd6e0c160a417c62159b351a14fc9cd006b10d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `374572acb8443a927fd7440b49cfa3208eb9cb19a606f422585784f847d09409`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2f6626b05e415539bb35660500a38f909f954e6724342f855cbd8df77f4bda86`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6abccec64436853d9fb1dac3e13e4a0e7b101eb588f40b533c91ab5f490c4c4e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `706ca3bad456c3bec5a3db86438209ed9324ade4af88d1d1207458db53bf3249`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c2d7ea2f465a349ac317a35814862de9a6edebfa68bd9c8e58d8b952fa29ee13`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1f5965610534ac7b5ce04df3fab0e0556af3e489b0b16ca46fe275f901aebd71`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `775fad491bc49471599f98e3f1cf9448233e221b48dab5f894fd0cb44ede4f0b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `16180846d129f154abcd1bc29a5d654a5243c88464c4e9d7f9e760ec0de60ba6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9e63aa57c131d679bafad2c91ea6e1225bf646092a6c03c9ce33a74e758ed364`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9f2cd1348a16ca368f8ff47a679f2b38624071d6685e53501778b6fbb05615a7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7a29f9e9334419d6b7836ffd9b782150a9d00d8b584cc69f41a900cd1757a7da`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c39904d781cd81ed8e90537f4bae16710b900df514e879494e2f9d52e56a276c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1df26acfe2d5004818eab94cd20452530b7749ae34b2ecac304498daeb994138`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1b86be3a289572b7c96cf46ec0c8a056df10362fd43fb4f81573490e296f9dbc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6d5eb1010607b32db223624a6a365d1e0422deaa8bb26501dd4cc14e3691a156`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c41a845d7379ed6250dd4f2ca9a4b3b40b3292a1721d59eba2eb3e7a4dcfb34c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `25b4159ce4cc19d11db91fd07ae179d6b6b86a2fcfd105a4233c6a0c9cd0b987`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8cb0e36426f9a1f706fd1d54b71c8df6d3087531a3b7a67dc6d2138193710aba`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7719450fbe2a4af0944c5e1275ffbb942d3e9ee3599c8f2a2ecabecfb3d58811`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ac096abed44c9969982cd58b80cfc917f09af723a3a90d439b2581296b0139a8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ccb128b00601152f744dcbaf4835eb20401490a23facb439ff5d1be2afd0a166`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `0e24effd7d58009faae3c9108d7271b3080a026794c354f64c96ebfbc936aa7f`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `d47199c33dfe3ee3bb84ac71810b34cd2c203fe17351051cc9e2737bc7b5b837`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `dc9db7563ea8941499b6b83447b8003c258d86905a65ba27bdd06e9b95596f13`.

On 2026-11-26, a Codex reviewer who did not author the model checked the source correspondence and differential oracle. The model follows the sequential scan using the current edges at each lookup. The theorem proves edge containment and preservation of original covers. The exact-cover counterexample in FINDINGS.md remains outside the proved claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/dag/alg.go#L48-L63)

Pinned Go and Lean agreed on 1,590 boundary cases and 60,000 sampled cases on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The closed chain a to b to c loses the shortcut a to c and preserves both covers. A no-op mutant fails. [Reviewer program](../../../../difftest/internal/dag/review/main.go) · [Mutation fixtures](../../../../difftest/internal/dag/review/testdata/review_test.go)

```sh
make verify TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `01f91be34f6680dd82da360aa0b7c146bd8d302b39d6067de1797c8c15b9cb3c`.
