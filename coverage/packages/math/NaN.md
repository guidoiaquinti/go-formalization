# Independent review of `math.NaN`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/NaN.lean) · [Comparison](../../../difftest/math/nan/check.go)

Evidence SHA-256: `349fa1638d38c2e96d8c572648072f7a3fc56d2739ca3be3e41b56437e89bffc`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `29ab9d8fa0c5065b1c59a341c6ac9824fe6620c3d416b9b1358851a9b8c9b22b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7ac3320b3c31762522ec1aedb8a370005e00014ad61dbe42cde7f6faabecfb29`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aeab4663b967df4a3a3b31693060f217031b6729396c8c697e061de3d194ccb4`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `39b13b02b51a2853b93b55f4edd1016c89397778c0232e7691fcbab5ad0d3880`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ed22e8179dc7b75a48a2993081527807a32e925b5b1ae9217819a7536de5106b`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f893ff6f82438e9e2533654aa3048a962af2e2b9f49b48f6ac1133b4bd21b058`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `fa4a60122cd67b9a47329d9d499736627fa56b6e5da451ea6640d8a7db9c731f`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b2746ed1d18e0c70a559df1ae82284fd044eff27e3ff85e3584affb64b26c7e0`.

I independently replayed the exact canonical NaN bit pattern in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The compiler-intrinsics-disabled comparison also passed. The registered reviewer control passed, and the source files match the integrated evidence. Previous digest `898fa38d7f557a7b5ec1c987187bddee6c3477c7f84b80e8f9839832adbfe59f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e686f52139967d2835f466e6f3648f732586857eaa3a5707618c19bf5ba033bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cdc2a39b2d45e984f19a19a1179653b2efb92f05f28f59ce568c0f58bb41b37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a649118a4e2ebf73e595bfe9d9bc1dc61babe74a6200e29a65c2f14242a02a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1d6b7dea0dd9470bd1f84bc12fd96bb699dceb0f0b20d0b9ca3f464821208a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b3189e4f98ec0399cf1d96379c6d577b26034bb0bdaa75f2e28699ee509aed3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa73f21da9e1a5c60f9cc5ad93fdf89e33fc99cd568ae60680a7c3eed5cd7fc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c8e8f93f759a22bf39b5e703e766aee40915967902c3dd4199bc6f886a2e2a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47ff9d78418b2f78f723c0fab6fd873c9bfa88c6366c9088dcc58d7afe5d1fa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `710e3f821f7495964d8850604916be7b1575b0be9684335688cf0104d20a3cad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ceae5939486b7ea3fe7be873375917db6ff31488fa5195498c57e3c1dbbd8a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93abc7f37e23050ec08a3b8a5817556391a6b39ecc56489f289f96c6637ee144`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56e7e600a089fac6d96020aeefaa722f5514868f3d30eb3016890a59d40298d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87bb5970da5d2cc8955b2b50a261fe77897e7e6d3d528fd04fd91f948ab85782`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6c42bb9febfc8add94904e8d6a42f397aafb6361d2d48aa56c5dc4a60fffe80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2b7a681d4a707a284063c9da898a7be91ba01ad5aa65468bdca1459c1af9d89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d698fb404fa0c8f94724ccaf16ad2301f5ab01c73b3e10c91e4709d58ff4d155`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf5800e370e3623822bc3a7d3fe4d9b7934d903cb343cbff7c49a17242d64cde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bb4b8be20f564e318b99465a6ed3af89494085eeb9b3bc51e80ae0b3956f3c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `593164d6b4d19a2dd3a6b255fe60f3e734e6ca243fa4e9e29acc98973b66dfd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1926620068dd25e285febcc87d486fbab8b5c827152ced668f3b164a9c6d596b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `992107f8b848a999b4b004bb0e80c7ca6a854512a634d23ddfbaf7dd3b4061aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21f5a06ac9fad4482040d22cdd1aff0d88eafe0fc10d9210d010039865f46647`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd8a823ce00e41ef69d5bbbd322083856b0d0da90ef65ad1468c69fd4951adbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4241fe2be387cf1636729a4250397cd48aad77460b46b7bfae59fefba3a8d0de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a77126c19743ff7b05bd62836b95d81088849749f4adaccdf29c49b24c16d445`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `990b1c42166dd2d2b0dde873574644f39b1f5a5d9ba6abdd1775d68c382feffe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba947efaedd0a92f70f3891d859d413af99fb40c4be47307d41af835dc6348da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fed07e903574a5d8ce3ea838f7ebbe5521d6b6a1696aecf4e3920d79e30d4eef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dbc34e71d15051534886316895ba520aa6b369ec8c16d8df16253114488079e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dfe4b7473fd815d9a2ab742f078d5d1e3faa1daeef66003cd5750e20033d560`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1af9672a43a9f2aea7bf3a256ecdf455a8aac42f75ccb716fbd973be904a42e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8d26da4f67edb0ee6539b2ac1f0a66ade62edaa19190e98f5a4f7b121c9a79c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dcc6ef4955410c856f013104090ae55cd5b05219a49d4894ffc8d4430c82419`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `048b15813962707b5db53f5c8d5fef88e6f5ea1fabcfcabfa488011e09417b22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad72d349b9be08c47317be2136b46404ca9cdabddcb94ecfc6076e11a2a7f93b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8b0b9aab0c0a3f68aa574d57c7edc60d22fec1222b90f0439d4be608ba4776b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35b76e8081fe64332cd20b6277d7901ce36d3a40dc18e392bd85204680f89be2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7fe4dcf8a043e3d2803e8072a7d34552340550de3e811c8f648e7d50a71854a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4aec08274131bf75e4bd1efe3ab4378629bbcf8ebcd23a3b9fca89847783798`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa91b9c9b9003cfea38f7d09495cba665dd4ea2bf94ab0e9eb8cbb38a40f6a5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62f3f7b7d3aa1a18771f469dd123686a5ceb67525d3e43431a697a3a69d86e93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0870a3b30453968d0d69fa5c8e13f1e5fc3f2ea0ed9fa463e7b64087ae9a1d65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bd93f5de57773578f20bea3246a84f8bbe2fde990aaccd8d46afea11cba261c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e50740034050e9e311b3d85e243f460013e8db97734b6f05025e62c08c42e62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57731b3c46b410998e5159978695347e1a3a8e2c57683fe70e5fba17bffdd445`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c4f6c6f86e47f32dab2d4b1e1fae1b9bbef88459df10f15f29f700e97a75e04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b83d91f4387a010a1571c64d0ca02cf3914644750e599264d1505f17a8cff287`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e33c6625d17fa85cfd020178bdd49459ddec59b83d75f23b7e3adb8f450f0e4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b9a8c8e930cd2cdd44f3504d5172172671e8eab6f2a36596ecec5809909d969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baffc9fbb8e7667036903df8f01ddd3f646462df88894876b91e59c5652f1ef7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d068be6841667c1759cafcc7a2e7d3c9bac5188e746b9bb38bde76bbb470035d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60a742c3b068abc18766c7318a2db46c0fb94f1bbfac50a4b77f30e2b7cd0078`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5225e71209a0fb286582dfb8e0ff3bdbf9701c8aa6afb2e0b2961457a99b6511`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc366762033abeb236bd680183f0ad7a9be5e7b700520e33a173476b96cd8df4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b5dca9a229b81982dd291828df70aebe0f9f5faa686d386e0658d9355af6797`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71095caa45386e436ca00996a1c2c141884f532ea8ee8887b79f99e625dce1dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c0c2ff0b12fa99536f9c4b160846a51e9c991a4fc80741b5584a4630c621db2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c66994c2c372b401e6aba61aeb86fe5e0bc6f2fa41ec1a78d8b8c12baa5f97e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40ef500fa7c3d564a8e51ab8c62be20655c864d65429fb19dc256999072241db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac844933d0d80c48863755ad2cc5882cab6f535767c85700f9f7f28fa024cbad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55e495188cd6d623f8bcb0c84eb80fa0ba8b167fe104c3b61b22c002719c8747`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5982aaa3b85803c562edfafc9bf995812faae5c9c1f5070af53dbf49aca9469f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eab1fd1bcb6a0c9f1ca16236da8e1793001dcd168d5dcd620d465a26a3be9285`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4100d7b195b32f8c22d91f4f33348bcd739a60c5a5986a0bb65ca4ffcb694e96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f5d6df788384c39de7eb601c1a8b35b9cdaf22db1b650584b2e44be9fc5c8ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8be01302808b62ba44f47ea8266559a8380eecd239d99621f1a6c523c423f7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bd5a96fa03b410e38708100964f3bf967ca5e3a0db7f558bde6f053b25338b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34ff0c36aaae60a81c7b0e40724d63bdfb299c3d6e53acf7eb8eefce10c77ec8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c3d24eec67a76de11586f594db707a6e2f95996c434ea65e5027e547a1df69b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b5c1aac227a862593c473eaadadd6840d28a9c79d56ca37bbcf0f55f8e7480d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cac3163fb3ca84995de2e6765511bcbebcfbaa14b12a1829d0ba63be56460ec1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cd4849c44ac957074d373dd20521488bd1344bcabef478a692c36965fc5e8b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dad321254ed4199c988dbf468c8de9386dc07ce514dc4147d89a70bf0a05b6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ebf9b2a995c3148bf2207a13337040a025f9c9a90eea0af6f48e3aa66431040`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5884443371cd60026966f9a4028117ce02f431d2e5e4f0bfe263cf53c12493c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7676477c04249506bedc59f5531e760d76c393f0b0133a21b657c643a15c4bb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `636387b90b6a4763dc0d516b0a3bb395b722b9d74d8e673dc6fcd633161fa1e0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21d02963ee2622d8d653dcc1f46c11592b8dd65185c44b912d651c8e76074ba2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c3e134331ea190ae3f0a1838fa91028af93cb26cd95b91720f7c783676cdc4d8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8e2ec33289119c6e94fc521dd7df12d0a642f39fdd6ecfe5cfa57b379438026`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0b7789f474904dfe5189a7e2cab517ac92a98e072a44f60f16572054dec4a22`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24094a13933aa7193fa2d3837c0a7910527df79fb4ba1b485d8267eb4a9f0af1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6a1097e748935412fb47a522b19be04ecfd9a0e2aa46ddba4f6a23065c9ff34`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9be6f7ec0861a9b07eadedd3ec07bd87345b4c79b2ae66de9c1596fce4ac1921`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c747393ba54ecbeffad44fcab8f135d0a77dccd54ce85d7c9e8fa6e09828e9c4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60eb4eb669d6ecb9a495e9c5c8131776460e7a7c7ea3daa5a9b12bcded95c3e3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `366621b9fa47a3bbe6288d95f5ee3f5a2180f8a6e1d9b1cd8ae3a33e0981fa08`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2bc8d706af5da4a0b6027d66ac77f62245dbee10d2297d648a82c88d76a183a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25aea2aca26c276c48d311cf88a4507df54779a88c9e5575eaddc55c96bd3e4e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0bd03668814189c6e2e1be7c955bd08a323ea55ebd3794dbf84f7dd9966c63bf`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `86db73494da3d6492c515bfe843e7398e1a90ecb899a729e4c0d07c885f3d50f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57edc382dcbc9d2c63062f969c18a4493d4f9ef8291e58150e2f376d67afd27a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44c696798df277680444f53bb46273282eedc869aadd30d8da544babba5c07ac`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48b31f655a7a4d1e2d2c6edf8bd5b1ea7d7f205883d7b4b60e60d0d591a1d15b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb4bee9d0ab55f5063f0fe32bbb270ad0ffbf4f93605777426063267fabb11c3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `243ce5e1161bce62e56935c9fb1dacc37831a9cc4cc1088b829474cf2fc3e795`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c31dd8e2cf20472551f538a21b2efa31782d5587810a9b616bf4f3bffa9057a2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28981173f70b1868b1a85b784f785b8f279fb373197478282b1965dfce4d9116`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `73c9621d6a1c8c148ebbef2d84898784f460e6b5567ecc8295ba4e5f4ef3bfac`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0faa672806663b6cc1f1293f9acc07088880a73caad24035d16722d9a47c9e36`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8246c2194f1c327a7327ffb076e85c83f4bf15e3ddd90c8aeb31e469e3db517`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f11a00aac4bb929556a23bb2076d12cd299ae1f79a30df886accacdbcc9fd7f7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `67375b2fdbf08fc9290408cd2f3580a10390d05e04ed43f96a089c16cbb38ad9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `feebde87ad9ecc888c39d0b182ebdcfbf9333b5f32eced7f1c05cb87d921d7e4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `82abe501e156d21aa0cda80c96301cd57b28a7189bef37329707592adb84ae13`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1fc42cc6c9924c1b15905ee9f23dd234f62bc0909a24769706006e7f126ce7ce`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e1719da42bce7f470be7615f4dba4b334b96594cbd8211fa6dff38bcfd10f3a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `950bfe55bffba9936a0e000b55a3923057026778e8521aaf6ad0b30f83b1197d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c5f482b38ea04bdd24f5d27ded151743708c112e96e11e1e64e84a312fe3df63`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8f591d1d0b0f5b8a1d2b275b30b0c78eabb5b683972bcafb55d8cec7c99e9a35`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d84bd62990476be21c12f7c33722d51c4b5383b80f2ea73f28cefd7043ce9117`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bbdb9805d89c9e119dc09b63376304fe186f2f58ca5f4dea721f68a503d8866e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b22123c8affc9f187154abd017b409cf8cd5c041a31b4201ca57dc27437c2218`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8e102b3f2b60a2c4c84020056cce70b90213572d78417abd7f62186d56511d26`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ccfd9179dc294242ec133cb9ee39d5a90b4d943a51f8b1d36549d15640e37dbb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d2bb7b806f298a3c26fda66f9fd37cce2291eb40dcee77d368851468f3ac476a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f60078aa6c71597f20cec427cf953e126ec8caa95e7104e23f620c9e20872aab`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `30df7c55c258ebae4c7dd98fbcda2eaf6ce0c9b0f30fda1f8f3e51022c56af2e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e6cb5f79f4af56dcf642e7ad381fbf0bd2571e1cee6344dc097ec7c79ff3b848`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f375a5e58f92e97b2afe84fab606e26fbe5370a3a8ed7a268f605f920f5444dc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2c06fa99947fdb0b7c2684a7b5f3b9b0a39c75d87131f0fd6e2415c228c3663e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `781a0fca19c77fdb3de3f8e2e258fa82c3a7800fe103f4ce0752088a03f017d4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ab2a66bfb8f4093814de86e1af024d0db425ce18ccfcb3a62b171fbb02f8e39d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `76202330376d0a4fe1a7cf66a29eb96f6db8346cfb1803482d0affed40a7cb11`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8a266c06a2dcf32162b9075ff8b9bf26efa163a8f2c94ddce16055cdcfc4ffec`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cb1995552cd734250b74342400331b4e65334154eb6d4bf3c5f8e316bdc95b5e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `00831e9bd22fc01b11a7ef4c549128e6e387c68b392b7a82a6d15e944bd24483`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f74c8c3aa28094f05950253e178abd1243adb4ef7e504c04ee44bdebdde7f0b4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2065a5f7026699e6674eaa2b77f82179d351bc3d08762079876dd5789eb0a505`.

