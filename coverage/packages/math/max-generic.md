# Independent review of `math.max`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Max.lean) · [Comparison](../../../difftest/math/max-generic/check.go)

Evidence SHA-256: `a99ae1c5f7fd60a72dd32d0a563b3e02836b878d42c5095704810aad27f46320`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a68d0c7a129c5bf1056b3339caaa2a1af58c7a21dde10506f8a974fdab443445`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0c4ca3d75f2684d93562c32ea9dd59d075fc52addac9f4600950c012abe86b04`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `439fef69b5962feec710ea57e55f74f5b6cd7669c8648b04892a6bf36e4b3681`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8fd5338f32579a4ae3b8ead9764fc32b01770f742478702311d43131c455941a`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b63b33bb36f6639f38d7a3952eefde6b77ad9f5a541a1865ce90e71d98de6942`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cd5a1ca5f43802fbe309b6f8fa5c58ab5b5a6dde2cf3246e825e1ee60f5d6938`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `2cdfe37269dcbb15ab0495eac91f13cb46d7796bd6aa6aced48546f914a7e2ac`.

I independently replayed 576 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree. Pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed within the recorded scope. The registered control passed its distinguishing fixtures. Previous digest `2dbebecc84640132d75dc7b29b298059e5728c050f8fa632b2ca960e42a45ef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2440b5b5ec530261c3d89998644a3a973543c00ad2e320cba25da84532b2abdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `166f443316b46d69294d955d33451cd142f9464fe4724e00d99ffef04f69dd9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f502860607b53182807f2d910d65146db674dfe1909c9b54a89b0af70cce08e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `049fe812f394e970b2db9d7bea1f7a71f097d3b9c0b450f92e024e0b9a15be3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3cb3a967545b1084aa7659b8eba1dc9ab264fc38f1d0023fee27fc456837fcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `063cdce9068b773471479a02f04e234a0398c58393d7ea11c4945ee7aa4a84f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5cf0e0fb729c89d7febd0e8fee730e2a07445287f6a91f6517046e29647d29c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f4aeb57483ea3f62d8bf90996dd911cdc0668a1f127e9a601f40698d5d78204`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1724968f9a86f886f8e76f31578dc1f596a4ce5396f8ad2d021901e8f06bd174`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `452e56bab91eaa283ddad81717be59ceb096a816daec7a3432f151baa2be186f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aab0605874def2024cb71368217ade52e8bbf8cd20d2f19081220573a1b40e67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cf23de3e8b9db14e024ab502d7edf0ab8de27c5dff401a5b9aaf529c63b3026`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16c147aefc15a954ae74288b08688591d74e51c5031b52b9c326b3bfbd4250d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a9bbfc3afdc61f5fb965d43c36dcf1e9e41c67bf6a8a56df0cf1289f5e94074`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73696c5410e0fe837a4be422b2966c5a7f20ef8af6ceb96e2e549f43e887ae81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4888af4333c503862be89b66e3aad93a682d290a4cc9cce40c38b3ba0ae60c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a1c3087cf75ea651ae176e09b4f9a6de5e628dc9202688d88df9882ddcdab1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fa27c468a657749ac1008ec0b04dccab51a65f141ed44431d3554b32bb5da09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `786fbba998de93560e8c4b4f284010485d419f23b55d6179c6ef90e5b5a84361`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e63a224c220087313ca411e1c6d24bed067d85f74c6e72caf4d437ab7e26c21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35ad08628213c7789cf313fc760b825973f61dd39e22d780aba60222f7678327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec5ffc20038798232e381aa7a4527fba89aa423069d5bdab7a63a99265a05c58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a13ab9dcb6b8434ba99a1bcd915e1aa8196ab6895d1236b81ed97780ee0212f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `570f4436fce4f6fa00cd258c70e1f78528ee4b15b756012d839c8158db3a208f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9772477e0ca8fdb29d238dc673dbd8ec81351c4d1d0e117c849b19c042d0a0ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4de408c84b826b842239910abf45901d4751b16fa61f98c2b3d268855bf1122`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3ebd341bee73b55fad9d9a856b2a97e35da1a420a13106a11f50b2e43a1b77c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `715b7985dc4e430ae475f46d1014fb63d177e992ead15b6edd10654c4f8a2f29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45293ef7dfcc8b17212ca333847b69818ad46ed8eb9a78ccfe062625065a83f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1599ee8763acda3731b200b0b3a575680e992e8ed58250905ef394cc5d5dafd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea3830e89683fd6fc971abb8bdec1656ac4d8d7d140aaf87d0cc6872adf0dc42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca8a2e68a906aad32a5bc3c57b143934b9ca98e0566c10f97a3463b4fc02a54c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2b3684cf896414bac776c4af7096cd260dca572e3efb19b48bd7031a45088ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `823446f6a0f25c8fe14ccab1acd683028ec32e4082f060abe96d4cdad2bc634c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4891f70bc62d868086bea09e17aaf04c1c8d653f6e4a54824714565808f45b58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19e2a7fc58265de639d5cbb8e7d5dd92587773ad06eda2f6f368df89bf246d9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d0a1822576304047ad2f80e910f4c1a9a250ae95a3ecbe6ef8d3f93fc974e41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b96d5284b2260510a13039cf23b9ab1aeca40be4417e2d39abff2c0520ed7aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d842decc2539487685670d09e7b68eac9253ed5e3731a32c78f7470a1e3ed9fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07f0638df5948004992a4ae4387763fec7b11f19fc5779de2ba4c31c5b9a33fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdabef54ca7f013409432d7aff8a24a8523839c5cd0cb16c50887ba853e67a93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3255eeeeba7653ace13da4f158156cd1c9ac3b2c0988885dc548a413d292f8c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `696dc5d1f8d958dd0785996405b979a868c6cf3dc5857e79cbe443306c174c65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70add103139c67ece29627befab7d67757e041aa767c20d5a5466df21555b629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e90f677b555a811a11693e02859ef82ed48edde75c5ac6cb7fae5a989dd63bfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `878a05993a0e7e9241cadf0df7fd340f3278754f428aa4689f93b4e9ad0f6302`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbc433bfea79eb16c947350a23047b90d7fdca4a57d745b5cfc435086179fe02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8afc628931617e4525a5dcefe4f4a157b4c8061e7ebdffecd9bc3499266460b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cd24a813a7153e1575b9314d809b3d2bffc77e28897e1f12c9c64fefd6aaab6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2797640c461f6460d57f8f01ccd41a7e54cf733fe098c2c0188bea26ecf40eb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d217008a958ab09b5c3d09b5f9e737122b99018b2c4a3bc38f851b80d91f8e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42a68fe114f9567746803618df90f518f878fa2c06b1c932408459ef0a3da9cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `755e1309b847fe8e5c66fcd94cd252b8f7f6c66289796d11a1cb074a3c52e913`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b34b3b89f730db86d8a66915226a0fb50bfab581bcb66620d3c94a3571ea8cd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31c507d714c3b373ae36605511ed7e65ab7e216912b3426fc4db180738caa661`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f5009dd06b3e1c34b28a8a2fd2441f9dd7a9de30e9881db4ef641b3b520eb6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `495cf1d2e2df6dce7a14019eebbece9c30a1d870c4ec665886b71675a05df156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9605cb151ab5bb8c60de1fd08174c5f3fc5506576b193f0f9c8f573b9d1b29b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9724e4a54e9a1ff1495580ab77f9743a9ac351a9d520324bd1edb8477fdccaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c64f9be6363077070b76885182cc6b6e8fa6003cad4b60da827b2bf1a38b105f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66c1b79d86f37593339ca565eb1cc5dab24277fa8c354b2c328eab0881aaf097`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b7f16248d172e3a12dd5481223fcf34d7608d31acdccd683e6a3f24cf8fcbf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2c19f22da9ef21d04ed1d3b44489da3e96ec97c7380df90c4670a4c4099dd52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dbe5ab05ad642b222764ec61769e9f2c7f0f2dc2896b758036dc81f0eeb40f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40afbed7be49368cfe82660b7013fbef313b59fa236ced8067ebef0c0a104411`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a8df9c6a019ff559a3dbe4d0a2d05741866a49d966b114d0ef3e818df5d3288`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a724fba56dc55caac9bdf1cb074e1c2bd54df67d170e17733d8ac4ac0e5cb03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `206e78ed185fb472db866a0f6cc272bac4c7b13899bac824a52fb07145d9258e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4736a24884bca8302cc57065a368d01855dcf41356f21de847fcd87ddab361c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c1f3d2bef56631e72583c9cd0baacabec3273b06209f0aa949123ffdd005310`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ca9b3440ec86c99242e56e31f548076e97206c1459cf9b198f46128eee54282`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30b96d9142cac81b5a7bf42a1d9854338335a1b2a6ff406ce3034b9f0bca6a85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a9e8662d932e12f5b500373c0ebf7218e54d723f8fefb4e123a9f497e7c5103`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4428ab0c964dc3e77e9d78bc17015707e8c46546a62261c30f7dd6bccd5b5013`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edb6b62eaa3137267df6b397bea3df26bf4e25c6f006e7123b6af0fdfcfcad0a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb8f5aa5e8aaa990727842c272e9440f002ab0be301594a0fc475ad749624849`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1611b35aed68ca5fed4e0dbc4869f1bde1e54c7f835e34f236ea00cc6abf793b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f026dfc190f5eec356f6b3f8e5706ab566c7ec8bcfee874bbeee5b4b1fc24e3c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9d64cd1b41795909a561bca6aaca5f80df137367ee5bb34505bbb340185523a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec202e8e288ba216e1396406e2e19210bb58b6d4852e4a836eae4e84dccb545e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `40208ffc736f018e59f4691270bf71ff0647554050db438f6780d8498646ef7f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eab178fad7a93e6247fe5be54e9bd199ab6196f8df38fece4d4ee6788f82c320`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5430f2bed063cac1d1557b50b67ae459370b8c9501f064fa7ff23cc99e80a771`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b7b937b825017ae90db08c96b5097192478527600ff612fd9d39af8f13c5e68`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6d0e34b89154c141656d0846e7eb55cfddd13478e5d4baf4f14971d25ed6482`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba99942b1c4871202c26575abc0a939dfed57e2afe18a35b2f828fda64b05895`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `093b712c0ea17197a5177100f2157fa4883df6a5c21be0633af6dfc526c13971`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68643c4634ebf619e22c7e70a2855466d6ec1d7f26810d81733bafa46ca042f9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `825152b799c1e5bdb2dab1a5ba39a6177828bb009315f0451ae5e6f2bd8418eb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `947150283d7ad51eb33e74d79d48c06eb7d3210c3d8aae4dc42c416013e6dea0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a4c3179a73ff1d7b46fc93f50ec2f73fc814f0b24425f38f9cae6a11783d2ceb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9db3b53386ed90b1fde247576ab73e7532b0288a0c25430a45fb1b6277e6e4c3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a4e3d5f86b9360fab6fd4710eff410edef551939d4bb4dc808d0389cbae72ff`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd7bd1cc092b85f879d5efa2a1cb493c3022e9aed19622ddfaa20bce55575e4f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0faa8ea7d1c2ababafc7015d0d89c45232797ea31a6be5c1fa2296c9125d4acc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e9ac3613daeae8837cc555f3fb4dfcad56d651a0a66e1b798c31f98495043dc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f1548dad0bdc830a20bc878654bce9fea4732f730a5336dcba39e94acffed83`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e776ffd25312433ba82d25e15a9b528426d4888f4762842e56017bb6765b4d55`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c4ceaf33bccb6ccac32592f400a7948904848d6485143721383ba1ccb0d2b9a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9064f44cf1eee090e86050c21300275dce50cbd8db5cdd2bb3470fafc5016791`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d73932f4661e3a6ae0dc726079c6e9fa6a0114129696a2ca918756c071aef165`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98de1b2adf9dff0578e8e7a9469b5de2d02ddd420626f2dded36a87c2831b11f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6c930b8c075e25875bec182309f40adc1e4afe976a49d53a1ae8c463ad1a15d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b84a8821425071a6e932d356310848c6325eafaeb35cdba125d0ac560d2b151`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f915a073fb1a127cd83ce945c30ad3c7402d1315ae1150bcf3f0f4043e94b28b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16ad056999e1c78c227117bd019028277576e1375b781fe5f3db327f8583fa93`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cbea5719b8f302e2eb8fb18b08f7794e493ff496cdd65c15555f5450ae44d213`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b806b68605589dbe36efe22f624623f057b019ae32c695ac89c5818a2ad1e34`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bd2bc341d4904b3c2a4a18cdc843446609c53bc6351449625078fb8a28384683`.

I checked the private Go 1.27.0 implementation in `src/math/dim.go` and the NaN constant in `src/math/bits.go`. Positive infinity takes precedence over a NaN in either operand. Otherwise a NaN yields the canonical 0x7ff8000000000001 word. For two zeros, the sign of the first zero selects a result that is positive if either zero is positive. For remaining ordered inputs Go returns the greater argument. The Lean theorem uses an unsigned order key that reverses negative magnitudes, preserves order for nonnegative values, and places negative zero below positive zero.

I ran the normalized replay containing `go run difftest/math/max-generic/check.go` on Go 1.27.0, darwin/arm64. The overlay invokes the private helper directly and observes exact bits, including canonical NaN. Go and Lean matched the order-key oracle on 576 boundaries and 20,000 inputs per seed 17, 2718, and 65537.

I ran `go run difftest/math/max-generic/review/main.go`. All eight exact-word fixtures passed. Checking NaN before positive infinity disagrees on two fixtures, one for each argument order. Choosing the left argument on equality gives negative zero for the ordered pair (-0, +0), where Go returns positive zero.
