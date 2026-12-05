# Independent review of `unicode/utf16.EncodeRune`

**Verdict: FAITHFUL**

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 18 boundary cases and 60,000 samples using seeds 17, 2718, and 65537. The registered independent control passed and rejected the altered outcome described below. Checked the pinned branch behavior against the registered Lean theorem.

[Model](../../../../lean/GoLean/Unicode/Utf16/EncodeRune.lean) · [Comparison](../../../../difftest/unicode/utf16/encoderune/check.go)

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `fc12f97e3036046844d63a248460921a1271d3216930e2d4ea24c0153708138c`

## Current revalidation

The range guard excludes invalid and BMP inputs. Quotient and remainder establish both payload words for supplementary inputs. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 18 boundary cases and 60,000 scenarios using seeds 17, 2718, and 65537. The reviewer control passed.

Previous fingerprint `66bb6006bfe7e882ff0b6bc460aa70ad637b811b2e821c5ff5cee58ac53c7ac9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d2fb88c84002bde0b40fec9e7f6c526efcd11f1272017cb98f8d0fd8c167113`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11c209e7909f62727254589c4c302093c7fdf7f46963b59f70d9f3c831c6c005`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85032c825aaf7cc672c83e37303d20af5347351960fd2f4d7056730589ffd9fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7e8de4a6248915163df7682395325a5cf625abed9a4b364d375415f8c37e64b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11dd6e34002439fa8deeed12eb7cdfe7c12cd56c2ef3a2cf505078b91832a13e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `565818f45662bea6be0fdc24f55a341ebbca5f8b3e403dc87b92ba57ea3fb1a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7987d913697f2e3909356616f1cc45a41c469ca3ec9e2a2cd1d7bc10b0795907`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e77e6e40c4ff730b0cd1507a0aa6bb3fa98a93b2093b8e757c16f724a8dd2a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9c86884664dd1ca1f76b11c8f13d77a15e1f159bddc10b30fe7bbd946376066`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b45ad16cc3c42289e091a8466c3577c4e419b7170090db40e2b38a5f61833d71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3720ace930b294e85dcf3435b3f034763da7cecc9ca3396bde3657e52204eac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c258677cbfd0091a52ac929b209e81fde2f8288a01ac4f77f891bf93ed87d599`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `623e04d1151b9fda58b3b721a5d3ac21c70d50940ec279d4c6a3acc51c28ef32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc997d254ebb6b48cfb9488b897e800f6a42f86630ec31809b521128510530ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b52aeb6dd6ab055f407e9a7e6d23395283e2a30784eb11f487a995e658b218b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c79cf298dfcb7d07db518a0f16573fb5d89cceae4ad1cffa71917accbce96582`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `861de444d892e21134a92e690afc6ae2e8fd6be3e3e903499dfa01c9f27f28fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf40f0f347b2aa0386eff4a75710a92788510032880f7939b476c5684b21f89e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `609f370638826f08798398052286d74aceb55005d30c9e4cb530d78e6400b876`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43be9fafad33db2b1c6cf3c6c4751f7c80dd8ea744b820aa3d4f1138b0632737`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `221a1bd33e3adfea25d7a0ee5601c3d2b0bfbd8086fbf851757726a9a2de3f2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3faed6ff7bf54384b91fe8fef8e2d95cd00e5298a3ba5bcb7a29688a3bc30c3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6725339d7b8b023f9dd7033067b02f408ffc6a15ec2da620ea88decc526c48d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e864c89d901a60f8a33b4c69c24d10d7d9383b621e517085b0a80fcf25f1d0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43647f3c9085c0b7fdf171b3836a67e1754eb4a025e592096774bdc269f6f301`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd53726420e0f6fa30872e3dcb5718dd70414be637ac00824bb9b136091df481`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `696017a8a24faa5fad6a4bea392dfbb16af6b0e043f432ec7cf3405e9daf59e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61d022f1341f5334a336c7c18a8e01fb1922977c3c9b980117f876f4553ca8ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d978e456a8db1fab7169b88f857d40cf314a19942548491f6f22d2b049239580`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be2306f8217ca90d56c8f6a72162c280e5f703128265538f65e85f08f35995c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8a106f0742103a45e2a20a73c320ac0b68cfdd81a2ca0da6742c5be476a0f9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9249e2a95c4a959bf5f63ca1f2734d7b870ffb72b8a31975f55efbb74bdef83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09b53d26c4a451f93a8bb75eeb1a413800f2a821b5221f4a6ce241510253ed8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2e3410204579f679eee534a5e838f174ac73a9e291f4c7d6e08b12038d2fec1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c74f8352d0e3c65d2dd9075333f6ec0b9b8f175cbdc4b17981686421a5ca03ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `237cfe0f4cd7ce7cdf5c6d34fdd2d70bccee23dd9b89e112c99c40d73618e47e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff6e3315ef55e415b670759420432bc2f331ddb0ba7ed00319e2fcbf977e784f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3e811a708ea8248e802a9ab243dd23ed6b0413e53c41ee27a2eccb73dced8dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dd864fe8dc7bfdcbd0d9d5178ebb090c09d729a396b1702d9e2395bcd0e26c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `002c05e35a33c11e48910a0d2609ebb11b273f2714a2c90a0628e222e8cb884c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5898d0cef060873fb499a7f59ed23c4abc6e6191a2f42ae98a420fe22c1459b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `798ba9075226280982e84a46da5094bc98881c32b206022b4110e92fc354d3d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2456becc2530f7154d00c7e92ea82f7ead6606b128bfe79cf4a71e679def1e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a26224da4204a62b0aeae88da661e146933d9838e799efba84b64c158483643`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3256802963cdcf0adf049fe02e3d254b065ab555ce65b9efaf4279a83092046f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `272f09ac65af7c4a4314c9fb77a83cad51e46b4beb69da10e91b4b9d84e8a54f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa4c52446b0b9536c9fb30d118b0bd4e2440137b80741834877d68ce052a03bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be2f2a82d6914225e423694d49c6b838c4f3116207bbe37aba256aa15a29a014`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `104f06cdd9561d4bdd681a57af576b059c942e984776d37dd346827b7b8b4bb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c41a18d137b4b03ab147ab387fea2e9228cbc010db13038cb55ee113289a9206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a51cfab4425a4f7d101ceb791cce11c3a93e9af40dfd7d702dd7682d53e567ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb45b5582fb9bbe011b6f33ca0b21f254f0f9f0f1b044d57ed1b1a99bf9a264c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76815917bf9c6fa7c5f4015265e5aace4e8df7c487777b7f94d5ddef52d56c92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28861fec7b2b252b5bca650cfc961297520819479daf7a97819990c53728485c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1441997fdd6358ac8d5d58fcfd1482e7cc11f7510e9e5b71b7d32148f9e7d73f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afa66657a0764a471e103a7bf9eb46c3b812b0b8bc6ebb7e365e4b11eaac6e1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8668eef1fec6e0f7681c48c96cd731d3cb6a45fc062a0fa5f047966b011fc081`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c3980def0f9c37d8c70e27c714db9882c499d3d05d4545d1558be199b58c23c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1f2f56028eae715fee98704ae0db56bf305f5fd49e751ab58b1fb46c5d114d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d1e1ec444c8dfd5b35286d5f2ef3a71185435089c0856df5678fbf35cce9532`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eaeaa94837616fa0c7723babcca0fa07bc83feffd987f9fab1f185018aae83b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0117c36352e575cf45f159eed0201a27c2c54a56a635a73f0b1e14167a638dc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b8ef2e627721398a5fae13153c29571accf888ca820b88714b21da48b1b1113`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ba620a542d4faaa3cb449755930c7b1bbcb88f810578605b4d84ff8beafa6f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a6175ca2aebc09f6cf9763c76503694022686cc2a5af7ec39ffed7af089ece6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f6fb763ca1c7979a8290f1e086675e41573b997a4c039587295ba0184190508`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `738ba16fa1fa4287ad5c1bbcc3c9e874d6adebd32b6aac8c364e7c0b5c4a9ca4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d06d939d064933b2628ce90da1e49b1b18ed59406995efeacdfa43bfc81dc8a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c44e14c3d4bcdfee7716d7e884a4148e1cff8c7b38c7753979b5e011e9a61bbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09a7c41f961b06bfc8accdcafa2dc6636b70b78db7d5dfa52079fea45c7a0946`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c82110620cee6ff33d76b21a3906e6f509a371aedbb7292465df6748d3b1450`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3b057fcc27daf924f2b0efccca5d4726fa8fa7c34e04a0cfcad3c38750d52a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd3b26ac5c5b702d8b37df55e87bfa080bd10e1c3ba00afd17a79449af62068b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1412c14d4a186b62a801dad69239f86413f22c986271594126c82ab72dcb4748`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35ee39b4e33f1a46ef448cbf4c3496ef9ca0ae1f33541c5172891319eae920cc`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fd8aca9f45629c5dd10dd428420f6d906183b983ca403534e96a20b86b116fac`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c44f62915b66392a780768197cd60fd4bc2c53a4288a65eb35f0dbf5908e807d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad94552286226714e205e56f2c8c437428ffac10190db59b1f83da63b9f37de2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fd38d232863df8238b58d0eccdc3c41b08eaa953ff25ac7b43aec1d7c3c364e8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b408ce46c9e31bf498b68059a207a3c9b9a925d07da9f50d0bda0a47bcbcfa1d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8dcf00474201dfab2001231f93db571d4461666f751e0e69193436d7dd77ed60`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba80937f217ab64728732748d18df2103025e03680c496ff30600ee0b35b93c8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78edeb61d44969490369c19f828292ccc7fc91354e84c83f461a7d87ba26e8a1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4e0b7011ddfb313a4a27682e3faa434eb11d0c5a1da768dd7388919a9cc11799`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9775c08ebe872b2dea61a0a2748169e60f09377f7f6e0d4699ef4069283f4099`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e53d3866b2d8a79a48aeab5759444bd7162b2c9f4586d783900b15375a1ced4f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0053e3eadd5f841a7f599f29ed78ac7a346cf8b8ff55492f2a53056ae49b76b0`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `416598a8c48313d76ccaef1cadda8ce44ffb494ec4b16be9b5bba339531d3858`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8f65150153895570234da39527e8e38ff1f594eb721d878079df1d4e73eacfa`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `85b00e6469b497aa8628976f2f10df5bb2f2deef64b96cf83c8141f484a8fe2b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e54193d52dcf3fb6f42617d82fcea111e0eed1ca287ea03ef8d4a4a6bf77b71e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `767e60215c586a142731469e4334fe2444312f6b95f84c0ac5329be31005d513`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a8ead5009206f016bc90b9615cb6de3a159e80d22a07a4086ee85ddcdf03c1d7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5252d9cc352bfdbc2cbd2880c712d8465e9a1274aff36453b1a1833b71fcb2f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d167233281ebbcf9e0115e5b2d8fdbe95fcd12e542cab749b3cd4dcafe0496f8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `74b940b6c4de279c314a60c87ca1c3babec6162ff7a656d27c85486892645e66`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6493431ce853206f6a1414f3d00f04f1b46df69284f9f91177401fd47f497265`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `13595f1b83ad9661005ff548422a139a15861edc1f3c9689031cd1156847ac4c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `523aabc3eed14010957a6062fce65c950c461c54c2a74849f3674a1b5d38cf3c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18c66f014678caace6d4e4db5367f3c064cca9d9efc683dd208342594548930f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0683391f59b17678c9ac4769b0e1c9d9340b94688e86a17f2825ed349f04073b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1de2770fe018d94e4df40896caca9829c4d19bde805afe81143314ae1e382fa4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e11a23f38a9cecde5c2fc2134ab41a90de9d67dd20c0eb9e7b13f54af2d48de`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `900db90905dbc68bc3934c592401c1a103fbd7ff96fd875da9643cf91adde71d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1a052970c821366f98fbf917f1d0aca31e6c4d79b029c313437f96bf4534f8a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `adf97fcb493495ad5b839e7c1aaa8a360a75795995c31bf1c7f784218e84cfe1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `77f3a9fbcb519030ef59893fdd07aaa235d23b2af109b9fded14ea4ba668a7ce`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9642d8e3e0c67a497a6ac4fe4d3cdc147b6544b6bd029e51c0bea7ce6df9d937`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `372afd13dc3b665d73dc9e9817405989049ebf76d65b44295664dce973dfdf42`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d0ba864b716a95cc32bd5e3b49aac52f1f1e6d3a8c8cf5189ca43947b48cd899`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `58aca41201fd542de7945469a0d3c5ebc573f3a75d2e5aa5499d7e689207991e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `19e933ee28fa4da216c42ba411277b2056142cf2108fa26d354639e8e992e0ba`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a46655d071bc76b6447c5b4745001b7e9fcfa4e27528a4de4f4fb69a6dfe3167`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `72b67c228540e41c1285b4bd1bfd8e693913ec7f5cf2c2315fef835b696b5a0a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `451c81d4bfd0ed6a0884a12a83f90d11946377ba444e8a0b8c13879669d08c9c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ae6ddab8d93fa52173449aa504de982e6bfd1217eb8252c5351aded02d22c8c0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `19550fae2031184c38593bfa1d8ad7cee46adca8554e35a53f91527cddda2eda`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `311b263e81930bfe84c0324898119d94a84ecf4048501be2ecf57088417d2229`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6a842da224310db9fe091c163d7c55c122d97d63fa14607bf5a0930f39fa430c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4d07cf2cf8e329824f94f7224a4c5281d25946886e7e95ddc02ca7493b896625`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ec5a6a26f1e75ee326ef89ebda140ad075f442dcc06cd288acf6bfa910b23290`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6ccc25db636f8c266e6791079a4b36f0033b20eff1b4fa7efd772e1a6252c256`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a314f0bcae6ca5f5a8760049430a70c36a3cc458efe1a9ec92ce06ac7810fb66`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a97bde3391ddf9f247079f4206eab2231cf7fa4194e4c5c0c9360f77129607ae`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9b7a1a1e3211861e41ff3d8acfbfdb3e449c4d479784766183743694137d19b9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `23c14c12f171aa1fa7ab7140b0b7cea7a60ef531dbcd81835c097e879256455b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `aa2225982f33ef75f9c8d1a28f4aac2a638e318e7d4b5f70518d6f7c7ae0c868`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `55b30c326cc7780972dc9c54d91d02eab3a9fcb6d61b137560ec187fde00ae13`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6aef8941b8e70bda6c538d6e1b3e5e785e5e2fb06bb02b9c44cfb98b6165b161`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8c736b270f4ab956bb291f97581088e5bd0927b7f1d4a5e8523183ff62855b08`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `416f9cd21111ccf821080b797edcdf310136e7fed52699fafcf1c7c0bb98f32a`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `d8f2bf168791c60cbb3bdee7a187a19c2bdfed9b49beed9e8c9ac83b6f3485f3`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `f67776e8bf92c30878072a2f267e903999ca26d21846ebabe3ac99ad408ee8a5`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `c7213d67c84c670f995d11beb76955578d187e7be08b355cbde1f826deb363e7`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `a0635215d5f81ffaab7c56076dec68e5ebdf1bcceb64b5e5f3a022a9b82bc60f`.

The original reviewer confirmed identical evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `ae24d91f221589a8b5e28c9c6b3aab8e91c1aaf06b608f03ed34b0a018d01e1b`.

The original reviewer confirmed identical evidence and the integrated replay of all eight comparisons and both controls, then computed the current fingerprint. The preceding digest was `ef47c2a739a828fdf0b02d0bd9031b4e3a8257b48d3bbdfd0568a895e57f586f`.

The original reviewer confirmed identical evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `78aa1d1e39fb073529a4dfcdc9ea0642178095c108e150edd0785d737328b45a`.

The original reviewer confirmed identical UTF-16 evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `8f857765c0703fbef30583c0c2f9602845dd3ce55bcba497db0657ee5c28f7a8`.

The original reviewer confirmed byte-for-byte identity of the reviewed evidence and reproduced the eight comparison and two control results after integration. The preceding digest was `a249ea4cd1578671064e69e5d79a67a2d0765cc050e8ebb6ebec2824a36d84ee`.

The original reviewer confirmed identical UTF-16 evidence, checked the integrated replay of eight comparisons and two controls, and computed the current digest. The preceding digest was `47cb3690eaa03c969e099a50c185bcd99b6729cadca49ac9f8d03bb69ecb37fd`.

The independent reviewer computed this digest on the integrated checkout. The isolated review digest was `c3a88d716d1e6f301ae6bf1fe500b69b5287cdf544ff43985cd5ef9c3a63f5d0`.

On 2026-11-26, a reviewer who did not author the model checked the Go 1.27.0 source, Lean theorem and differential harness. The model checks the signed bounds, subtracts 65536 and copies the source shift and mask. The proof replaces masking with the quotient and remainder and uses the supplementary bound to show the high quotient fits ten bits. The driver compares both results, including the pair of replacement runes for invalid or BMP inputs. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf16/utf16.go#L44-L53)

Pinned Go and Lean agreed on 18 boundaries and 60,000 sampled signed and supplementary runes on darwin/arm64. The sampled cases use seeds 17, 2718 and 65537. U+10401 must produce 0xD801 and 0xDC01. Dropping the low payload produces 0xDC00 and the control rejects it. [Reviewer program](controls/main.go)

```sh
make proof
make diff TARGET=unicode/utf16
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/unicode/utf16/controls/main.go
```

## Independent re-review on 2026-11-28

Reviewed the pinned Go source, Lean model and theorem, differential oracle, and reviewer control. The guards select supplementary planes 1 through 16. The model uses the shifted and masked payload, and the theorem and driver check the quotient and remainder form and both fallback words. The control rejects losing the low payload of U+10401.

`make diff TARGET=unicode/utf16` passed on Go 1.27.0 darwin/arm64 with Lean 4.35.0. This declaration agreed on 18 boundary cases and 60,000 sampled cases across seeds 17, 2718 and 65537. Its reviewer control matched Go and rejected the stated mutant.

Previous evidence fingerprint `e9138a81dfb4497e8bed281171a1b62d9839d41908fe8cfeb3b76f98924a25fe`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent re-review on 2026-12-03

The supplementary-plane guard matches signed planes 1 through 16. The proof constrains both payload words for every rune and the replacement pair outside that range. The exact replay passed 18 boundaries and 60,000 sampled runes. The shared control still rejects dropping the low payload of U+10401.

The isolated replay used the integrated Lean 4.35.0 executable and pinned Go 1.27.0 on darwin/arm64. The sampled cases used seeds 17, 2718 and 65537.

## Exact independent replay

The pinned Go and compiled Lean comparison passed 18 boundary cases and 20,000 each from seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed. A temporary Lean mutation that modeled discarding the second surrogate payload failed the proof. [Comparison](../../../../difftest/unicode/utf16/encoderune/check.go) · [Reviewer control](../../../../coverage/packages/unicode/utf16/controls/main.go)
