# Independent review of `math.remainder`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Remainder.lean) · [Comparison](../../../difftest/math/remainder/check.go)

Evidence SHA-256: `d1994951b55746f2f630f9383a1f52c74ca54ff5fdeee6fd24721df699947b19`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a0eaf0ad75a078387f6dd642c18e17a721485414607a7eb2d752bfb09d749578`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `72dc7f3cd672657334eca359f9b30566403221241c56b21b6115ca4ce8f89136`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bd6b54dd79f2372be84faea16f11a46a67d12339799329660077d83b22eb6f74`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cd152e07f9755fb0efdc571e22ac98ec3069f0283a3aafe6c42fd1db5e7c8782`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ff57bf490550817fd3e5147bbe4c08fb3ec5e080fe615957af2eca7b224a9d43`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0462c2bff04a2498e0f3d21491fecf42b6d4a76cea541c354eb468d5be2a42dc`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7b9f5884de542c702f26cd7e6746c8a524657d291540a3682ec576fea824b6af`.

I independently replayed 2,809 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped source and model match the integrated files, and the profile limits recorded below still apply. Previous digest `02a6d5c7e6bc611f1594df357256e2ee774c0f72cb6ba31144c58ae80d2e1b0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f44ca55f55deb756902bb06579fee52a679a583bce30a39532462f29f53debe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05597a5e60d7c5c15c6810e085c152f01d9a350de2edb93fd316b66921c51f49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e56fbd614208c9272f5646ee439dc5dc013ed3a392a2157f074447f0964176e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caecac15a50ff86f9a8df1462465514ee44435d295dadc3029e6ccb027bbedb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `478689774de98b4fc04c2ca20f068329f47b9dfc6e864bedc68b592f6fa39c82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8168ea9fbed4f7835e8c933438837b03b8030714423395199e53d7b98121040f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e07569a67c60861876c50c782c37469a25d9ed42ec9cece168459bd669307aa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6638e4b2f34af5aba5ca4f38e469f7ba4e253082759aa36173ece5cc8435d1a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca7cb13a68c01dc467dc9097c20d00d8272bbf1ebde18fbce421e4e0e412782f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45a24213c11cd38b56bb9fd1627ebb6134232aa2f9393388a8308486ce64bcc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26ddb719707b4eca51ea6f83c50a2c0732585b7c3c90940cb77d8aa6f3a4a80e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `510720d0e6c4be47022c9d212b082bc7b896e842084941b8c9ca26d5e03078cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4e581d383d3695d6081d155de6f317c949c7c846b626377a412e6760556b54b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec31037ad2e6fafc7948a6a4f501264537820cf9987a31f52d6c7ab84bfc20ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c699ae1d0836d13de8d3daac4d88ea5adbd34794dbdd3e7fc554e01f1e29e30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a79ce80ff539cfcae321a05e4111836a4c971d3d823f62284624da2f38c76617`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9025da8c38e4de782f4fb4bfdeed85f48ec220c5df3503b634e1d9fdc92a5a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aea692c9e3da66c2b45a6d9d576975ad4d84eaec988c03a6699db687f3a5111e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faaff89aced3477c635e25f256688bc44652dc559259b06d981f4b8300c9ad97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7c35a380e4c53fbd735d067395f1f920b9e2cc04bdc5fcd645fa646c2d452d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc4dc7eb950a1a91fc3b5573f3f63b0289b999fedad85ba74bb23a49cff325ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc87c106b9a9214fa43c52c56f9e72d3f680f74cf10b0f4b0af84c300c030f30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `635bdfaed747f36b2382dad7916406c434411ad7912c2586c357d05e9d3c251d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `914f89e1da80b1541c3b127f09a6747732856cba5e67adb96f31ba61a2069ebe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91d4bc037df601a4040665c398697ceb83e5413f5d6df79adf9dc08dc6a981da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a422444624a8862c3b600b673e861b7cd010407a58ec5f1e6b9174245f6e9a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b276296b7e25c5e8750b6574b22445dfd18c843892eeef24d89acc33af5401e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f45a50628b41d0d7b50068d87f4e208b4701790d74ae7810e8627448bec21f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e9ac47fa2c24dcb9c3ad399a24680147e0f53dd1e30401755b0802724b9bb58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff8b651fd90d1e70d89d47f77876312813e9d3117ea5abd900353a21585e443d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c75a85d1d38f3422e397998223364fe09f2f74713e9913d7c03a5b05894b8bf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9602aaad5730a4fbcf1183186fa126a60af3aec39a3e61224e37de21027ca7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `706b0a64f7bb4bb02fa8af4534745f169418bf7a007681fa93da6e69c7017316`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `990421d77ef16cd48547e5faa0f7c25957b10224c51144d2afd169c09e5c3009`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `396b5b33efe3912f6a33e63a070d8e7280ffe50ddb5c1f99813244e766506fb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab969e8c0bef8f6dc00f104e835ce60520ea83d8f2adef470179e9d4f75799b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9285344cfc7e35f4d2b1e99135c2f344bb1953b3e52f5ddad422b7be5920bbc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `499ca3941127d8095223639b44f54d514183cbb2225cc70249dc416df32343ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63082d4f6d6449df8b7a5bda94c887dd89bceda4925110a79c56e60462116503`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `804882053e0f660237830ad10e5d84433656fae72d50ad9e7a3e5eebf4ad9e14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd1c523bb2cf02c9087454ae943543b56b801f31666fc6cf44521f99d081943e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcb75f3e1a780224a0230ec3f9e75c3a6351b39129239b4e17933ec1477bf55c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06c2dc13de2b4c2eaa435b49a86211fee1a03bcd53403552b97fa4ca997e309e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab680a9f7c2b456a419e58789282b150386c59b87d7ed1e0884601170b1ba78a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e5f8f1151266b3330f0bc52ac21b3dcdc8272937ca7cd61a16dc3bda65e3763`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc03691ed5b371ce21cd43589f941c138701f55332953c65596e9cc6f6002492`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1443f1cb77574eae2593d2ec1968b6b6d506bcae2fc0ce8629a212521042ee9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `725994cee6ec5d969782311e19dd7486794f2e74a65c5d21586d0d7db4476d8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e67fb52703295232da1e221e8a2d4103c50d8e7bdffd5d211ae95d9e1af0f4fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `940b7946af5d968eec63434a2aa4e2666a051799b431e709451c324f73e112bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9dedd67b8c60224582e9411ee4831528e8d4ebb7c3f38111dfdec33b48783d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed0f1bbbc588cfb4a3e39636b5738b400ab710ed047cdb9c39bea4d4e0878823`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c7d6765476e0388b9c9a4dddd898364807f67d5115230dcafa5a28ca10badf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `273fa4f33eb4986359e2992e77275a616f8f2c912652a520b695108150244bee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62c0b5f0491dc2fe88bb603cfb42b16e0e6739b13f7018aa4d78d9c715cd9fcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `899ec24ce557cd8a7c74d87efede587a91cda5e03da189375059ab7346063da1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51f4afb0662a6a671f44657b376d6b5cfdcf436776e5a794d858bc4d8c8acbcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da36a91618fe2c9dca4f2543fa53c80c161898e14cc48daa63a26a2e08175993`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4eed7b076435a13fb2bd660273cf8a81ade850763900c1da87b7791ae26e0ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c29490391afd6343b69d2bffd50b92527173a605393bc865f0dce9f4821b774`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d6673d5b94b8dc851d1265b36db0be9573dd7084f64c7364aa9f222db2f9c74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f80cb5f94be0678e885847086d198a06057e4bd0af984a840b2de03849fa7ba0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dec806f8919519bfe4ed24ffe68d1b2b01434af9a1fda3f3a3cd5acb797b2c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfb56cd770464109b359777f3199888e9885f2dedcc7b33ccd65a05e310bbc70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c26feca69bfa95bc13117ad278d7b1b8c1f005ccfdd0736c111783060d11d1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `214f9561bb217aacd20f4ac8618eeb8989c57792d48fa32e6738113359699717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6336803dd9955763c9a25bd68cef26c1ad237b3d15bdbb65ac64e10138ee1494`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7242dd8c41a446592e818c774b2e19057125bfb964a5ae8f8430990fb1bbdbc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9abf85ccdf8fe181c00c75dfb641bd827d867eaed6fed21a8892f0787fd2be34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f96144dab52e05afa5c9cb0d198ac827d834d347bdba749eb8567747bd8403f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04cbf24abfb4e66eb1b55db2315bf38f8c01c3815a7ef37adfd86c824ba3d4ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `392a6727b55dcb55174dbd8b56b826649bdbb55602ae1342004973503f488dfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c1e1a73f4f536c2bb974086bf39e1c8d120d9f1282462c2282df13472ff2c77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3660d1750d29221bd958d91626cad542b18804904b97ee02736dedf734226e31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e12a3aa63c741d80e08f594691ca7fea09a8316bf975bafb3e4d66fb549835da`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b77f9ef7af725676cf01b6324d2c61f916ac7908cfae433884cceccbec8a0de8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f6b0ff575382b25008f27d415bf22c239bff49bec69780c74a43154b1157a4d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f504c40df8e5bec4ff32580eac70858352b2b0e380f7e41c8ad5b4ad452d526`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54f580e580630f48c24f1a7f3cf26fbf3dd895e0b2fce8fc05dd175f5db71de8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8658f5348c2656276a0ae5b4acdc81d84a9bbb890bdb34830eed34a84c799db0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d96cd83e92e9eea499e6f2629d50d9b7f34212a7caddc3328c172ab9a1cfedf`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `817b708f380f628166d8d079475aad63cca429b9e26cf951a7387bc13254b8ac`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b68a661c45c54cc862ec174acaa14697bdbd7cba9e83045b2a8a84e59226df7d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd0273e40fc46f0e88e679a25d5f0dd8730359cd3522a1f8dafa3e45d9fa90bd`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b584b5e0841482e5c87cf2c1722f08b687d1ec85f3076847ba42a0ac820dbc8e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3faf0e7b04abeaa0e2705793253c3d27d46ee920eaf16fd763ba92119717abcf`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `865745388f8eefe8c4d115ee6fbf9c8957900d7e62a519a2a7aa838a466403df`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da89c53efdd3349a72a5225324afb3e1ff45d6f3cfd490e85bedd50f0618265c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e669b06d05dc7da5d3de06c7f8bd5ec586a13e0df520cbf22b6e4455131cf2ee`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63ddde3d27667dbee7c3e8cb46b29397025c8520230ed6e95d53fc9f264a5ed7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e3cbfabce14b262344a5b20bf74be1ca2a20882d89800866ca7074bff05aacf6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cb025c4a34f689eb76550b9e0e9276d2303dae212f11ea8d630cba8aa6f86d5c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd2675380d7fa76728ed083594589aa8c08262a6fd3215a54b9e08d394b14588`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `380f9971b2939e6205c197bcba997169ba6dc82e2d093716d01a9abcf92be88b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa2923d8301417d636de179e967007197a2736779b6a6bf5e48d5c07c7b15ac8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06444b8c9ec0480787f4230c1a98e02b791c620f8527859a040708d815fa4af6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53e07780011203bcc8e882e2805f1f22d681a302b49e1fa44c3b8bca3db453fe`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96e7445f9e89e50d97eed7aab32c89727c6a1345b8a39619f60acb53129e6266`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b8f4c794e248abd1d7745cbd44f2033798d32545a8b9780a7a68ce643777e4c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d423c9ab9d105dc9d1f7168d4706fbe23aaf4288db4e531d8ac87bc1ee2ee8f`.

I checked the private Go 1.27.0 source in src/math/remainder.go. It handles special values before comparing finite magnitudes. A finite divisor at most HalfMax permits exact doubling and reduction modulo twice the divisor. A larger divisor makes twice its magnitude exceed all finite dividends. For a divisor below Tiny, doubling the residual avoids rounding the divisor's half. At or above Tiny the divisor has an even coefficient in units of the smallest subnormal, so its half is exact. The strict first centering comparison and inclusive second comparison implement nearest-even quotient selection.

The Lean theorem proves exact centering for unequal finite binary64 magnitudes under the positive divisor, exact-half and safe-period conditions justified by those source branches. The signed-zero paths, special values, equal magnitudes and final binary64 encoding are exercised by differential comparison. NaNs are observed by class.

I ran `go run difftest/math/remainder/check.go` using Go 1.27.0 on darwin/arm64. The test-only bridge calls private remainder in the math package and compares it with the same exact rational oracle as the public call and compiled Lean model. The domain includes 2,809 boundary pairs and 60,000 generated pairs using seeds 17, 2718 and 65537.

I ran `go run difftest/math/remainder/review/main.go`. Private Go and Lean passed all 20 fixtures. Substituting a truncating quotient failed seven inputs, including subnormal coefficients 3 and 2, whose remainder is negative one unit. Rounding ties away from zero failed four cases, including subnormal coefficients 5 and 2, whose remainder is positive one unit under ties-to-even.