I independently checked pinned source correspondence and replayed normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `270eb7e4dc13b373c387dbd1e5f8643800c32c053ab6f140f202c964b150fe44`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `21d5ecc32f2076d9ab64825b2c53efe0d49f9abbf718ac544ac3d6bc970a76a0`.

I independently checked the pinned correspondence and reproduced the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `5601a5f3512011d76a601b2689763aec359363663b7776a78dee1619542435e5`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `3de2e3c660121e29a28bb210586f1a3c3657b308cd6597d67f6b5f252e9364c8`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `e94f7cfde1c92eea7b130f7b71418f75ed7e5c27dcd41ae6a42977201fbc1570`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `97021652afd756a5ccbaadaaf6c081194a70603ff62e99cc1549a7f017218d2a`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `d6eb78186d8091e0d03e3c58501395c890324d4de556784f7d73847a49284f7b`.

I independently checked the pinned correspondence and replayed the normalized `math` comparison and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `e9282f517550f80a40d3e82f7eb5f00afc8a9d59a7519f8203a4649a3f0dc476`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. The preceding digest was `cc2574aa06fb00993b6e2654f9eadd32cce4e214e75156533ef9fa8f2b84ab8c`.

I rechecked the pinned correspondence and confirmed the normalized `math` differential and control results on Go 1.27.0, darwin/arm64. The preceding digest was `c0293491f9e61c9321d815ebdbba48e60a9e975695e5c4cdd9072c3992108332`.

