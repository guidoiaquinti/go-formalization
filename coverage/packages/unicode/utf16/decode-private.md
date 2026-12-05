# Independent review of `unicode/utf16.decode`

**Verdict: FAITHFUL**

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 120 boundary cases and 60,000 samples using seeds 17, 2718, and 65537. The registered independent control passed and rejected the altered outcome described below. Checked the pinned branch behavior against the registered Lean theorem.

[Model](../../../../lean/GoLean/Unicode/Utf16/DecodeAppend.lean) · [Comparison](../../../../difftest/unicode/utf16/decode-append/check.go)

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `2c57db770f4ab5419bf4125d7bd5399779f9c3ffef9cb7dbcf7f59738d40b656`

## Current revalidation

The proof preserves the caller prefix before decoded output. The private overlay and discard-prefix control directly exercise that behavior. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 120 boundary cases and 60,000 scenarios using seeds 17, 2718, and 65537. The reviewer control passed.

Previous fingerprint `f65f4591b58f93f24b3e0721e1918851338c62f1cf7cdbe24d08362b832e0947`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48d3d2e932b6a4c548d547da292688911896bd539ccdc7bdd8e8ad60c5886940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `899c8837ea301c9573995f25aa344ebcc8321e51c1a59d80000673827f003c90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04915008f037898fafee02812bb9d2ba17deeb249d9d3d29fd4692286d4d6b30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d390891d7ac7c3673375a277e204ef9ba9bd00e7adb6874283920399f73a19b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c9f5fd0259c87500e76f0f3019b3073126c31671141907d07f9d9fb7ce20280`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3705eb327e46977607d68382d4cb89d4b78046adcd9fd133542b08f146054560`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `445a2148512df3020bf672ca81359d71f2c8c1a31f2f96bc24d1def84fb1a9b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `580837c63c714822d87a4989e1b473fdd74c87440c8fafa4c1cebf5f6d5e8920`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ba9de1a902e74290bb62b42411a65fb0e1284c05a4dbeb15417e1aad73de1ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04cb3ff5fed2d5b846e4a9eaec2c6a41b34c9ba2fb673d1e455325e24299e76e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6483d736bd62b520eb724a278a554711c28c674afa2f376f4a0104a60699333b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed62f28468eb2fadd4444783a5ec05f2022097a3272f0beff5d1d541ed20bc37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf44bd5d9fa923458d2613a1e33f0f5916e3df8d324975c7775fc71aa89285e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50a73b573d75177fc44777daaee2e40f24765ec915d618a5ce72fa0a0e5ab81e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21c800abf1f4bc91a9826c1e3b1348ae7df7a623e7f28380f8578fcb66ddf379`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68f1c61c08980d2e926824772328306f3e0a4b3a90b8d7de3cbcda512b0a1548`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e638455d746c1415821cfe551df374bd109c2fe8d9676e37c372b9e0f266e705`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05917bd0404cdef5fcd8d2347d95f73b188c4e6866baf48f12642156ae6b5e51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f5b1f3f976cdf631a1c2e771bf637ecd46abbae4d1f4dbdb538df6279df97c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `992d46f759d7cdb119be5fea1f6c15d0e3eb54fe14f054abe2ba0243e2689fed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da855dd6401e64ae4af8279619b88a8a903d919ff8130143a82605dba64adcd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99404af4723ca0183ea90df7879dfa9facd91546e0dbe33e55ca722bdc8a46fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5f137d597b3bc1fe8c7ae01d284699306221f86e756f0c766eefb83d4662770`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d771a846d1a07cf91a682887fa8220ac2961f7e8d0236be3330bdf66b3354fba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8b94f992f08eb8198bfc6341ec75d0eedcd3ab7d36c033176f0c019c5c13477`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95e3fd6651b0eff51b62a39faa37f3a772c0a444e82c97aa6d69664787dcf994`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `483037ff935a9fa413381473caf2baae457fc634765794b66d36161a8498ae41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6b8e32ec0ad3ccc485eb7b054a80d587abce59f2f29c205e419d20597d0703a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceae0bef9f36335c35f53aca4e1f83138f645fce9843fd8ca6c53eed1f5d2ac3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa53a6be85f3d393d71127abb8c06256ea7fca904ff4ec29f53d437bad97415f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddaab02cfc50be3929a10564dabb6a1d54c3bab590f787ec3cd3b8421de26d37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a8dae742b7850915b79376538a9c1b59cf2dd98675a7ea8c08103fd48b675a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86f2e8eed9de571f73ca1eaef3323003b7406a665d9236eb1ca637662daf08d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `036192753f0315a8169402740ec69c9450d454fbd6669df6737cf21ec69da87a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bc5ecc25d4f6723e52b925a0d19e1717f42b225014bfdcd94cc209043a980ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8f4525b31a5aa1e163eb732c698f5aaf67ea51d62340a0bc5880779c4d60e6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6e034bc30b634962261d6bfb1b1940c237b425d76fbb946f7c290da26d3e797`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20c9b120deb734f95916fed41bcbacde083ea65ba6061028429ec3e8e334d614`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8f3f3ea93381ef008e690ff252323a1f49976c9c86b6a50bc817bd779763393`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa95c51fa605c8ef2b685961f907ea5d6d8c57a7c4b41f50253bd5c10a86f88a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e134ec24e09338c346eec586587737f60de7f2a6e832ae939540ec264fbcd5fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5afc391101b90b1839f7447ede65764bd51d6f535f798001c5cc32980ed301c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fc5c78113539ffb5b02ca8eeac0a096968287b5f1455ff751f45f5c5a063e20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc1705459f87bc2e8bed7fae52389e5ad630de8b88a4a02ff212e5e74202c667`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9810e6d524fac67b3b37a826cca6ad0276d3f0cba20145f0f07e301b8beeca41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd3545a4ee3aa788387179a3d90ef3d0a74083179db5435c8c88dbf3f61bbbea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b041f3e7188ea382467983b13b3c4f26d9a7761dbd6195fefc4ba7b9d1bd67a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a4ed07746c759ec2ed33914c2ea4bc550429d4a175a80c8b341e89bed6d1cc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61c962b4049fce403afb728ea02c3168f47a487619871ba59e9b64e358db19f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `186086f8176f98bfd356f132066c21010d1ce630b9b83f32a6f37596719b47d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9518a3ce291749c0772e5599302e229c4d78290d7ad93012864e10023c3f97c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6761b857b27193f55f4213165490bf2f92bae7dbf0e27644d416ba356d95397e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53ac61957578271cdedebd7ab5fe88ef96f65753c986b3e2cdc343a78f1a2111`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8540611a1940e9deed1467a9731c38a13cb18a9865f1808136941af64cf39bc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50931596b3f6c48530818d093e01ad46d874cc8f3bb28c0a10e281ef07c81920`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `112d9d65d5fe7bf5e6b8d73e60054ef3f8e538452fa09112a906c01660d63ee4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ba561c13d2a89684a5c0363e3ba41d1a936611da7f16424f4f6307f4bacd66b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f7128ae5991ea8e6240cc78ed45e6a8843e28b38ae41bbdaabedc195642132e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b51d0855c2cf0797464010b8788dc0dd40f3f22fa87bb848e3aad199870a02ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `727b05ffe7ee797dc7f50f866a4517ad786ca5c10e0786125a2d4015da48cfc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da3eac63a3da4c9cb0fff2cac7cd2482917598d652ab91ff33368ebb8d610768`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67761a5846d676793ae7df086d676e41b14a9fd6703d98f569ab5db016601f0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3bc7f58bfea65b27625bf15122b18227ffda18d1da6e1d964e05885c685c58b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3738401c9a6745abf7eca3a6541ea66a0210cf4536b643969c8e58ee1b49ce75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ccedf96eb3991495441744bec628b162f1bf4425cdc7a182aa6839e82255006`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89ba7fe735be00b4472515488451b3184d361bcc2adc40f884b16b085fb41946`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e9786abcecea83dbc2d13692d292bd2ee801cd01569769efb2c7748d6fdf81e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e19c9b4707df7d1452e09476d739ebed7c0c6c955db1448f1c69ba4d27aa94a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11f7f4b4deb3a1a3b57d9c375973c4e2c623766048921bf75259062f7a22c030`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4acef5f4dac4f35589fc8049c89acbd28af169f0d201b762e6dee110a9f6e3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7f42a66a76e560af009196f388d2ff6f9c77e9a1d348d302c06ec7d92a2b943`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0744753cded86e2b0568d3fabe705ea65ec088e9ee1bfebc96eeacc9eac3e555`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9571bc25985830f68bc594358c2e8776112be149bc82bc85b94a808b779ec2a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2ea418d3b0a120f453125201612e8632749f12a396f49db59526f66a6afc9f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97584d149d69c6789270d88b977102fb61de946cd9610e6a23dbb38ca778a94d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `336753cd1593ece1c6e379a22d59d0a5ed21f81b3f993a8ebe8d113e9c656da2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f6d131e35f10faf6b3809e10cbb9a22780990695b041fc32157e2632b28efce`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df423abb77610be5c968ef2f0a26e24d5f120fd6b86015e0bc2fb8d49fce45db`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88446421ac05e7e84ccb99053565f99c9185af3c1b47eeb6d22e4aeb6335fda7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15f8516a78ba533f236153bbbc1554a710436a696cd90c69e37fa7d52684bf85`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e35fa683c5446b8161b5ca1d22c41f4e2fdf629806226533a14bb1050287fef`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c1b03ea97b3d0629a143453d85d30129f2614c59cda846d6868129389d5532e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ba6034ea1ec4d57932c0668f2cf4cc4aaac758fc05534012d352cf55164c3e5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `198f50926eefa8707e316e87df33630e9c328266021956a1150d47581d6eed36`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b6c6524637ed164cf152dbcab5549615613c7b1c28782b95d6ae1a46b4577cb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc4817339e058ac87d7f5214a9167791a3c97dbe22fa71594889c68696d74dbb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4a516362d3ae61ffa72d5daca1d226602fe998181ba277ae053295d429720ad8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `61b04c15d0012ea57352f4a7365b8a1c574ed2dd9ae1cc7077fa8dca8569bc2d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a5b5262f28bcb96ce1f2ae101a570a01607cb94660f63e0981733fe40d2a9f6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae3da5cdcd743dbaa2764a70bea1d24fa5384ddd15251a58bfd8dd50bf739993`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ffd1ad499ec1bf0fa82eecfdbe1480f518ea2b5b6f34ad37f1eca3a9d0105490`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18ca72c74be420e604c3af34caf3c83a6f0b91c90f6e469c0ccac10c3ebc8357`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46bedb0e647b6eed48a0525792b2f68ff5cfc50db5e44daf6e70ccfd026e849a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c53aacdf122663f850bf0093281ca506a379eb8fc975ecc008e5a2473913c8c2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `efc329abd7ae7c96e6e9dabc6e9bb66c7ff17d7fd0b225abbaa26ddf9b8b830d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6c4140f75e3bac7a8f38b6f82c9821e1297cfa0863437ab052728855a50d3e0`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `116b9d595189bcf196b044d76ec498dc9a734a2c96fa66b0b237b0377ccb67fa`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4f2674a69b975a9eb0cddabf988be9bea5f48c4b1a19d80a339a83757108eff7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1f15cc51f4c2fa9fd947024fd16100661993226919712ef63f9576a8a0baf6c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc1577ee6472a72e977008fc5d10bbeecbbced0f62281db0573c2a4bd97186ee`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cbb9659e49949b6f9eaa03a06d1a5990d35bcf62f1362d1f8e45d7698ae80a9b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0bc7d1ca8e58e1ab72b0120422703e4e602a565cf5012b277ad50ea38080489b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `242585be895a588b382bb9b010e9dbf89dddf0a8111951c8718154ca7b185d29`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `13db3d3670a8729cc1ff78b0924086f6d30fe9347105570d67b962b9fb48157b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb0dc3f40950aeade27c7a8b97818a61d34c9d8676c42fae304270f9a1add764`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21fee827971ae6fbc40e1b8084610d86c12b66bc87aa7c4d6020ab6e59c5339a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f97750adfb83d523524d0f05bd7bd537d049854e75ae8b04ebf0bd9857c309d4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b1dbc0917239a8808a9bb4ed3f1ee4bd512cb1661c81d8caa13f580979cba686`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18e59a50b141d68e6de9ea54ae0fa2acb27d6124dafb571674b76da12ffe7ce0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ac4294fd66362417db43c6d876af389219030bf1d80c3f80d5a7aec0d41a5778`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d6256ff0ae1951d5ad3cf6c302a8b73b628a061918d01b1ae5939f48b6bf9def`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `471335f46ea3b609e0dc424a47116ebb9b3885d30eb1b7d7323fe8491a9a735c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8341d63b8a5c5757abc90d456fe15dee301ee4a1b26fb494a275509629af1798`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a1995dd0336e9ba981fd2edea05b7e8ec385511b1f322e2830479c297eb81a41`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0c812dbd7b20158a0ca421c30e67c042291a5b6b955306b0ac55ddf12a2cba86`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8d5229ede50116168221626cddfc60d80831f0aaa9c02e98bf7a696600c8c4f7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `324cbc672504d105a35fa7fa1e6e096c8b5fd65a11e072050499877bfd34412b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `95b1f24eddc7809c0d9499079cedc23be488e405d32a160578470a50e40ac145`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `61d6edcfdd4c6f57491fa77f75fb76c772cffd950e454fd037239a0a0da3a64d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b0253903be6ec184363d208629a2f8600e59fe05efea04c42a822db1097d454b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `66d149d6fd3ed493850cd36b06c40d4521587ca128f5735ba369d709e23e2059`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `47b7395bb3681e1c83236571aa566e8b57abef8a98df23f93d37f490deb18297`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5d16a97751e38b733dcd59f0f2b6f36a44ca08fc5904471ac414af7eda5f8991`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6f7723444262c64a88d5a2240ea93f385116f385b31e35ddf5a78971925ebeca`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e4a567ce9f8653f9fb65702da964b6e51259a511b43dfa92ee66d9464138fdd4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ca0d6c0d986eaa392827d05f70c5f2b4770cadc094ae54de58975375105c2eda`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5ba6f6b5f8d5833e64dae0669ac7d23645d01d8e1df546d7f8bcc1fc2652794e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `432808ae33e9d389662aba1e52dfa895835ab4e8fdaa343af32289477120f84e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d7ff262a181a44864831e01c6211923c192ee36dff4b0db8d95647a78bed9963`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `67059999f7ae42ef59a095a8781741b4dd26729381bc40644b437487f5e44d06`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `05611d1f28a8f4258f3c24ea366a957e23757975b5ffdf6dc1f32b9bf0425d34`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `37e702bcaa6cf2bceb7e71cb4d73e076036b842c956e1be6217f97dba7eb9aea`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `f20011ae53f953c0e5022c57e4fa29a18e7c61e13d54541b65a2318ea0f094b4`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `1c9fd947d3dc5118eda0c28e4333e8add7a736f75c3c0b8d549e3bf3af821f90`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `ac7be826353a87f5fdf4dbddb2f554aba6e11e01a5adf7e32dd35dc2ce2d7dd7`.

