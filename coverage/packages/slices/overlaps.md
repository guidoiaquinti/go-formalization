# Independent review of `slices.overlaps`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Overlaps.lean) · [Comparison](../../../difftest/slices/overlaps/check.go)

Evidence SHA-256: `9c4449126df422bcbc4439ff4caae50211b5cbef84ce5900502f17f397122a38`

## Independent review, 2026-11-28

Go compares visible byte ranges, bypassing empty and zero-sized storage. The theorem relates the inclusive last-byte arithmetic to a common byte in half-open ranges. The control rejects capacity-based overlap three times and treating adjacent ranges as overlapping twice. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `72da9efa718dcf2dfeedb9dfca55963001d1fe46621b7ab23aad2ed28d67c1b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31a954224411a9ccefa33e4ae08630189d7dc21c9f030b4912134291e56d4c5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `892399eeb005944dc2d82e98bea6d8f2ea503123300abc1766a51ccb26353212`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0048206d8f7fd63f8d073d82d1e339a17788cf8ddc8c9a2e04fada3ead418ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d49fc1b54f60fe66368ecce7cce02721bfb2a4e7812184e302cda47b07960cfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb46b8bf4ecfb2a86a141de97a9b4fd4c82678b8c44a7f0847c0f0042ca4e8e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0adcd82e3996bdd6af67149eba87fc5a66eaac662a221efc1a3e589b2f2541d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdcbcbf3145c7cf001b6789bf729cf776cae58482e1ff623ba2e4c7142f94661`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b99ff0b50545ede15ce947c4893fa90d1b24d17e997a342cbdae5cbe3f19f849`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a26e0b253fceba04b3939a6f348f534e1e11bebcb0a1952469ff35150e2fc1aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbad45dcaa8ae2dd9c8bd23cc5e5f9eead24127aed42cb69c7c339f665e5a29b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a52d7267843e978dbadc917b05e978e91dcef427ab9ea4ee36998d68ee9eda23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f1b95916dece6254ef3cf478e64c62596fb9b29762082b61117d74c043bcadd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56823537db256ea10cbf7d0f9f7913669d5caa7fef4f1e892c5adb46b4668e59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7bb70d3ca5b421bf2155e49f8f5a59b524ea3f0b44c2f763475a950c16d762f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8523cc79332b991c2768b78dc9c8efdded10db1282d29f17c02bea73a3ad86bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3266e2ffb5ba25f07e96b94c70396050023841413ce81d5b08f3e882f6186946`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d34edffe89bd363c8e66e7710c96291f55ebe69eaafe96a3283c711b0f19dd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee24857f5ccc424846d166479a78dbdb1b2bd74a378894314c915490624d95f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efefc31e01fb79d024e505f465c46fc8814f1dc47efd2a5845e20c93a8c0549a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `662cf05c6caa25d41ca6c3f68cbc937e3547c171d6ec14297e40466ddf480754`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `185f531e53eb0a03c16a32093d2f9649a536e66660fb856489b9a88e12833414`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e120abb1c315e2010e685eb306c730d3fc449fba102b6b5761b38e6829d0526`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cf28f54049483317a82068efdd2190efe4c47eec645989686f35e7929c97278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30942bc39fcea4ab01e9b750f4f9853ba0eba7afec49ac8da6eb397858d1937e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3e26578399a1975ecce615d76977d18931cee13c5e393c91d7aa434832770ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2e05ba9ca7dee8cfe9649f64b8a06182c382d2738682a51f71a870fac6f7bff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f5648d0ee289294aeac4caa5706c3ae2a93b9ebd51e8e4fcc39bb679e71e7ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dfe68c1c2258b7ff57acd0c8d61315bf2eb8fe3e69c3347f29e4e7d01e38c47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e8e39df43e19e4dabc4026bdb5d4986510253c1396d664f67ab430bbd7bc5fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c96b29c070350cacf4e3a8f1e253c1cbc5d1d42f8d3160c2902edbeaa1658602`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee131bab28d544e0254b5122c8cc4c26eb6e370bda21974935f08c2d67d629d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab6211a8d972f061478f32a119353dde4542b3baff8ac80c12056b1a7e89267`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6160c95bc2e7a4e050fb9b031dc2f9ff595e5b40dee166596235ec425b94e8bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcaf645b233545fae36f6b270e304a54f57c19a3e49e5d8bb686af6573f2ea77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1ae6a387d7fade615964d57c90d485e412d04f9e8503a40edb9a94556b9bbde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `754226c6f07785075e44262b90a6b8a6931d6aa0976ca6bbc0650a92dc70de97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61800255057027b48447de6950c030ad0c847d8a4bf00bd4f4683615865acb7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6347291ff09b069ba6ed58ef344b1d7a408d99c21b4274f7134686b6dfedf60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f1e1ab7ec5862a1c7aaa6cb2b064da8fb6ca09a3421062be93159e18dbadb61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b12bfd35f1b72eb4458234485d93be355d2195c5938c2e86814f2f9cbda93054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75f05a77d7cbd504edc68834623f05e52df5155db628a2b6b75fd576cc1828c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64479c178c2597f34e0b010d895e76077ec2e96467136b7caad56a88adc9817a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea00c8d9cde25dbfaec86001a7578a6fe24db5740d5a2c4d763196bba837d648`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81a6af9af1e2ebc542bcd9f9c0910b54a173dd6b2b54c151fa2224b6518ece16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cf25dafc475a093963a276de8845b64c372ced8a347dc72dc8b85f325be9242`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a64731eb147a69f455ef08e4871640f9f406eefb2e7148f36416bdf9c79d234c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22ff2d082af9260fe7436d4e1674b00d058cb4e90d663479065fe89c500e4ff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9adbf26d01691a6db40a6dd27f5d041bddb186c213ad8642d1a324d268d89739`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78807d24b935fe14fb7e8484625c888abc8b9f60975faa50433252f3d031b9d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d770d7dcf3df1b1a60b3e81048687a17578fef427b037530b39193bc30902d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9116d1dcbf20615ea3f055e94405407cf8c1b070166a4b9169134b68da48697b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d38acc4f91fd47de7273c03c7779dfe8ef394d4701c40625a33da37e998596a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d52db183799c8ad806de174c46d805c4491af78a38965a4585605a8f607f009b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fcebae5512dace2412f71d195e7c849afd1f0d5b86619674dc00138cd135999`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e95e526d490b98132ebb5f2bf72e8866c01660ee3371a7482ba5541a2065d6b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bf6c3ca99725e09f80bfd361eb167fc4a69e090edd3ef91db152e38935b768e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `454cfb58516089683c311929a32974079e6c10f307ce9b455b58cd774df772b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a429c0de50f2c422f1c9b3cf020b879012f4c20af50a64935cb74be33e827b91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a759965ff6fae45c17376c256c02d1e9ab98a09fa1ed9fa468b9b4a3ccdad2c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21e0b9aa62549673f183b230161b0c9260911e1fa8c55fcbed433f7637537640`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c87c66e700bfc07207902ee36eb65359c6432460b32b180343a7a5e10749a4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3846fd431b447f75a29506068028c2dbf84cb8562655bc04f33b42c304a5c4d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18ed6ef6378b052a2e780e9e79c6f37320e38fbd001a47c6eac8ead6a80bb81d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61dfa5d926bff909eb3a52d59848862faae1dfb037034db3b6be0ca66d5a5e4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73e91fd5fa14d7a2ba9f52402acdd95fa4bd5ad68cced38c9809946cd225916f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00293a2ec3125d482878e3591f6eedc05de4a3dafef12a54c478944fbea2e274`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68450837459f62701eef5499d822fc25dcb79bd228be182a47064101c6f05600`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ace50ab07a56c5b803f66ea5f6360166f05fd839381448d0f1b7962b5d27e5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `877d820c340980acfbd4cebb91e71588a7d8ba813d4de7d475e4768184f70888`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2434273c2c64b97446a281df600f4eac795861bd7e7cc31cb87df4d9d4d438f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1478abab7e829f02594ba0dd2ebab9b6baf8f4735268833d58708f4859f3ba8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96da3bb90e21425deb46262bf74caaca770af66cf081b1609c5cf5452404a432`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d7b845c86c68188dc695c609eb19a4162dcf4c168c64cac56b2192c0005593a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c41bb6c54579a8f3f760082ff3916df4bf4dc512e089836223795fd5ab870474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3995339888116d2d2d186d2d8b68b2737a97e647acb891097717dd38492d5058`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `77e50158a5abcb6a788b438df4c54700f8c66b3b33b803f0473ebe771036446b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f81a1762ca8d7e5543a12757849ab3d491964068366e8630f8019500c1bdcff8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36fdbebe3c91962eb38d8b7de72efed5d54fed1aab8076fb1e7f6fcf9dd2eeca`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee2b1b5abee6e07414965bfe854ccd0dfbda8a8482fed68a2685e2b1e50e364c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f09960847a77f09fefce31f8e9a6d9e9dc93d8c52ef478d33892f704efefa25a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `75aae122ad3f0a8a7c1bcbc1cb81c2ef1ba4f56d9d7db5910b752dc098fe9c6d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcb4d1dbb5bc60b7e1e5e4731e228c338a9d4ff5bdfb061930f91a63afea51ed`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54bd21ec55154370015f40b1f444be84cbaa6424968f71d4ad386cac01a5db82`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f2b13cac01db954faa1cbba5e7ba6483a8dfff82b7a2d923a881b9d7333988a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `087d73588f05df06b3eea74db311dddc028b64b8b3c578f1d63d63412e0452f3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e94827ee7df3329cbf896ad7098c87be0dfb29076e1240ccb9809965607feb8d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8933ca7a70ce63b2d9f5fe1fb78c856dc2757a8ab5f6ed9c90545b24360409e2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a60757a0a45df2df2d4d0f18e26847a47be3b6708cb3391cd4fcfe1dff82d4ad`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64015bac5216c70dbd75d0cc97e9e6334cbdd6ca1782aa5d6c56d3624af266af`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a3dad2785ff28d4614ea85934a957430921c1b39674f3ae96c936aa62629afa`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de8a0d68527f306c41351a8e1f1c92794a30dc24cadb32014ff74cd9354f4690`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a68e8c9641daf7157203994a9e24b8a0c51831c5df2e22093fc8c9a8d4e5fdc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e75c59b58c107d6fb790452665e7abf1937b63314bbbcf298037909de1315682`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `041d3ade0f7ff5def2d7f0276338c1bda3e73289867ffe300af0dbde5e65475d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a22f31ba906ad0f966caf74db0c3841fd39d43b0b53074c89f413adece4d3a1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f1a808cac5f18ed867d4be613115947f2abf90000ebb85449d1baca6c49d5f4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a9d757255661125c87279d8f8f308f7bd203d6955e1ce407730eb4aa90731d3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66be294c17384d1de619dabfb0eaac744fe20ca9593f2fa5310b14974accdeb9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e0a532e8de893c597e80d457a829cf54fc38c4b058e3c4c0b2abcaf477d4cb4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce319cd1564dda361ef8085e1f64fa013b934a9a96f2311b84899dd79b2f2323`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f268e0ff054e9e5bffd825892c18e4a5fe6a407382b023cff8af70f2cd4c52d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `77808ef208e7b18d25521298a8760dc84e80a5ef466be8ec4101c52eea33bdb2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3fa927762664c28f7028c9fd4ce6b4b8b3bbd5df6415e5576cf5b08deab5caaf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a72700f1d06ef70653ab8a25924efcc0888e56638a0f495b5f996aa8e4c48ac8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1dc2fa27c10b978c875868a1fefa35fcd7b39a41e49fb8b32e581ba26391ba8e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70c6dd3156a28277333f49c2d4bbe8deb59d66afb22265297cb72052f339a29f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4a27c39a7606350cd719d58fbb9440c56fb3c6d14488bbd501c33df5b1ce960`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24896db748b208040380289802e34790d3c2f9ad9c37c4eaff73b634e01e9cce`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1800a34544a24b42a3b3485b91da9d6e038e426ed6fe0fb05656a4e0099efebe`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe3aa47ed0bfea0d0743b99f3bbeb43d40ef001358c02e7c09a035bc36c19e7b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c4d8c73f67510193f4097f31c04ac9c0745f75ab6da4a9b89737fdd4e620da6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af81128fc9351e9efe62c047f8a59f1f6d068821c81e32cf538eb05d21415903`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8aec5464c39a752a889e9b6e893a5b29d90e37cd16c57ebe869e7d69c3444e33`.

Go returns false for an empty visible range or a zero-size element type. Otherwise it compares each first byte address against the other slice’s last byte address, including the last element’s remaining bytes. Lean proves that these inclusive inequalities are equivalent to sharing a byte in the two half-open visible ranges. The theorem uses mathematical addresses. Its source correspondence assumes valid contiguous slices and representable last-byte pointer arithmetic. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/slices/slices.go#L454-L467) · [Lean model](../../../lean/GoLean/Slices/Overlaps.lean)

Go 1.27.0 and Lean agreed on 16,200 exhaustive eight-slot cases and 60,000 samples in 64-slot regions on darwin/arm64, using seeds 17, 2718 and 65537. The cases cover shared and separate arrays and element sizes zero, one, three and eight. The comparison calls the private helper through a test-only bridge and uses a scan of common element indices in shared storage. Equal element sizes and element-aligned slice starts make common indices equivalent to a shared byte in these fixtures. [Differential comparison](../../../difftest/slices/overlaps/check.go)

Go passed all six independent three-byte fixtures and the nonempty zero-size fixture. Extending the viewed ranges to capacity failed three cases. Including the byte immediately beyond either range failed both adjacent-range cases. [Reviewer control](../../../difftest/slices/overlaps/control/main.go) · [Reviewer fixtures](../../../difftest/slices/overlaps/control/testdata/review_test.go)

```sh
make verify TARGET=slices
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/slices/overlaps/control/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
