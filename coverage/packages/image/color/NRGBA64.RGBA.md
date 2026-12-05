# Independent review of `image/color.NRGBA64.RGBA`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The controls distinguish channel order, opacity and exact integer premultiplication from the relevant alternate behavior for this declaration.

Evidence SHA-256: `03f35ccc49f54ccd629e497a8312e306c8af7254a16fdcff0d2da44da00a0380`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `80d6a9bf270f8f66839ffe0fcbc1bd67e75252f2cd0a50e980d836db5f48115f`.


## Current independent review

The source multiplies the widened RGB channels by alpha and divides by 65535, with alpha passed through unchanged. The theorem eliminates uint32 wraparound using the product bound for two uint16 values. The uint64 oracle matched 10,000 boundary tuples and 60,000 sampled tuples. Dividing by 65536 failed three of five control tuples.

The differential and registered control replay passed on Go 1.27.0 darwin/arm64 against the pinned compiled Lean executable. Sampled tuples used 20,000 cases each from seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Image/Color/NRGBA64.lean) · [Comparison](../../../../difftest/image/color/nrgba64-rgba/check.go) · [Reviewer control](controls/RGBAConversions/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected using blue in place of alpha in the red product.

[Model](../../../../lean/GoLean/Image/Color/NRGBA64.lean) · [Comparison](../../../../difftest/image/color/nrgba64-rgba/check.go)

Previous evidence SHA-256: `de4bbde187b7db94b1108839c5527a50d07ade89a69bf554605323abb337213e`

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `fcf22299a8de6670e49698e6694a10c0d2d963ca1f2cd20f3ab3111b5b131c1b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c436729212f199d42a87f81226733e49830e3cd68509414c1652c563eab54eea`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `271a222e10051e8ee0b428cee0ba4d78c24d2bf2dc1f3a316bfeecf3508e0c67`.

## Independent review, 2026-11-28

Go widens channel and alpha before multiplication, and the product of two uint16 values fits uint32. Lean follows the multiplication and floor division by 65535 and widens alpha unchanged. The comparison covers 10,000 boundary tuples and 60,000 samples. Using divisor 65536 failed three of five controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `9dc44e5af7206f7613f266649c0f0a3981b7f4a5436efabd8899fcf1ff340d77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0871aeca62f01aa76b062f837897aacc0ce8d0f7f8930d60bff2fd512922bcde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a31e512202f567dc4385acb084e42d37d62db250f57614d59f661ad673abd5cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6956021139cfa830ff04806929669e04e4e2c5e4f926cab0bd9b7a290f3636e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aa43f6134a0af40c457bce54ba34976a1736af8d070d6188a99f05c85af7d4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d21dc4e99c0ad363d521a33f35a10ba6175195acc485c6fc30b98e6cb7debff9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa432de86cecd08ac79a68687507982447562eb8a63d36f4aea79e672a049623`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4cb8d8a1367b129717f7836aaefc307acea474e019a5d477b9ff7633bdfb780`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c5415ed7ffe2f39be1cd922ebc994ed2b14634999533ce376ccc0e396f7cb88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d82313e50545fdb74668ae20017d088d9536bbb67e2b6ef6c2c251fa1265bf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4404d16c64ae44598a509e44c6875fbdee890080608185a2d8fc7b491f02c7e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aad72d92710a84b482e2ccb00ad3dcc4fc2603ed17d31d2bf4c51a2f569059f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebdcb2870f47b0b2d42a419579d8992de6f85404006c2eef4bc2db6667c30b7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23f5f51033d9bfd3d5ecee1b89765e5607b2bc022131edb0d1d8c2b74c13ff1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2385e10eba3e14099ffb9d57cb269d8bf8a79a6717ea00ecb314565a4f6f4be6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04bfbc39e8a154466af67aec486594055ec4efee0e4eee423bb5f86665d746a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5a5d6e2454fe0ba804764b7ac56cedd8e83baf009239833fd45311d1f6afe47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9054accb0f2ddf1a87ff4b11657c3056a611e43ea2e8bbe05146c4bd8a33e69a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7666420fae4ee22fa3ccf75d6860be9ed9310079fe31e69781985383cdc18a9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fff5c24b4f4d46f5eb9612cd7048073cba080f3f6732c9005351f14cd773f3c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10210e6ddaff1ce040a26cb5b027b26370f98d8130a627ad62cd1543196fe90b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db299d8afde44a526808c70434dd07d0343f0030e7f9f76a5a4022fd0ca1fd62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0085fe2ef0a41c2aa20633475bf2522472906916181d21a9b3b71dd9c98049c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62cef6d80eb35c018b011e2575a7b2735e3b6f656bc2b08795c2ed2a103f02c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a91126ce24908cdc858c7eea6620e7bcf4e15ac71183ff44544e70a8191d6f8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62ea796c5cffa76d8e9f9de4f60a1502200e57479f933bac9ebc32ddecaa9855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be79001a66d6b2408bf92bcdd0b0e2f07013662c4027cf3944e10aacf55a9197`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42a9c08e94857ddaa38e63146d70f85c78ad646e9deef8929f6272dc3850b90d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8b89b2602ea34e7c92c0c3edff5e945c1febe8a1ab6f4f35ef824f20cbdb5a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `315e83647fed4883a5c5010ea207bea18264e52badf8d3b57b15ed91a5b63762`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad42e3ae73b4774e13a08cfd2791588b76abf6c3150a1e1027c67c2962cf7f0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `965d2139765eb17c70c6d9f0040f13e172a745a6f580b5467dc7f5819e6161f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74700be440fcc266fed869fc2d3023f4f02c14c2eb41fbed44b31c53221c4045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dc979b696d1764dbea8dcb6e5cc3fe989a1caca5a4ebef27964a8af70ee2d34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6575439d467b85fd2b5d52b20d8370cb95b779d8442a9536d5748d68346806c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23be4ffbca70d94c2b30f6380922b5ac664ed126ce380434099be89611ec4548`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14d45be2b589982211b321a95f6e2af161724ad5bb2b5f0d4e6a739efe6881e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b19d2dfefb812f10f7d722bc505d222677083d6785a09124ff738f5c47c83a67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a2fbe479b6d5939ccf5939e3182791a515ae97962f736cc3dd792943e9a94e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07cdc2cd68ebaa22241267ffc62f21880b1ba518721aa5e1bc4b918e594e3620`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee657526bd50c964dc2ee104159bae16a1203bac061c161b61e6e3750383dfd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51cd2160bd405cb595c8cec8d4f24c9537e1f7a21b6d9d123ceccd453b8c1ac3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4550d6110ae897a2cfc934747d98d6c3486c5954821e9c050758ec796e67935c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c784f22a05f0b8ed9e2f76619aa56dc57d181fa0857f9fc4f55e8c3587e6c31f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00ecb67ef416da308df30df51d08bd6339f1a1c2ca769f465cd7398557a7d726`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfdf5e5dc80a490d575ea5253a0d2539134aad24ff3a7adb0bb97151aa759bd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42a1a1d488178894927d7519f1bcbc72ca8030d12413d07e5319e45659014ea5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ff7c53f061871b6e50c69d56155d5b4692db35ce7fcd75df43611233fb3fea7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `798ebbcf42e28110acd0a8cf0775075d3c3495b210fddd450e4464d722efe9f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66bfae995a06f2ac2ed6dc0e4da836e4f025b18f51294a2051bd1c46796e2cc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf27b6a4cea43853b0703cd1ab61a0c53d59a2a762cd62068f3d71a56f790aa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77285b2f41a43aa9ec2c59dfbc7729b8966861032a0464e3adc298f5c655869a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4391127ea666e8f6f44c72c949f997fdbb0b5ee8e60fe9de752eda0bedaf3a5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75fb2b16db6c19b4254bff0f852b5d1d05f814e1f95c42c37b8d6476d7b6c6b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8ab1c134192150500b3ea5318447f87642e8e360314d51e7fe207a0b6dffb33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88ae812406d28e93e8e7275f6b7ddb07d84faf3a6018c00f36fb1c8243702ae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d694abdf48cf8b55ae479de5d644849dfb1537b9e19844aea8cc1309657e6d5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97056ea86a9e30a9468d43fe9e234cb3955893c6c8883559d0ff76f2cb537f15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc04e1140aa5a6ccf226b36afbc457fbe21b53edf176c59fafee070104802e8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b1e30909a246012396fb6fd61170574570e2df62bbd7f808603bb932e1dc535`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `926156b2805e8e36414f18e9bd304d8d25930cebfa43132a88d5e58b0ef57c76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a021e3d229170f64078056c7dfbcbfcb14ad8d3478e61d27bd6a854ba47f6c18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bbb492ccf991a5fe882f9da58a8f84d55f3d10dd539ef1a15efce4f542f37e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad54c0913ba26be8401456baf9168a720835646b04f8e74d5f1fb741783a4865`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eed14778e9a115879d98555ce9edbfc88b09b0e2ea9b11a56c2c56bb09237c21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13c45cd9abde26862edacd5555cead28c34df86d1c68529512ae4a3efedf63db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `158c652a785695c730a4e8e8a76bc9c228fa26d847f0037ede6c56726f9da207`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc0ea3e73f7843377b5d28807e8e0638daf4a0749edacb742dec99e7b1fcf19e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1f4a3ca82b62f202d38f86c34c99cb5c060dffe9ccc51060122014a06060ed5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a2085ba30ae5793516d6109c6904dbc6b97cc52ffa8e6ac72cf9a6714139fd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eed3ac0334fb28d578964f7a287aecc2da521eda6d343e0fad460d6ca1a25ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8d36b994c07299e3f6c20defc078fb017e54c4d5029e8780cdd960c9c28840f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bebd01fb485f693b497f355224cc958bf0c19ac989e66fba93ada939dedda1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9817694fceb84901309af9f8225f948772223cb4c7830cb601a34ba0153cd0c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82ab7af572eed6b066f13e6a119694c04bdaab15f0c11fd828522c4ed2d7c9e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13dafa1445efc94ae2acba742703cfee54c15b67abb115eabc6056a4d4041a6c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d10055de58a42c7959860138f01122b482ee6ec498b79529732bbfa1c737b4a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b402aaa1691c46adb46d42f943a244a92ccc9d3607177c77a110e31267d119cc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `080c64dcfe7076c73c8d8ed0ef813ec677a5193088e17ba364e552eca1d51cbd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c99d5943d632c1a9cc93e9ea5de59336240f4121c78fe9ad9ccc1f5218bf62c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f9eea1615bc4bd142aab2e38767c79796f7b99e5ed47f8ceaa2b33b580f777a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `300ad3a498de9ab5ff56457cb2ad04edc37cb59e0d7dfc21f6244cbfb6674943`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68e10d75f721d1c7fba79d312b3c4b883f1eac49d992d5068bdf6a493d9bce16`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f762067787adc77776686fed088423895426cf971618be8065fd20e5af4873cc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `975b0accc77a59849617762b4254e92b48f9e6a8a8ac0c37cdbb87721414cef1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e3d65b1f02cc5e8e20cc84d01ee426d39695864284c3777085e994d4ec75f7d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06712a4f4a228d0aa528cc4485784d24ea8ebd6b95735f237b490850308f6356`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c646cf7e51a2c670e882932d147e75e2f870e39399c0a73a9d6689d00c498d1b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0f0fd45774a987c870825f80ed568cec4e165138c9efc37871d2ab87eb83a7d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d126b39e0544bb79d91dde4cf5bff1c9b653c29af30432fab87691975399c832`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12be61ecc3c6073a98af99305af2ff46a3e1c10bc9c4e91d885631487227595c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eee4d6556c7ad283f4aee5e342746a21ef0c79e88426d3bdbea1082501f09673`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62bc28afbc8d378301e222aa75a92ca82dcde252ad708a9ef69c5f3cf6b5979d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6bc5eaf3158d5bd8ec0bee93c3079ce567d422a7b3156c5a0f651a737dc1fb4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e284ad7a252c559e8ef116cbb4a7c95df960eb21d804c21e159e93a26753194`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9af1e12296536a2a85df00155e838d33a7976c9476ae42da209986c7e56a730b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad8e858cc41933f2f62feddd7ccb3f9e9be1709726e46c3b0b257849d5be00c5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0514685b3f92e2a200c3d72f3a112f23ef34d1d072d6b1e9c90d6248ef6f989b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4bfe44fb95f4ceb3aededa91e2a15b1fada807e709338f33fbf86affb06aa5ac`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be5ac43c8d29367d5e169e95fb53d13228bee0f72634dbd453ba6dbd9c057419`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c3f4430da71a3921b82669078e4aea52b1ea761cb5fa760c4a7748976a9bf4d6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `85f26f2b2abde59751163ac53b6662bae94b53de946dca9b00a35d4fc745cb55`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9866d7fc7680a508e98b4870dc642ee53125eef7591d5d22fa68ccb4268d5f05`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `77f0e4af7449ca9e256f169fa722da8e35361c0e155a756f63190518a0338968`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c34d27cef08327730d60fc7bfb61a8de27f2d45f693aefa2d4a2a026d4816ac0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6bfe15aa7f7a5a7d55a293c99a5d3a5a886542ba5ec136b7e91dc22e3cd98d7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b89f8ddfdb4d27f63526f41dc3bee13ec151ef5d6790d9cfe6505e4f4a0a4607`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aed70a5f32ce1ea52fd2e7884c3cd3fea33c9582c91bc1456fcd1f8415bcefab`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f71d9fe7dfb42420597e595869aacc97b5137f7b1ff6aac36adf6602fa88c8b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7447928004e95c47499b2a6f832a856079d967d931ae2c65e094ed35c1d7e0f9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `997ae1c2020c56f8071d2db5e637cdbc608e0dcc645d02e22ec9fef3cbc3a2e9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7844eda57b34b3d47b445ffa18c296abed57fd34ce0748882a09936a2daf7188`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc3cbf3c30224a135d9154c3b52beda5672bed85493405841f242e02aa470036`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed18a66d352880c5814a02845e27524f0b7e9308136d864631a940db3edd33d2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cdc598b97845522bfc04d66fc79921dc6615a9a5663f621f427c34487c3db111`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2440342a8e4a8a0ab303d8145574d4dcc36aa94af0686aa1c32c986f69b82267`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ddde811ca1e2387fde870daccdfe9fa7a345374376a44a1cf4aa0df9701fbaa7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49503ba51967b52feab2749e2b79aa2d131e6224c83528b322eabccaf7023f07`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d875c4c9e989775d8f18aba7bee2294e4e5b02a2dca31bc6517e7a863112331f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `76e46c07b082ff9f692667d34553f61553d354820743ea749119159b47ad9ab1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c81f9c3351c00b50a1e4e351b0a0e4f236cdc4287a9810932b6f3dc46c190fea`.

Go widens each channel to uint32, multiplies RGB by the alpha word and divides by 65535 with truncation. The Lean theorem proves each product fits in 32 bits and gives the exact natural-number quotient, with the alpha field unchanged. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L84-L96)

The registered comparison passed 10,000 boundary tuples from the Cartesian product of ten word values and 60,000 uniform four-word samples with seeds 17, 2718, and 65537. The Go oracle uses widened uint64 products. Verified on Go 1.27.0, darwin/arm64. Run `go run difftest/image/color/nrgba64-rgba/check.go` from the repository root after building the registered Lean driver.

The control passed five fixtures. Dividing by 65536 failed three, including red 65535 at alpha 1, which must produce red 1. Run `go run coverage/packages/image/color/controls/RGBAConversions/main.go`. [Reviewer control](controls/RGBAConversions/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `9d9c338e5fb4a4b68a60368d4d718d4a7c810f9760ce1362f2968b085ba54998`.
