# Independent review of `math.isNegInt`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/IsNegInt.lean) · [Comparison](../../../difftest/math/is-neg-int/check.go)

Evidence SHA-256: `9d3c37bba1301a46cb8679aec1d9d3aa14a51b2c2b73f931cabb79abebf2c67b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0cbd3772af944ca107196108bd13e82b15d158cdc7769e7b3f9c6d93a51c36fb`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4d93428cc622deabc284395b20b4af4e17af2759dfc7455c17ba8e673df1e739`.

I independently replayed 518 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 with Lean 4.35.0. The registered control passed, and the scoped evidence matches the isolated files. The previously recorded execution profile and reference limits still apply. Previous digest `f6a82dbce1822174e515032b65705c2cbd48161e82a7e3e3947a207084ba150c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65522f99ce861e30ee748d7012824aec4c3a7bf1e35446bee77df806c5b9d260`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e4f457bd47e86a25fa322fc422a212614a56a1fb8adeb261d03dccc7af9e0bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56e0bc2fd22c0211ffe8519627e055011c5d4125456cf285ad9be4c7e57ff871`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a0dc0635038b60af19f927bf3853795bbc201dc396fbe543218cf4645c47a73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fec558d89fb9a4b069b87a000b2cf226d2898faa03481b8d971a049070b8e552`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75da53e59f463054e13eefa45a51bb3eff7bdf291033c2bb9b3c00986023a390`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8963b1a0ab980752aa2f15ceab73c32b1fa0687c5624d0a80701058d8a864e22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `503307012f81407eaa910acad2e2c01362a41909571e15db1569289dc2c9e454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eb066ed40d65f17102182e39ea2bd95a21e6b4b7e63db9a64bc637094904db7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc10fd9d35a94c397218714fce753879fc5cd16bbac1f6c89d38593c29e27ad1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `077c2e8be701762c68eab7b2a9b16da3f7d846b64ba9390686d2024dab42f69e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d492e88e9297d394ca1fb99404adedfe0a06726378c9a256987a1ddd5b788d1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c015c0336a7d7ae4c2ac5d3628d778fad42b1580a8d50dc52552986fb87d87e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac0efd6ad82b18765b6851201a9029288a449421767b90d01ef7b8bae2a6c13f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70722d9a10a5b725586be07b5f8bd299954df98419f13b7dc8160892e3947dc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cc719ad416aa556eed838fdaed2ca4f462c6480e76245d9916ed2bfe2d174b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18f4c1c30b56072d20ace3cb5b466f81e490483cb352ebb39af21ed5edcf65ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `038e9fc008cd251ac891393092506099cdc5d17c1b6ef8206c774fabce69d273`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0582727e467b5dfcb77c54499ab734f0b5fad36b28fcc5b8f54a75205faab652`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bcd08a3c1b9bf7cf47003be5cca23dce58bd242b14aa39e29da1307108f1952`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4834d709d4218428e893fde4b60659a11cfd4faa3bfa8eee1c79c92bcd05b5b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a3ff7bde92226cb0a1f0c6dacda9bfd0c0f5d9586e757832813d582aa7a8411`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `accb002f150d8f9a07ee6082ebcf42f6254f3e58fae418b712921680302f9243`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65fb2f289c054787c863bfb25638739119d9c41defe9f0327f0a1fbd1d8cd271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45c4bd17cf64b972afc0050814168a611f1f89cc2da9a5e8c054645cf74fa3c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de7dd2b3f1a6a35d290eaba5ddf62b9e420790c1bdd866cd88ef86a4acfa9839`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c26d0bf220ddb89e69826501e6467a2b32e3c620ff38ecb5215d7a190485b253`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67377b39ce395da0e399c50ebf994bbdacba0ba03a1e92f8154fcee6a191ee66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d69e9abe5fbfd04a363afd1bb66da4af4e2c2676b04664d1840f2f7c70f4087`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0207ce31caa82c274adcdf40226b4979ed1fe5377af3dfc53319eb661d3ec75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faef8f5aafc9c3f30589aba9c8889acb743775a5881709670d0fea6b00547bf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a73241ce4a5a99d2a4c493eaabb672c910a4d669ac977f7cab9c652817eb132f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78e91c3a6d2bb9d963aa8f21a248880f8b9a7864678cbe20323b3d8d10210617`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `568888114bc92c14db5039064adb358a54fd448819432f363571958eb03ab2e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a98348a77b217e3e374b7b83d142127eb86c330fd7995e687cb39868fa2481b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fe0aaddd87d3c08659bcb48e9e8b9931b081f47c5c2f6b735eb86867412b70e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1db918516d210067ce62000edd8e7a5a01579edf9b6945f0df1a8a188dd372b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4c5cc7643db862751dd96789937c90e5414d26bff1ff89e557b9881bfa8cc02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecc34e010cd3acd035e409a36ffe3cb97686ba45eeebc883930b8ac10ca35299`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13a6e8bc673a7f93cced1d1fb9641449443ebe4097d470e86f15b1f312b705af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8a8170f4a29a5a83fa86a41e1ef72c15f972c87d0c0fdf4c69b6cca64ba3756`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac404301d27ca560458900af9548a6cb928d24da43a0e126f8de28d9501098e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62040b4b921d598acd5a8ca4fc6b6f78c6066b03cbac12b4547caccae3c4a597`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53d5336577cd035fd6932fc707fc3981f701b8819e30ddf7a37ede116b7e1c92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a53e087f9da2b1f4d811d9315ba569d1eab5f3f6275bfcc9fa2e6881f682d3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `583053e5a405ab7138bca4a8bfd2d6f6de996a931443b90d8538de0a828902ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d64f787a8d4dff779cbe23f09a168c25e267990a4bafaa5aa60df74f3ec54942`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f81667fb95e8c23d51a23406b4e8261a836eea2c4c0564f0701e94dceef3e2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9415d0ca9e503093b0e633c0a7bcb3ff2c8df961d302fb2e1577937d1a00358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b9054f9621c5700f7fcd4d63b6a1a2570b014472f0fdc617f864fdafa42568c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98b4e39cedbbe63fddf2abe50c4a42882a88783f6b094603025861535118ff32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93ad9bcb93f95e257eb80a1e882e486ca78befeadd7d2ee6aaec8f68ed014a7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd2fd5688ce1cd8d2e1a38b87b780be2f3376d0cf5c39ea4e42468df776feef3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9281414c7a2b1516885864f5e8e8d51a23d2220d6f619064aa77879edf39b59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36fe17dad4bb2fe3383bc2afa83e1f721e7a420de316caadaf7054a8d8ae8634`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73e4f58665cdf4874443c27bbc855abd2fc5a8affaf972b8a3b9d5cc8bec93f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06e1041aea5ec595c292b23d1890d8ae0bc3d283c849113d1a18842dafd6601d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1baaa9201c382d3a88be542ba17f741641e9facb0e8ce84c56ed74533402fef1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a73b8299e3118fec2a797e39bf59588cf2c0391c9b66b11bab24bb054ce05ec0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd69347b303963f33b357e698dfd0543de6a570db2b75dd645ef51d0f3c0b291`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4509dc152c548e991815ba6f0d1d3ce5fda0ae3c0018828e7a99a270659ebff0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d823fce7f2555049bee2451ee6306c8f234d126eadcc85dc72a3be13392f0b9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5177141cafce5ff4786fe7713a5dfa4fd3428721577c7665cf35b3e6d8484bf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c028ba86cac93ab373a7fbb68f93b7d1a78ee9408e6562e37a98922e0641d65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd726a2260de49e2ae29fd853ae86b88486de1e2f90d0893007fd2e904d89ad4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7aefae31c29d966082d9851a7d94dadf7172d9cbd03e4fc7407f7fa199cb722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27f204c21fa3f33e90178a918cc0c21429bcad810d02d7b598911502121543eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6303cc5f4f4a182849b0b5b4a22a31adc7e2502fc250088456eee1c37a46da12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a942d4ab4501b8167ee6cdba8ae93c4e33c378e21dbd4728333cb176a1d41140`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `940c764aa75b0934c99963cd4c4e0f73863cb605684390008f7757fa38f1143b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48324d0881db3b6b025c112656c4547a520e21d3e4b7ee897142c2c2e79fb45b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16c42187d3f3788f12dceea992a3851efa812f5a6d7769975e8c27c561af83fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8841475b41b7a129523ca5079f76fc6f64d061a5c9e8334f4c40523193f18f96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7e7c1bde58224c81d24e484d01a2cffcb92054c77eda4d3c3145f90f43e744a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b3c27f492adcbccfe45e5fcae11061857098cda28f98ff33bbf568d8e473174`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45e3834afab8584ea9159a20c56a859330d981ffa062e9ae33b5cf5cd1b9b65c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `244dd0f8bfccf443ae0247db8c7e203539dbbda671b6abccb06c40ad21a2ea98`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30cff98ce9723669ac41cc5ce0099b0223c5c1e16bf1bce26c7258da2de2af3c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0e9f35ffff52eb54628ce7f0b5fb2d72ed53382c0e3e184d7f8818f498c094f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `567b6408202fce9119e2667d65ea6ed9cb5381a3e041cbc708dd5030b4d5ac25`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28a3f2c8117f22dd39ca9bae18b767629092e0234375542e47827925d5849381`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb5cee76a8cc72cd48a3585b34697f00f66a6386fb3575f4bd0992d50326372f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98d75f3c598d9e99cc10dbafa2e38e871211dd63adbf01cf3832fcb25754b579`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88b2b09a036ee8066ac0c47d5d295e12e5dd059740ff4b41b805d732352ba599`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94be4dcdfc44ef155992b2cb7eb9aabd3c1ffef27d6eb5a5ab63f1b2d1686a78`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7d25b417b447ce35dc53bbbd40c4b23beb99874a8df5184a29a6a4307f270ab`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf2eea790ad5f5fc024bdb596160658af15a8852876e0ed7d37b82f90e6c2290`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `467ae6d9eaba8839ff61231c730c30d9b7f8e71b08b5527bbc41976c29cab542`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1cf046925415d924c3fca4d130eae6be4e2317e9e5b3079dc0684ff3955c018`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6028695ef1a5bfaeac1cb342c664e4770a750a9d9aa0ae101c214622908db6ce`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7b29cbdff445311e5af516d1e96f5d43c0ba564e98c770e9cfb0536587b7599`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `776cd2ea59c1fc740a514c36fac98d6c93c646f86841ad2fba20b082649b0126`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6799ebebcd8b2c07d041f2e8db548322dca891b0543eca0c5afce55212fb7786`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `75905b6a7e2592b3813e542171c3581e27106c9e9c03245f9c6bdac510b6d582`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0cf1c449ae35e821f3b1126d4c0259ec5dc75f7c54efd3715a8d7f61c51ff8fe`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `507adc11c3737db3571e2d3a36c889bdd59a7cb02e77f30c6a6615b68e913790`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d4f4c11537447447463b76ae0ce3b519881b7c07495a7e710de1594f4b3520c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24c0617edc3821f638d050974d21a7f586197ba36ccdb5e35d1486922556afe5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9764359182d5c1d82c2e869985ae836a1dbefc00968c57166dccddb0178ba2d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a52277aa65d5ec371b505a2737a9e3fc99685a3fa2fd7c4be784a6246bc5c5c0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45fd93425bd8f0f3b831bc74b654e16154ee0b088d06ea147d0f3777b996c721`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `314d786a58daf438d18811151b04d9119195c06990822b8378bda57adac2c982`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `77a5d391df8bfa036b4c42e2e8cf77794f73df5c54ccb195f7321412ddce0e26`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2fdb96fd4df7f6cb7eb476334c79f5ae06379224c3cb644723c361769e05a336`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5807be260ee5e0e2b54b45c22a535c38196040bde7ca35bdd59e39e42259a1cd`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ae08493dfe125a33bf5b4fcf0ffbe38d644265c2618d95df8c0d1b6a0ac7ea1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b7ad85f4166bd10e38e8528ce29867615654dd6134c665063cdd3f89cfb9f58`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4267816f6da54e8b8e5b020a0ff51a902c8f64ac776357c084f866eefd8d24e8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `80c3b21ec86d053be33dc4f9fad413aedb75726518641c2c1ffdb7df40461627`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4e5ac9cc948cbf2115c4bcd75ff0fb788aca18de0a45f7cf94b8d212cff7afbf`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c9c65b1d7d1831d94072a2cb4ac37af63c9a53b02ebee077c21900dacefa4b6a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `568269ea26d9030976992da864b8eb5849d7d12c553feb397c11d2d24e2595ac`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ca061743dd131b95edd834fff614ca9441090affb0427005d4bfcb643fec3bae`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c8c0c40a01f9554573854957562f493541fe8f441d21a2ba6fa25ffa785f0736`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `86dfa3453bfa2f4fda2edb30c9f30fd140242dc5dc0d3b9283bed5577047456e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `957688a61a9386bb954257151d987069c8cf9afcef6f85ec3d58906a30ec080b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `956c71c502a188e8c36d71e8a07abd8cb956770e0ad6f574cc61c9ec9f58e08a`.

I checked the pinned Go 1.27.0 branch in `src/math/gamma.go` and its use of `Modf`. The strict comparison rejects both signed zeros and all NaNs. Negative infinity passes the sign comparison and produces a NaN fractional part, so it also returns false. For a strictly negative finite input the zero-fraction check corresponds to retaining all bits under truncation. The subtraction is exact because the truncated integer is zero or its magnitude is within a factor of two of the original magnitude. The Lean theorem expresses the equivalent sign, finite exponent, and zero fractional residue for every binary64 input.

I ran `go run difftest/math/is-neg-int/check.go` on Go 1.27.0, darwin/arm64. The in-package overlay passes raw words to the private helper. Go and Lean matched the exact rational oracle on 518 boundaries and 20,000 cases per seed 17, 2718, and 65537.

I ran `go run difftest/math/is-neg-int/review/main.go`. The overlay control passed 11 fixed cases. Testing the sign bit instead of strict negativity falsely accepts negative zero. Skipping the integrality check falsely accepts three finite negative fractions, including -1.5.
