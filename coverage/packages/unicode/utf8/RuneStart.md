# Independent review of `unicode/utf8.RuneStart`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `a3a3ccdbd51941745f4437b0a16529f337ade2eab2e4274f4f8d41b18659a432`


## Current independent review

The top-two-bit mask in the pinned source rejects exactly the interval 0x80 through 0xBF. The Lean theorem proves this range comparison for all 256 bytes, and the differential replay exhausted the same domain. Treating the predicate as a check for legal leading bytes fails three control fixtures, including 0xC0.

The scoped comparison and shared reviewer control passed on Go 1.27.0 darwin/arm64 via `make diff TARGET=unicode/utf8 PACKAGE=unicode/utf8 SYMBOL=RuneStart`. [Model](../../../../lean/GoLean/Unicode/Utf8/RuneStart.lean) · [Comparison](../../../../difftest/unicode/utf8/runestart/check.go) · [Reviewer control](controls/RuneProperties/main.go)

Previous evidence digest `77a02375ba7bab7910928df0b6052d770dcabddf0ba93e09279a1feb7f2078c2`.


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/RuneStart.lean) · [Comparison](../../../../difftest/unicode/utf8/runestart/check.go)

Previous evidence digest `7bf2d4d8b81a6b4099b4938c44cd2d6fee5d199664fbd2c9e4ec8b40424c632b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `5e41517b687b40712c8394a7a186e47a79f78aa8dcf1fae1c6eebff4d449e916`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `fe222bcea34f64a723dcd62e7091362c53bfb155bd0a93b8a3709f977b420b00`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `41204999a6e8ec47698b7368e5cf46b8c696ad7937006e4265d5656e935194ff`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `a998310519affd14a5b639f1e33763718c7f34a10b5b53a4190f300269db8166`.

## Independent review, 2026-11-28

Lean performs Go's exact two-high-bit mask on an eight-bit value and the theorem characterizes the rejected interval 0x80 through 0xbf. The interval oracle checks every byte. Conflating rune starts with legal lead bytes failed three of eight controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The computation was exhaustive over all 256 byte inputs.

The preceding evidence digest was `a33857dc3fba7c1a77dad3fa322d9782d5683fb40debdf7e81b2360de1573863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f956e2a79ab339f249eb94a1e0fd0b6c5cf7124692479da0c308b62245fff2d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `783ca804600ff1fd838cd4cac13dcabf87dc3e5b501c8785c412c485870ca4fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52b52ea1f3526d9fd6d7f26f01572d0bd7d59d1ac939cbd165851a8214b096f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f540961491f90884cd8adc0ed8a63d93517acb7a173a994ec64cc71d36d61af1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d1de73c4b0bb8f9f66b450e49def540bd6bd983bff57a773ac8cdb6fd03ded1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d02731e17bddda814bd2f3d16f344e0552a0bf35c2a68222dd0bfc77c97b14e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2547399a009e3d2335702d1db3c44b03b9f8f0588056184857b3efcc865bf47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5868527bc05cf02810be436991091866e82933dda64a7d006b1f9e30e03d0b39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5af0f7a6730f83784ed7a16abdcdfb56039ba1eaf9b8d4b37ef05df9c1ff00da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61e78bbd703916d513bb8a3b0988737262a9f9a2216a60f80d21fcb2e3089054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61953fea0dd9c997ebbd14012ee36b463e1180e99336b0289fff256061e2d58c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7505b3878d6da1eae679e2a844e2562fd214f9279038b91b958871fca08546c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c48c1cbf310c0161bd8a01ac04cb4eb8d5ff6afd3a7e3cda7770efdf575afb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a0322266f2b010dc04d1ea22966b602430b7f4c28497bd1a8d5ec6380ef0ad8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c33d2d48bd9f48171b3305b6b3eaf263874fe3943ac500703b3481ed4723823f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8d98e59041b7862cc23bb2350c4523ce3299dc449443ad8f6e4a8613eb1923d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e7ab848e925a2302c74a2ebc33d67826379cf50ef13cba4771dfb1acd7e0066`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a1f077751448383b0a39d505307b1c8a182a603f116bf6cd2a1610dc17cc6b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1779684625d418b684aa57021aef9286beb47137f744d029f6083433b4354964`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `240fa58a97b04e0a024fc5934abe07511fdf3e18ff47b83bb73da77a988e8ca6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3acf6f54b60e8504c3269198b3aca1ff7522bb424b7bf68f73447d36b4a6544`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9c5cb5efde50541e9af9c6297e31e783f2197a53ff2f0e731b00712a1d8dd36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53b5bb0ca9241536e257fcfe2c1ee513f0c3e9bc45e21f255f8f4dc6f2e13977`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `200f20c0764ba261f1f9b2a31986447ec6c1304a3a9a14ac6854bffc5ecbafb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3946f88497900881702830809ebc118a63f4f79766ee41f1b578810d885c47a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcf32cee3923b072103b547a7fdc44376e966a1f13f570a48c8e426bc47c26a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d29b505aeaa931fa44ed7135d425c189dad869c6baaee01f40a0076709edd7cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7805c70ddf26e6a4e918eb6958ef20ad4412a3a71a6fd337239d8759f320a60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00d273a863d6a57f76fa8b755378566ab7d6f88fab3cdb45ac21f1ab3bc0dde8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b003f74ca62cf58805c7250839ba2060e4dab921c520e08921cc20815db928d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22fb04e5d6cd57750932760ae3672a2f02e936bcf6b4e1b8f834422b4c266efa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57506b04469109c339f83fa185b8fcf5c454c4ca1768f4f835a08654074f1d05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad1f7a73a5b3b81e8650453d988880f67234273a13974e3861d1786a0bc489d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2073b48e62fb8f373ce8c2c23b210cfc00e80a18723187b47f8e0009cddcda4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e04dbe24df5c760e46fafb530da47b2fdd01910db80a15f244d0cb9f76e9c9bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d62d42b8a572a629a76dbbcde8b1ad13b134bdb3d1eddafff6297947b47712d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `985d3a639f2565f2f53201ff154a4b8eb8db55fad4d2f5f488b629e2b2bc2272`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24af236e3b22a8911caa8515284da69d13f55151434c1adec0b2dd62906800ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49be30791c39d9d76102a135213448fd74d38fc581c53410a9d9ebbb41bcee76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70c6b162f1b373538be457f872ee9fd792e270dbd663d528026f424251fa84a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cce3604b8bb937718c4013d1742c120d73a49e90a925128a11e685b2cf57ad06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ff57973946f8018bf347f423b199d56aa01f469ec326539f69301b90d911aa1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `644a4f104969e45d5323c237fcf8a212564595527744dc3d32446ea4ef88d015`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ba45b727f169b81929bba1333285391b9e21b009c45827539b20207e8c136fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `901c6ee4055ad9fa166f7df7c385d327dbebb610a245a81cc2e406be9a1d2275`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1983200c411564675e65b1d4acf999e7dd689f45c0a03d53d9ba05ad7c76db28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4f8bf44ca1fc8c6fbc66856f3328ff555afba73194670488d987be3e0627040`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd6f6b61677329d810b399db755ec5cc4813759dfea8129308397c348ff81c67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `614638ed4b4e71a216934e7da0d824776a00129c0a644740e851de90e41f80c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf5f7009001f7d47bced3727e9abeb4dc604367907988c3611245822364ef41f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e790ddbaceb0d2083e0354ef1c29a593eed2f7358d2f47ae896912e950cd3a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0eddb31e5798f0fb63d3ae0fb1d054be781398f392184d8d3384183eb0d359c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80586689fbd7cfb5d5eae1029ea91e589485da9719033dfe2cb8cf77a121615c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf73e297dc9e655366d3d8ff48f3c3b868c6c05fc141ec6a9f8735c2f9c2ff08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28995572c527edee501cc5c3ce182509c9d80a88e5cf79a2547a78934ecf516c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e1144fb51a13c281311ed7320b5fe71ac69441eb25c6b85dc57de4914d90d0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bedf9f77beab2dd0eef291ccd4209dde07eada181f8ba33e2f414d9fd6792f97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f636be571b71433ce0190d01dc3a434a935791b20e12608ea0b3aab03c3dd1c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eed048f99ab582d59929a42771634b5b27833f1dc53e8708ab11edf072bb1b32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ada7fd2eea88d1dd8ae05698b85fa0643466281deb3220833ec20878e9c7832`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02ce332311a689d97e8ed1d743e1cd315322743caf9f3b613b7223b0709af8b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32e1156d3f111afefaaeab866ffb1e4eb6896172c0079bf06cd67fc4a5a5de4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64eba397ee5f20f7049fe713dc1d9b34344ea89927996690e5ce0ee5540deddb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1438a80b6a5ff5b92324d7dd65942a945d49fe6ee3671d7064aae78c1e5caacf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa599ec759c2404249d45126eee2587d77ffeef823b63a268957d05e7b1c9276`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95b3cd5d0db0bd3436b81a49dd64f7d34f2ac8b6d8108b076daf1576d1d7542b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f15cce41680ba58371559f28631371ad91210c8646e379493b4548cbfd502bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `583a37d57a6df80ab27d3e1635dc62a2d4aa5a59d64d4ed87d4d1dd6d7a8d7d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fe8990eb7990b2938da51e16574e0840066cd3bd4a4a3f997ef6f0ffac61ea2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0780636251f8859b993490f22a83716c0b60ca6a2e572a49c0b715585136694f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76c7d52096bda548e3a4f7b38839d1538a08b694fbf4d4b41a50d786a820c605`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ed5c5075ab1def82932cff22aa76c5791f0158b3cd2ba3de7407f7cfb56e716`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dce234075c6b2656c48e472ad2d14fd1a8c006fa2d6f4cb58f9cfa7b9f53dcbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4464c317bee969ac87ea1114944e63b0e6076745a5adb2aff26814497f1ed3dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83295febd76729fb111fbef1830a7a406d4b3fe8f79af6b2c42e18d01dd1e6a7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `939ea584521d357bb35076128d025407e70fa92441fcbb2051945a66c0c7cf21`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be41ec6def6c93b88d0116d6e37109fb1af8b46ceb23696799951904e1f6dae4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5659a24f4e7166d905580d1afba984bdc253716c6da11a6cd590bc81f60ee57`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1173bd1665a70d248475c69ea662b8e91a30402204c58a9d81bc0ffc603a17f3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `def65fc1c8d3e0d9d6124a9776e29fcbccd5f9192c6479df0a0a10976ebeb552`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6262f7667f890c935c6d9fb4bff5b66f4b8a5a2a7fd7086394cb2e149155b1f7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1efcba915dafe8b5be12101fdbd28540cd6d8d146c90bdc8846b5281cc65da12`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0863adca048b1e3eb431db2ffdcab868e049baab63d708f3ee2997d6dcffdff7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf154d283f1ed0491e1ad39ae6eb56a40f91356102931355009be9d77683a841`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90ffa5da8e7b8a9ce4e5e2bd1f47317af69f7693bcf0096c60135de0c3ba61ca`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e62acaaa4a86d3a5b3a47a525dcd31f20776a7edb728e134d82171c5da2cc077`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e5bc09d229e5b0411d7ffaabf38847400fdbd3192ddd9b0e9860097cab28c549`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a8171dfde55d240634df97d1c2008c5ef387d57421863a548e7e92b0d08cf0a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44904e17075d95d7bff6cdd209eab5b0558bfbd7dbf058a43f8c26edc530db33`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46f84f3b71f9cbba1a3eda3b140a3991aa1dba131e3596fdd4ec6f7038b2d2bf`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d3ea1361fed98b403f24ebc45d6948f480d4801bd233c3e8f5358a9c5e24b695`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a4337498eea439314c7557ef81a2723e0e08f6e1801a21909c35e5263a5abaf1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66c5149931cd3788fddff58d2c9f1c61bfcaaf438f0a115cb21ea56aec9d6e15`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8128efcc3d0c51f00a4495333d35d70f95d37d032026d12f74cbd4cbf4eaf078`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b547cb244357d8ef8a301c3ebbf79dc55aae192780c5bd3d0ddf2fce6a583ec`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `674322a4779ed803dd358b7c94d53802a874d92ba7478b6e892a3f31b29d4557`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca03bb45952c8e7d191a7b3697581da2fc49e63d501da261382ee5109e1df5ab`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c2e19656287533e2ea5e7281fef295b464b608989b27b245d7c3ec342725940a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e164b4ceb933a13503d996561061ca4ffc62a6533ee7a21007a4a3c0769e81b4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d6ccbfef0ea17193b8f4b2ffbdc1ab5beb2a0c414d0f44c424b58a1baa4e219`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b25b5d2e4b5b7139a1e99ff889f02a92eaad825f0b135b8aad05c66e99b23e4d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b89382f96406e434843986622479b55c9c389acfd07b07c7169a466e18f4cdd6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9987d76f347a66c3bc7754f0381a3698632a177135df519b3a73c90b3b1b9e7e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf5584b48bafc16ea2a004e30ca431318c70910a86a686b22aa5bb27857f5b1f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d820347e50521659533efcecb13c70b21e99d2b68eaede04bec118643a1254ab`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df992f959b323ae003ed8b84673fbdef7e4200eb219c7a6003cdf564e926b7b8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d02751309a360b29f7b8649cfe055692135cf659c375ead16da3f28ed127ce2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7efa5c8c96a78e48b809078c57d7f575fcfff973e2c34dd935fa5e81c427921f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0d263c882f2b30f2141b6be12571afbe538cf08471fbef60fcf393486a0615b`.

I checked Go 1.27.0's leading-two-bit test in `src/unicode/utf8/utf8.go`. A byte is rejected exactly when those bits are 10, which is the inclusive range 0x80 through 0xBF. The Lean model reproduces the mask and its theorem proves this range equivalence across the full byte domain. The predicate allows noncontinuation bytes that cannot begin a valid UTF-8 sequence.

I ran `go run difftest/unicode/utf8/runestart/check.go` on Go 1.27.0, darwin/arm64. Go and Lean matched the range oracle on all 256 bytes. I ran the shared `go run coverage/packages/unicode/utf8/controls/RuneProperties/main.go` control. All eight byte fixtures passed. A mutant allowing only ASCII or valid multibyte lead bytes falsely rejects 0xC0, 0xF5 and 0xFF.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
