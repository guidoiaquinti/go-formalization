# Independent review of `math.Copysign`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Copysign.lean) · [Comparison](../../../difftest/math/copysign/check.go)

Evidence SHA-256: `bd611bcdfbe05847afeadebc430f1694e6ca5e9001f1043237b68cf4eedd97f1`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `343431cfdcc60b2645afdfbeaaf63f3ced7209f6558c8c4a9fc4984d7c579701`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `35903eb1baa30551c3628b5e9df7a7b2793e965d3167bc8a67344a2813482874`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f8fee9a2521ddce51d11fed68aa18a1f3494a02ea55df3db831dedafe06ed475`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `241454846080faf18d989c36509da2bda11eb73ebd6f437d3b4f1ed1bdc94937`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6b6f8cc37f8f4b40e428d24d9017db62634ec24005f2ddb0b0c08eb8c78bb8a1`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `18ba8da246ee256f050aec4ea1ba317e1d4526f5d43021825ce387c99d72ee0f`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `964478b2957e693b6a053d6a18014f25a5c4815c6dc4ff34f38a6cb6cdeafee0`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `e13a6b40105ab29628e056cbec47def642440a028ea3291389d98b2cba43497e`.

I independently replayed 576 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The compiler-intrinsics-disabled comparison also passed. The registered reviewer control passed, and the source files match the integrated evidence. Previous digest `751a2a71bf5852cd5279716f5f165d91ce5df31e79bce544d8aaf24695ee8f46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24dab3efe3c555c91267a8519fa90010adde96e57cb2661486d28d6b45524a58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62b77a705dfd4b250ed24d3324ff85c2dd5721f93b4a6e98ae249af0f783a433`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b0a9d436d4f4ecd9ca9f03b38436ce52d45c1447fc8a4cf4d4b2cff013fc3fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a408264a97efebfd51125b5fceb77a7df8bcabdfb9ad41f8cf748394d7463bdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9be55a7188d6b7ef999ca671974fd1629d47249572392c474ece4ece69c158f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ed48f3fc5261680967051b85d977b451620beb62407e0b287b985861c0d2082`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b8dd2ef2b601c6a221155e12ec6ba3d45b24db17c4fe05693bdc3b095fc5e33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06b3d8d0873e2ab7a784d77027da26e1daac8865fc2a2cb4cad44f177484151b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4943d9fd2f7d5eb385e51f64f6127ebb0d596b25ddc8589c53ded55d80f0fbfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec3c2eec7b703efa5fecf2433c5bc351abdd43f409b3d368bbb9a1cce01f03af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `953dbb157aa4065560ac934f9de160d74060ed04e2566a304dd2c55c2f20b09f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `599fae42265ef5fa13b760895581b4e3c003245600e815253d05b06acd2fb218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b845bf7a9cdb03bf77ce4c571b6b9e20f71a941d2773929f605ffcdbcf1d0342`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84742b66591cb0af37c1971b3222311403a3cc01b3f68c7d50c075eb72bf1a55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46c98295f9a8a8e60b8db6c1b03b341349d1cea0c3bbc34e657d294ee0b09134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03c5cf14683907864671bb6f2278598e62fd97495b461970448fdf1e82296961`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2da4040c53e9678899f27eccef9f93ed1796e19422d690fb5a3812a45636a9ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e60185aef2a0538ed37c95a6d6c8f963793245736258c917d3be12784355ae9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01b5f8e518f91efe2e18f8e543332c8a5d265584225c2d32648dd8e692e9d515`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b5c2ac93e6fb95dcc951ddb37d5888c3af04aa5ec795900308df41fe326a98f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `054064fac66e9c9231d0398009513f86c9cbcc45a400feab7f0e5f201d7a1d32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15dfac277b46a9c2d8d95b21f867b0bf285c1cabc01df875b25ea2da34e6c307`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cda613ff9d124d9c18322002f6e9ba6086af6ef67b5b87b6c336bd75ca317627`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8297b8277c0521138247f59b717247fb27ecd1e465fb6d4d9c1b5eecdc0f9d55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `008e34cb8de3af318b6bdb61a540d0c82d5df1f51011df445f962a18b69f12b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc5959d60115f26f0159ab03ee357e775dceb9faf604ebded4d0729748dac177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6921dd3197ac5d818cc59ec1ca025e5c516ba70ecf41461d89d9b6daf2a361c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3a9da32d51c2431d2451c3d769b8ff0cd848c368e976baa207be19f555101c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a457ea67e8caac40e7411c57d68faaf2e9c843f1c4d47fa54f63e62fe62703ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14169f6ff9f5029b05e0f871c02e13f81fdc1b0300f965c6305afa63d925794f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bd56a22c9273c5c24777a65a33a163873cf09faddfd6435a80864eb1c60a3ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d96ba4fafce2f2e25d0a1311b24a6d1afea52c6473547ff09d9d104e3f51e40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6e511d1ead44ee1d674506ebb37ee39eb8f5aa6aa2e94f1d8d6dadfb4092e14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1196857f279fefa3c88fb4467d1d349e84778fda631b018d0fa618cdb005ba9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `671c38844a20650a08768e31c45f29aff4ad390eb2095fb912f24437d55fbdbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17c85fba56c10f3454d4408e0eec174ea48ce33d8cde7eb82d6038e317f9ba3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `402b0691cc211c078548d19e6593d84ea1d96f675019b44cab8b0c716ab882e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `677b3d4b1050f930cf8ed0f2f6d081173cbab107f04ff51e3afee8f79e6a3051`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dfc48223cf95563916ed45989e98c26b74eb1315d3cef0e065bc19733cc9b1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5ec0bb0e8c321c7e6c81bd3fc2627d308626fabd6cf59aba040dc9c8ddf5c51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ffd2c030becfc5b7b5d12849116c68e1b5c8cf36789b1bc1cee652dec6befeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5210cb05ed728c3639ebd6c4c7517db111262f596f063343194518cfe0063bbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `403a415b84e8a2684ea552614dc06375f48dcc70f7c09dd55414910dfbc28df4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfcdde3f394814ff0a31664262d1b8e764ff6ff81f1470e41f403129438ccb2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65d6478a0eddb68c1a1acb4b42c6e18a04a985ff74d65feee476824ebca5b143`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c87215a0415236ae662d4d0f7ce10ec363e3db44d9c94bf15eab9f52a64be2ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0ac68db89d3c3056e583b50afe36fd3379c0711481dcbcd9606dc5aa8382993`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7b1b48ea7c354782d411db181574b7db845fe954b4240afd504627febb55faf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bf12c50a8a1dfd5825ddcc6768ae2a7a1db40eaf9836aaecd990a3b92136cdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b873ad4d61706538e788b3c2f7bc3600145e8f4116e69fd51bf06b893edb70f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `039fc85e46af98de1acd0c9c033cfbd5483c95f8a0986c621cb991b77326f701`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b27c26d0ea4de416abba6c67aa78a0343b1ba268b242e3dc54fc013d8937230`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2076c4859abcb874d0a81f0abb43ef3419948437423d1ed065a049ba4b65471`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcddc62aa07c8dc6337ef1cf68edbd20ae693152d4d66a7f7d5a48bdc098aa9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `725fc3a9b18bf559279a2feb153d8572c709f83e9a083f275d2dfeaba0a932fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cf1de00e407ccbe8ab3a0d61f899a88be316a0fadf9763dab805503576a75c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cf2ee4cd2f025d9da59cac256c5053f10f5ddef18e4874a3696ba9a06a50c3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d781534e802a8e938e3cbc053cafc449971fdfcefb3bbd9b0f1e46fdd33a6f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff03c8f61e28f11fb91de842678363914fcf6e279502c9fa76b18f9386c8bfd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fa23dd4414b727cb4db70e303d23e837a3ffdc2450201cadac53b61f8decf43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cb65e0097034cc3a1f5b75ed2d5be9c7ae21f8de88c3b44ccf31368ec59731c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4741197a5692cc6803e3d1935003213deddc3da7180d87f54f38bbf94ae10ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22ef32e4b778ad68814a1f08fc5c1372434a7d72e7af9910de9505e488bfd7d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc2326127f89dbf8fc6062b75d104fb936f1f7c2b5cfb672cce35b08738540d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `debeacb9605b207a79d476385b1ccce111d77563bfa49ebc206bfe0a91e4e001`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `676c94555a4b40ef8d567d914909b7d95137e4231fc989c73764fd67deb312cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9db7a63833b85572986c1629ddac2123ae434dff28e00a9d6892f5a7b1fe1975`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7116c2c35dc058bbe09409dddb0592fda462e603c642ff2645d542c4c62cb2b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb74eb36d631f3ff4677d767b6ebdcc78c840fe8438bdc7b23f4271c3684c3fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cc45ad7e63f78b6094183609411f487ae8c84e1bd50f1aff6e5ec540d80ee39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7025c089b2571abb86ebe6d9a09020e147f7539f1a12de3ad7f3086f69cb4487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f437dd7bc1c8e065b50ff70951e3e597febbeb97b5de2a54f912abcb9431f3f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9313e02e5c006465d63e868bd17f21cfc9aaebc3fd2251a7da057805964cf6d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c22fa2e76dc58c4764b786b3d3e92a1a9d09d13c13fc343bcfc1239648d47a04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2cb9bde6d8959297e7b859c7c8af8eda87aaa61ade95d9ae3f31beed3ea3405`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c3e9f2e666b70047d2c10407b79b48b2c57897a7fc7875dfa7a5c0060a21c575`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e71271ce323508b5f62c88f2d1de90bd4f8a0b1e9e3a0e5ff8eb32d70a3454a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ff46df4f230f442b7e402eef4b39c43a84444363ce20704d923d46a51b4f48e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81804794fb7d30c7f746eb906dd277cb71a5746c00ec8e6960e25e1fc75a7374`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b49a66ba4f79b3288fa7d618cabfc68cdc12cacb291a5d7618428417f561c81b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b22befde0bfdc6b9ebd1284d29fb0a38f8b575e5aef5df539fdb54de6ca18f44`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `241f71b1b87bb9c566aa862a08b2ddfd7dc503081a829919f094b00780dba960`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4326996a6eaf828dbd016bc9b2320d7e68f6dd2f9f5bdef859cbf7c346f51afe`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9e7deb81874a9dc9fe3ed588c196dcb07e92b77941507ee604b7bb429212adc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b2eedaca5df2dd5d84425bdb7abf3719e777fe6ee212e0c418ee4376d086fd8d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd318ad1b88379b072b92df4f7f9fa0283d202019a7b7e5cefe3a3dbc9665dc2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12870c0341e59d6f76bdd231e5aad1f5618546c1d2c2e9994cd0dc62510dc037`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2211a43def993589fbc56e74d0a69f882f5986e1a4090ac5ae07496ade82766b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b14ac151664f7bd709bec09d9fec7ed7a3dd5636686319eef6399d7a006a0f91`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42e8b83beb9173afe25a2fec9e1d828b6e6522ca9a0e527dacbf888357088d26`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `23232b5b855c606efb0443a27d4e1f02f5d1307108b385d7454673ffc0cba4fe`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `faab64fb52dbb1ebe85c49a94c8fbce6794128b844332023ad4e9369665d7480`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5cad79b485da589563458223a09bf726fb1b1766b5264261e72ad53e89d5f07`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f95b407af7bc57c456aaf45af8b3e11149b4a8f809d5d6582bf0b2cedc17c752`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6c267b459b6b0d63ec8b87e59ee98b810c5cea7d2303ecf910b1ac667bbbfee9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a1d2f19bf8e922bb2c884655c901237da8bb16c862761d86e3a3af5f284806f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f3820a966a5ff8843d2ea1cea1715fccde84e9ee753bab58bb73ad3348d49fbd`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `277f647a08c04a6a191474c6424c117bfd5da41094cfc3bd87c1268fecc8f547`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `910a8d1f5266a14874b1cd5810dc788156411326894354cb7841cd97012a3ebf`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f587476ab2a217610814246d3dfcb1292ed9ff58a5d7fefa3aea73cec0a1291`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be0b9e41eda96a5501be26d51c34967bea9c58fe4b5bebe7247b4af35f3245b9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b5434d8c905a550ab0971d9b6074cb32757ab7621a16cfe18b27775766cd335`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f886a6f1a6f14cce9863b53845bc07f1acd8890cf0d5276898f362ece8ccd9a7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c163c4bbf2db9ab15a34cf84824caa4cb1091f3a70c41e35a72e3638ff2157a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a16b1b618503476f8eb055e413c7328b44ec3d2a7c11045ccc724c2663e08f04`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b2dbb2f14c78b2f104d22969ffa8b8b78cf7cbcf967ca487bb327465a701085`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6368484e0cf7a1f8b9ccfa071583fec5c800c223af9bef020eb5373632291fe`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb43e9b4c72b04210e86f412530a5ef27648d7d5f0e32aa03037ee8e329ba7bc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `aee5044f358726cd1b5b1bea3e747e58c0863a6f94c5f3eeb808508818b32182`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a839bdcd47144edf5e9c053d4601a1bd3b01a3c9ce612402beaec15ed31f6004`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `988f18b3033b472a5ba074fbf9e0c67747160e9b3387e070f6957726b35ff737`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `24ebca2bbd3c860d91feeafcb061d605326f945f41ff8d6c87cb8f425cd4e623`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7d311ff34cb6fa795b8b60b41e88a0bdcbf996ff3d4b6277adec05eaa0f8599c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `970bb706f2a31ab25d5689a34436e8be98916c8d3966716d5048dd2ab37271c4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e4671ee2a52dc4040e3ee1d566286b25f8c2299f522e5cf23cd1e0ab94288f22`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d196dac3ee1656c64f42a8e6000b480d72442d4fcc71eb5531b5e79ce38927df`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `47f1b14985204e2b81b2a99d329340b7f1a973cbb0bf0b2191412b71b2146576`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5292d545d06fb5177f842866738428517b844166d850830f6465ba6249537a91`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a45468f14946d6ec596378426946e08f1f830d26a0bad988ea78058500c72c2c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e02b4464bfc3702c2543d0158b01276ce7b97746a29b49ca68ed84e616b0d852`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3fcf39c0fed9bedb785fd511a8c5f7ccda1de1a228e49a47336e50f91584075a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f573517c6e0b33b4eb5ee47a562c6e35ae8638d60ab1a7f7872e550509f7d10e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3794f7e83fb538402c5cc6589afbf6ff4a957bb9308527c6427f37b61f75c91e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ebe5bc49cdf878e5c86983478277996d396834fe1e09d0c83a882e9026a6539a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `50d5a789227f27a0992f87ede909aa251f934553d78fd695b79e3e7eeaadfc7c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `46f734bd31d4ab970e09827d032faf77b278dd72fe091d7304f96cdde81025ac`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ea7f26f459a4f8819f48ff20a8851c9903cb94c53d6c13ef1777e1d46b6d17fd`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cb846908b47e6d639fc10e75438c95d9e26c30189556e38c8b597cda8237b2e0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e86f01bf459556ecd66c36ab97d38e616d4fa25a597b1070c316001064855758`.

I independently checked pinned source correspondence and replayed normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `f5e5f69a721a2a7fd670c694ab98fe018562d818cc4fceed6e5e401fa47d5e6d`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `8862b9788492d7c4cfe28ba3fbb2ed5a58332398736c83beb66484c1e2572cbb`.

I independently checked the pinned correspondence and reproduced the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `6460067f88d2b7e9aea5e493c9213a2486c0786e6063a39f9260420d30183f7a`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `ef02c0a3e292115364c5d42ed3819ef9f373f08a67da4e3ed56a66fab3da5f1e`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `9a448bcf849d8971348a12ac65b8bbae5ff478a4caa68764468d76532fa07c07`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `99301a33ad806c0461b3001a9680ac196125c92410d7ac97138b13d04b70338e`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `27a42485b36ff30c188fdb0380ac85943a0a31b076c5e41cc084acd8019cc933`.

I independently checked the pinned correspondence and replayed the normalized `math` comparison and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `c7e94d76cb7599adb1307fb81e998eaf51e47ff15599ed7c1608ff8f48bdf773`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. The preceding digest was `e486457709cecdad4bb04a7d257ac961db10eb936e323187a74dc1d10179791a`.

I rechecked the pinned correspondence and confirmed the normalized `math` differential and control results on Go 1.27.0, darwin/arm64. The preceding digest was `444b63f3c691f6103c13e669170b6ac4c9e8ffd9f55ba4498dafcbf483d85ff0`.

I rechecked pinned source correspondence and independently reproduced the normalized `math` comparison and mutation-control results on Go 1.27.0, darwin/arm64. The preceding evidence digest was `515e46422b379da86a5502f486e8e5c1925a12525eac0c5275ce2f33c2bb741c`.

On 2026-11-26, a separate Codex reviewer who did not author the model checked the masks, bitwise OR and binary64 reinterpretations against Go 1.27.0. The theorem determines all 64 bits, with the low bits from the first argument and the sign bit from the second. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/copysign.go#L7-L11)

The direct differential compared exact result words on 60,576 pairs per mode on darwin/arm64 with and without intrinsics. It includes 576 boundary pairs and 20,000 inputs for each seed 17, 2718 and 65537. The independent control checked both bit fields on 64 pairs and found zero failures for Go. A mutant using an ordered comparison to choose the sign failed on 16 pairs with negative-zero or negative-NaN sign donors. [Reviewer program](controls/Copysign/main.go)

```sh
make proof
make diff TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/math/controls/Copysign/main.go
```