The original reviewer confirmed identical evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `781f8c192d94748c870b6c440e07288c982751bffcfffa6d29d9a23c8a8bed7e`.

The original reviewer confirmed identical evidence and the integrated replay of all eight comparisons and both controls, then computed the current fingerprint. The preceding digest was `2bfdea8ec9c16bceb9aaaab18da15f10e37c61e8b3f0b8476a116d43d920a44c`.

The original reviewer confirmed identical evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `075e8b90bb583fef238510bac46d7180f89099acd3459af0c113fa0de9feaaf7`.

The original reviewer confirmed identical UTF-16 evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `b956e6f09dab9c4d78b7964da011b9f22127c067e3804633740518adb044026e`.

The original reviewer confirmed byte-for-byte identity of the reviewed evidence and reproduced the eight comparison and two control results after integration. The preceding digest was `fe8a904fbfe3e0f9bd0ae0b400473910905695a71e983cbf11e1023f84dcf827`.

The original reviewer confirmed identical UTF-16 evidence, checked the integrated replay of eight comparisons and two controls, and computed the current digest. The preceding digest was `70c152bfd8d5462c74e2a3453ef217871b2e060548394cc8b80336e1ccc02271`.

The independent reviewer computed this digest on the integrated checkout. The isolated review digest was `bbea2b3877fd6d66a9038bec1d87cad5e5315f2d599629ebc310ff423b367998`.