I rechecked pinned source correspondence and independently reproduced the normalized `math` comparison and mutation-control results on Go 1.27.0, darwin/arm64. The preceding evidence digest was `5c34936b4abdf8cccfe18a570b5ccc6db2b1f96a4acac59b3d03f51cf399de6d`.

After the next coverage batch I independently checked the same pinned source correspondence and reproduced the comparison and mutation-control results with the normalized `math` run on Go 1.27.0, darwin/arm64. The previous digest was `06f277c8da33efe033cf7b13b475501da868d3a15e18611fb760dc2dfe1d8d46`.

I independently checked the unchanged pinned source correspondence after integrating the batch and reran the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The run confirmed that the exact word matched in both modes and both bit-clearing mutations were rejected. The preceding evidence digest was `4c3a44d83ed8926c9247322a5c9626a56265a8f7107f09da5462ac134e5c137b`.

I independently rechecked the pinned source and reran the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64, after this coverage batch. The comparison results were the same 64-bit word matched in both modes. The reviewer controls reproduced the expected results, including both bit-clearing mutants failed. The preceding evidence digest was `00af1b37b71394ab384b3799b699af2363fcb56ef9692b074070f278955c8302`.

On 2026-11-26, a separate Codex reviewer who did not author the model checked the pinned constant and binary64 reinterpretation. The theorem specifies the complete result word by its sign, exponent, quiet bit and payload. [Pinned definition](https://github.com/golang/go/blob/go1.27.0/src/math/bits.go#L7-L8) · [Pinned call](https://github.com/golang/go/blob/go1.27.0/src/math/bits.go#L30-L31)

The comparison directly calls NaN and uses Float64bits to compare the complete returned word with the theorem and the compiled Lean result. Go 1.27.0 and Lean agreed on the sole input on darwin/arm64 in both normal and intrinsics-disabled modes. The independent field-by-field control accepted 0x7ff8000000000001 and rejected both mutants, one that clears the payload and another that clears the quiet bit. [Reviewer program](controls/NaN/main.go)

```sh
make proof
make diff TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/math/controls/NaN/main.go
```
