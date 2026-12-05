# Independent review of `sort.Float64Slice.Less`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The comparison and control check native evaluation order of bounds and the type-specific ordering, including signed integers, byte strings or NaN-first floats as applicable.

Evidence SHA-256: `dfdf8d3322bcc7ca704620fc09f269b86df8296623ffe21edf088decf6bdcd21`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Float64SliceLess.lean) · [Comparison](../../../difftest/sort/float64sliceless/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5cd3105625092c71f16adca969929c9b788c39fd36f163763e20bb02983d119b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8d67d7a5fc1b5765d409daf0645c923b918729e89e562f481dbbf9961901e42f`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6a98165663f95fa6f67fc725881078f7fa9e40c5a31e08986fda7b47b97ec15b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c1e162bd1e38aae892f212e67e27b530bba177ca92b6763070b133e7045f0c50`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `909e8a6ad5ac071d1dd4d25e9488e8d900fcc4db424eb76ec5364dcc5fbe8874`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f34916b18779127e4221ade69646c6a8d40dd390d40f184f902175c8f3b34aca`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ea35f5a497fc2fcc813675e95bd5bfeca1ab8855aa1e7a0948e45359e12dca0e`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `e739944c8b923fe3ba185f06753ab83f957400d1d55d0f7b320b557f7fc4c847`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `8b56c769ffaf619cef92e01b35917bd9ead0cfc40b579c92a60b326017df7bee`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c02e2655201ef5782b08ac0e1716ea3a006b3d8968dc8d8ff2b9757998ab33cc`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `72f0e371e601ee53915d265f87a5de90dd43fe6475879412bc746e27521b7bd2`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `3174e4dbb74ca4010359b01c630390b50411fc7be7f6296294f37314fc8143eb`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `fd92c8ba0fd95f2e15731220bab1779010300e96c7351d667537cc78a4d0482a`.

The first invalid index faults before the second index is evaluated. The control forced both indices invalid and rejected reversing the evaluation order. The pinned comparison checks the numeric relation and places NaNs before other values. Exact ordering of the observed encodings was checked by differential.

Pinned Go 1.27.0 and Lean agreed for 109 boundary cases and 60,000 samples across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03cafa1cfe8d1dc36cbb3df5b5976c6b1db453e1992ce69ee9dfda597c1d521c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c87341d2a3e37ddfc3cb878648abc75b0415878123b11f23bdb8f88f4fee32b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `818fc5ca877d40f9ff180dd3a73ed692577ef845656725a442b52596638de33e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab42b56deecfdbc05efd66e274e6b467f863241fcad283fda3d603cf414f9389`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63a294acc03e68a7d4b16e2d25b31f0bdc85050a2aeff999e207a84ffe2a07ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b1c3cf738316ed8e767c5390a026f79d61d09f401df9347889aa6bc314c1629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4370b77214bd348acf959fe809461b78c0ec1325282f5929cecb289e5800519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24ba37b15dac951f9f20fa2a4b2dc368cf470373b0f82eeed3ff6ac01a8d163e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66ec9ce49336503ec3edac0f6a15c8806d96f7d44914dc87496633e2bd7918e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47753808ec69eb2c763f4653c0da9eef082ab243297e5167961dda1306892212`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21322dc4aa73a57244dda79849a8a4ec22cf917ab7834822f7e466a4e09a275f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0db9253c07845d18309d6505caba0a93b62fffd895548edff7e1c0a972b7f8c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d97ee538af9d8ba56da1784b06111beed6980e3ea83971601f5e201f0da06958`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `403f390847a404bb184fc92c74e78a126e4dc2839b120bab5425859ec35c4e60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d7c35768da4af133435e64300516d08a27abf1741bdc5b8a24f3c06039a9676`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43faa474f305ceed79038257d2e832486934858dd94b56e6baab1cdc2b67c05c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05e295701b8720513e18e2445cf61cd753ddfb33532df9e7a94f07026ee217e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27d0b31316fcbe956aaa891bef205c56c48cd60b7ae9bfe81da346b5552e3272`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d0cdea00566a34a4382ee5f4fe16b9db185801483629206c6b69712906bdb83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3da01ebde776b03b4848688baf418d10701e81175710947b444e0a21779ecb1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fa673aa8ee8c5e077992d46a828b276258941ba5071705c96133a0936b40b3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10baea4ee0f32176611c11db5fe37755b23808204e8b63ac1a33cbaa6015d138`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c23a7f48bb47eeaac5bdc1fcf47b5fe88cc7342cfbe8f6f9321a040e8842bf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4b01d03585d538b9f43be9227708aaddda88f103e01826a9c93aea7e425773e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b34661bfdb6dbbe9c729b31efafcfd7a2aa64e959c1f45b7ff1ca90041bda1ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e06302c3c9fea6c8dd65e726545f1b5c4455190a0fd26a613ac26be36cf868b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd2baf3d922eb55c281ab65662ee770f94a9e0765a4765f58817a26e7ac0e40b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7dbb0f8c3c3a9384424a7baffcdc01a2a3480aff1f20d36edd9aed8156a3cc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7228a86300252aa7551f8a9391fcd54c22bb0dd6fb1a5ec2d55c55fd708dd25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee1e2f856b8e1c7975486c81dbf26ced5d6ee8bb85aa7d5ef0953ce858d6e1cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5209194d1de2a296324593e2eade45bcd665a2d8f7005230b02ec502708d4d1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ba194e68bda2936bd2d8ae93ac3362073c891c6d96694caa171a8499f2bb703`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee2054ec8dac00efab8bd8000dcaf43983b04d005dd21d186ddebdf4803ce76f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e6625c7a5317b4d05d90f0469e6c5516afaad671e929609d00fbdd2fe558a9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `652174d44ea171768969f99a44d6cc767d480ea4ef22aed7b529bd80e5952108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a715c9139757829e33095437937c39aa3c122cb31889f09a4071a46618fa33a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03b33b158fa99175ec21c566e21b00899b3c781775a81c212f5aedebbaf9e064`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edd7b63647a29b5efabc2b7c6d858c5e361f4120cf64555ec96df671f6c0711c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f687421e5e5e83d6eec5450c51b6f0e9dc69a0b0f3533ee1c5e055ff1adf889`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e5b83c60517dcdb7802c7436acbc1fafe435a9e02a46e9183476262bbfff9da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a91bbb6f468c208c84439faea10d398e1a6996106088757ff93a5a7b1e7cd910`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `178c2ff45e61131f9a4412e0cd97ecd282b99d4a02dc37852ea5f76f60bdcf3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3575ff7bf857ac6253fbc79103408c231c394a0455df7e8140e8f242e825dd16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1e93f31ea9a31ee93f56041ac79e868beb3ce36671e56aa4ae8ab5f7d68156e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a686c19de1ca9d3bdb99a5513f5738882b5e99723801b706f72a93b78cde8912`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63281dc416e6f9fa1f4243aa8884fc50d89b19dae82d6fa2e3ef24843a844729`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f750a0e0d661e26cc2ad8ce2f0a3a62fee4adf4fa55c2473075a4fc96f875cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a74292df4332e8ebea069b3ac2e77ff188445682fd57448bff4b988ab40aa4bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0705cf8e225b06eba1e0510826ebc808591d287810c296ba208e693c515197c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47d7600b037ac928231ab41b4085f16aa3bb88379ad8db1368c25e6041b9ae5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f33c847ac86a5e0071aab2996767e006f8b96acd53cc7e12f904f97b7e3e956b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c18e7f00ce2712959aca8a687fd29bc95a19280c83c8db52c286036551b8a7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63a7210ed8185ffa67c9274c00bd3bc940a9155eaa02f9d13ed6873d4f53f9cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `429f344e0f9929a7e9ed060330088bbf5147c5b0aa9b5aea076c1146049202d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59bc142e249b9288c5df3a7f8defaa30a83a83ba7519a2443440fb0af86565e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4601e93a497b2a226619afecc3f8b4cbfaf4945143159002aad4e589d15d6e4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edf6f2572871609af3047306957583973f27ff9147de3f67735bb76a10a4d55e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b51a257d2688c0f44f3ae43f86dd6557d613ce4afabc2103e3c8dadfbbf25d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bc4ca52e905e79b073c7152c2bc40ec71ee451e186dd8816cb203f740bd49b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `394d666ed2d0fa8ed96541577201fc432f4a75ac703a3105d31f97c643233fda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d5b5be463b5e0a7dd5ea4242db53b101aec9a87fad72de27d0f6a7b759a482e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a52577e7495a369b9704520710be6c28522424707e21beb0f67c04db477fac3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3db068be3f74e79c246aed2038094ca40d24caff4e2aedfc99603bc946f7331`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00c23651175a2616b3c46554aaa65c48fc30512e18eed59ec26725324c181482`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39a9bdab968a572f7075eeb1606268d221330bbb4287eeaefcdcb3ab43809fb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e858a94a7a496f4245dd9ad7c57427a09f1f4f735c002aa9575ec1ecb489fe71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2f597d65b3d21b77c6068b1d209923831fb8a01682a9b5021e42e6940c68fe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa7b36eecd42fd95342ae7bb7a51ba707a3ba8776f666620534098a8c80dd38e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07d59e0b11b35e00f12ec5c4720768147646eea909431107afdd996eb09bf0ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23b58c87b707b4f82167524a3cd660ca8530dba5bbb3de7ad866851105753fb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fc3feff73c1ce07b0aa93044b99d9fc91e22e457e6b30f52158ead6edb1cc93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fb666b4f7c73dfb0f5bdff044adffe1defe279b7f23c4368d3fef2a5e930e18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `939fd95d9cc050f7f583c411aa9f40894664aab53972a32c25f332c56bae96f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `325b77272885b6d09e072d512e74195f8fbc87022f7ba5791bae0e25c50ebfb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5036b4412815153cd5c8fccebb0fb5543c459dcb66e915931fbd425d7a2f1cf`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5775926ec1616fa8661fe6c42e3241430bda9a1c9bbc50e93efe49442093e492`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7840319f54f17eed2d959a4241d8c449c7284a5531375b96fff1d937380e961e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64d51b5fb66938b340209133dcde1ec6bb0092b4c7b461096871485626569f82`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2eefefb76faa1ea8ef9692015d0905b6bf9b0f3f9053985d57ce211c1ac81863`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94775960e5fd4ba9f5760d5f9c14b0cdd01de90fd09ad472cd51370f5f9dd6ad`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1dfad3d2d5a0c30e502dd4f896b5db7255cca6c5334c8bdbb28100a7b3a5f57`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0187d6d124d11d00af2ea2fdccd6614376be94abfe571cad82ad9e1f55544a6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9500f10293a55495e94a738ddb364dd9b52fb4a644508ecf905a6b44b3b4a8af`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `280a18417de00eb7d8c56aefe5ad26c9619cb9d3317b00a3967faa90529c21b0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70dcacda945e6e066a943c21fc827426b7c4dfe2234c1524e379e064e5fb336d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89bb344e3022bdea6b8ebefd7061204ec53525e463f06d9edab87f4b9213acd3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2da1d09755cd7b5f0cef22d6c88ca244d6fc29ffe8bfca5adb8737a9aceaf27a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7fbdd2cdaefb7d2863ee4bc7543e95cfdc4f66d072e2900eb45838191eabd931`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `961af25bd296f8ae5ad42cb837bb8412d3910c60484c7eed868a480a88a9b4b9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d242d0eedff49d8cfe8363efe2798335ea209e4fc1158c63aaf772f7f0d73816`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79d7da0cab15470844c7b37d03cf902ded2e2061a5a720290470db199cb1c7f6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `abee99c8acae3a94ab3316e2704f7fef285d4a3761d80080af6ee160bd5c1cc8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b1954bd459bcebc257e9f9f249a2601ef3e06dcb43f5f688c217a9c7b4ae2c9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e4f6c8d642a5115de376d42213d043086bd3ad26024f41703adfb8c696bb7bb0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e810dac89d1b502aeb5140d7bf9abb79f4287b2c09c45398416c122bfe6a543b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a772e6730a70efa0d52e8864d6defa3c7042b625bd53b8a31488c95d9e41ac0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ecd7e94a0fa5c14f2b1c076a40f805297110a4a4e93129d6576dbcf1ce73d4db`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `01d985f2ce0dc24fc0ae809d2760cac7337b43769a13169d9302cd97b888b2cf`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd8b18f12daca2cc16213fa62322065bfd0ab4f901357d23e7ebd5abe649064c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e164476fab7c31913e27cd321cce958397043e89ee1b90a6c491d32477629660`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `853957a0aa5751c5498b3222b6cc49c3e90ad2a85f5a3ebdb2121474aba6ba41`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f9e6c07b1cace0b10d8283d8e8c2f3d25da44abdbf0beaee733770ce989d8ef`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46feaef0c1692bbab9349d027c9531099e67bacec4afa1f37880ce438674dd6c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54454bfb28eb27b98eab6e8d3fad8440888ecb7ab173ec6427e7f51aba6661f7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a5be96086b3966efef03c1945145ebc80377b04c3a31a50ff9b72e02647e006`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4785f702f2d601f1d426b9ec84ab1998f079e4d98ad641608cf8e31f98c34c73`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f77e8583416dd3af3f1206e90cec081d11a093fceb8f4e2c5597b4c8a9b3b7d0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f88f5c4f82851910d8467c12c2bab54223f9e2db8c4b2ed0140806284f5900ac`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf4df87b49a90f6d9ca3ebf8f6ea85b3f33045772098addc0c47f49b95b7a1bc`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70a5e6ddf718caa53691c6fd909e1948f8f79a61dd6efec7fd5ccb5badf491c2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c13757fc6765aed4878cd0cc803e26490e834e3f203ca630d9c28bb8dda4682`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `254a0db3aa75adbc5e7788166f6091b9f84a04ed184b0ccc5d1a1e6eecfe6f87`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `100b070af25bf07e28461da25ff061ed27022577e5de0a96647097ce4d3b9f7a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da6e0e92d3e785e76a04dcd29e2644e82a32b946a5b5a52b0f9971c09e6a899e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46dff9601aabc50e88e74475d479e1ec386e362aafe472f4237cce782853ed41`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09558b28386fa98c790ebde214d4263f8d7e9cf2c8f17d804be607b2b058f614`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4e8f956249568d850b9ba9c2db87ddad9639952f52c8a1bec24749f1fe195888`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c05f70f994c34e77a68d303d3c2a8f8294398d1627f5e62fedb972811f00ee9c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69fb713353192e60f49b65311a4608a8a73c5a79df638b9b72e89629c7db1505`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f3c27955a9668d75d0deb2cc557938519409ca6825e6d70ce8104f7a1cb604d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `61f8b78aadd33ae20dd8d40a0352fe526d171f0427f212805f3d348e00c1843c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac7f922ef0e5c3062b56691fa502dd63ac282e568acb72a97e4a82449b0b3bdd`.

The pinned comparator uses ordinary strict comparison and orders a NaN before a non-NaN. It treats two NaNs as equivalent for ordering, and neither signed zero precedes the other. Lean models this formula through its Float primitives and proves the returned Boolean or first invalid index. Cross-runtime behavior of those primitives is covered by the Go comparison over raw bit patterns. The proof abstracts the runtime panic object, while the driver checks the recovered bounds panic text. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/sort.go#L138-L150) · [Lean model](../../../lean/GoLean/Sort/Float64SliceLess.lean) · [Differential comparison](../../../difftest/sort/float64sliceless/check.go)

Go 1.27.0 and Lean agreed on 109 boundaries and 60,000 samples on darwin/arm64, with seeds 17, 2718 and 65537. The boundaries include all ordered pairs from ten special values, including both zeros, signed subnormals and quiet and signaling NaNs. Go passed all six independent fixtures. Omitting NaN handling, ordering one NaN strictly before another, accepting equal zeros, and checking the second index first each failed one fixture. [Reviewer control](controls/Float64Slice/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/Float64Slice/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 109 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/Float64SliceLess.lean) · [Comparison](../../../difftest/sort/float64sliceless/check.go) · [Control](../../../coverage/packages/sort/controls/Float64Slice/main.go)

Previous evidence SHA-256 `400499eeef510a6f03c9910cd27f70deb33e249ccc4cd386f2178522e0466f00`.

Previous evidence digest `e881a2cbeda6212fa508016a9c9d112478cfa4eae6808c8c0b2d41a0333ba0f0`.