On 2026-11-26, a reviewer who did not author the model checked the Go 1.27.0 source, Lean theorem and differential harness. The source appends each computed rune to the caller buffer. The model uses the same decoded recurrence as Decode and represents successive appends by consing onto the reversed destination, then reversing once. The theorem proves exact prefix preservation and the full decoded suffix. The in-package overlay calls the private Go helper directly and checks both against an independent arithmetic oracle. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf16/utf16.go#L123-L144)

Pinned Go and Lean agreed on 120 boundary states and 60,000 sampled states on darwin/arm64. The sampled cases use seeds 17, 2718 and 65537. Destination [-1, 0xD800] and words [0xD800, 0xD801, 0xDC02, 0xDC00] must give [-1, 0xD800, U+FFFD, U+10402, U+FFFD]. The in-package reviewer program rejects a mutant that starts from an empty buffer. [Reviewer program](../../../../difftest/unicode/utf16/decode-append/control/main.go)

```sh
make proof
make diff TARGET=unicode/utf16
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/unicode/utf16/decode-append/control/main.go
```

## Independent re-review on 2026-11-28

Reviewed the pinned Go source, Lean model and theorem, differential oracle, and reviewer control. Go appends to the existing destination once per decoded rune. Lean models the same output using the reviewed decode recurrence and proves equality with the prefix followed by all decoded runes. The Go overlay calls the private helper directly and the control rejects discarding its prefix.

`make diff TARGET=unicode/utf16` passed on Go 1.27.0 darwin/arm64 with Lean 4.35.0. This declaration agreed on 120 boundary cases and 60,000 sampled cases across seeds 17, 2718 and 65537. Its reviewer control matched Go and rejected the stated mutant.

Previous evidence fingerprint `ea544b65fff108aa85ff12d9720ee6d3e443c8c927bccac22f2439646f96be98`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent re-review on 2026-12-03

The pinned loop appends to the destination and consumes both words only for a valid pair. The prefix theorem composes with the underlying decoder recurrence covering BMP words and malformed surrogates. The exact private overlay replay passed 120 boundary states and 60,000 sampled states. The separate in-package control still rejects starting with an empty destination.

The isolated replay used the integrated Lean 4.35.0 executable and pinned Go 1.27.0 on darwin/arm64. The sampled cases used seeds 17, 2718 and 65537.

## Exact independent replay

The pinned Go and compiled Lean comparison passed 120 boundary cases and 20,000 each from seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed. A temporary Lean mutation that modeled discarding the destination rune prefix failed the proof. [Comparison](../../../../difftest/unicode/utf16/decode-append/check.go) · [Reviewer control](../../../../difftest/unicode/utf16/decode-append/control/main.go)
