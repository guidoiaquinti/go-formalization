# Independent review of `unicode/utf8.EncodeRune`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `79c005c506be18f3148048f240b120245d0bc1b699737db3a58baa12433abec3`


## Independent replay

Go writes ASCII at index zero and checks the final required index before the multibyte stores. The Lean short and written theorems characterize the same bounds panic, untouched destination on failure, encoded prefix, retained suffix, and width. The control covered nine fixtures. Writing before the bounds check failed four, and returning destination length failed two. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L368) · [Lean model](../../../../lean/GoLean/Unicode/Utf8/EncodeRune.lean)

The comparison passed 170 boundary cases and 60,000 cases across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed. [Comparison](../../../../difftest/unicode/utf8/encode-rune/check.go) · [Reviewer control](../../../../coverage/packages/unicode/utf8/controls/EncodeRune/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/EncodeRune.lean) · [Comparison](../../../../difftest/unicode/utf8/encode-rune/check.go)

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `bda5b81509906ed4045a3517b8f505acbef6f9e1dc4e6560687929aebd7c91aa`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `f6ae3833fffc869d705a50e04fadcd8367c86dcc7a3df2657c2bd1e759e525a2`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `30ee92e2c9c6570c534e8ac2d3fcad05dee929f251f10a5d5005ca7716072a65`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `f27406a2088906bbeac073049c563c38a4ff0a4aa169972abd16bcb0eccedf70`.

## Independent review, 2026-11-28

Go's one-byte write panics on an empty destination and its delegated longer branches check the final required index before storing any bytes. Lean's width guard and prefix replacement yield the short and successful transition theorems. The controls reject partial writes on panic (4 of 9) and returning destination length (2 of 9).

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 170 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `1ebb9be3c1f98f0dcaf888479c94e7de6401cbda7d94da7095777f26c7309fbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed06e5aeffdce042ca279f1567790232fc394358dc44d2946b5ad9ee3bcb69a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16be0246378ecff80d5b5bd19cd6b7ca4ac97d6741e5ddd3f088ab6cdd77ec02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbe4d484710291e5df49901e221034beb182d6b358546941909fc6a77f21e805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9579c9c5263e538f3ee6dfb769a962bb142fd1e236157fb55bcf7c1ed63f5ea7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f30c329601c7d0267b60649b0d4a63ac669d36aa9d9eabcbf7cbd8737a2ffbb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d406a5a23fdd7213f209f9902dae2c45bd8193873bf5cb7aa8eac828b98febd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff1b16a511f3cc403d81a5ab9ef40c380fce6c4909cfb7f6222da8f8f9dccc1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eb9bf72ab47b9b0fd734d954d5b7ac0558e3265338eaa627caa6d43162c03a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c44e534248f06472709909dec97a1c121c1c9d22fdd5fad919201b07cd08a6bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2f0f9aaae79e34ab288f1f673867ce298da1dc0d05cf6e4ce1223342570b5e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2d4907199da92f2b9d98e7253ac63b5d346bb0f49b923b9a1a6ce6e91cca4be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `369a66f42f1f8aa297f58f6d94cfc8a7ae95a2b782da5e35027c2c2e277f03cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ef7513542ebbdfdf8c80e1549404de1e27b23db3fa525bbf09125b04d0dcc20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3fa33838c9335db3f4acdefeaa6ca3360dc76dc9ceaf03a72f98a2b0984279f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e34828ca8b5c438cd06d5771b2943d13169a075ab9ff537377003420c0d4279e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c616025c65829ad4a68af99641c9986a2e37ca20762554bf2e594fbb3368587`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b8eb9e23875f174801d4332239231591e2d2c5fd47e045d39dfb8b49895fd3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `870e37c43df59d0bc03ae4ef4b75d9c7ceae3b8f3e5fcf99f746d5df6b1f3cdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9344d884feb91eae916cf21d2d476aa44e6794b0cede2c49e9ba3e2d4958e451`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08516a02a558293f327705c2957ea296f31b3912144d5e4a489a9a69c3d9c548`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1d6bb9be8bf40d13a3af980a087afba18a2f57638da0f3d5fdfe027e59d9ef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5f8555075c8d8cc00940b81da72d896a632c48b41d1af42934310d1b124ac76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c78c86f39be17ad138e0ade923f5e5488594de1b154c6226db484251c4e213fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f4885161cfa9562240df6d6387e160e8f727f134061e637c66022f1801204c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66e374612601713a297785a4cc312ab7e809117828c452ff74c137e7e72f7fc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47e5f5d763fdfff7d7db9ea4a167e593e42cb7aee46fb4dda91f77594de214d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f74097c4f8cc6f2330748c5f080514b6fd51e5984ae9c9f4abbc7ea259f187c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc6c43da9365e8efe7ff297cd05729dfbbfcce1e96028af1eaf31dbd004696ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `828e044a54837d86ccab43fdf36167921d67ea251b1d0a595a981181a917eb60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84e3ab395da3755f1ab4527d01f630a7531192654166aea9dc2c16756e506dac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59eef3b68cef39d7a0f3e018440ac27b0ccd43758862418f3e5e44b8c2955b97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `232fe16ef427ee44287468eef824167acd10f462158f07d3f967bb4a073484b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ea9c0418b07bd3a8393122abbb6ef3fd607ccf7888b40f371736ef7c2622251`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a58a25a04dbefbcad6b653a49f8b2bbeab475f3decc561dad47b0bbd56b7036f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92ccf83cad3c3cbdae1a82f34c7ac309acb75fa6443d18ce112bd2fe2910a77a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d497d134059807e8f1bce867a02293472d6db1133323667ed7f822746ffeeaf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6576c99d86260cad20f7dbb639c0cdc898bd7219f6bdb9706e0e2f59fea91c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaf0baa61620cf7dd14eab58b75227d2c3b128c959eb0633ad78fd7bd73fb328`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7a17bdf1744e7219dec4b775f159ae17fe59b3cf05d64afe20e9b4a68a0c0fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc37bfdf2a169ed213cbc147ba99f5c3c69a650b788eb1fc1c3c18a25390ccad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf53dd5d4fd6ec2a5c65f625c496f1d4ce79be4fd340ccbabc29eb56ca815278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b33314d384ac911fb37654eb14b7c9968e70b0abe33bba55d1c9abdec22fa082`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `142030b5b71b25491ad61deb37083902dac6c1e2846f9cf7e1476d2dc6197986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6a6282243002e97a84b7b0937b77de078afd14891b98c47b2445abf2d795fb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f068532cc8cd9e80096410b4b3be9456152ae10014b20b59d482a5613c9491d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4906bfd4b5bbd51bfec1f6d8b8cf93f17dffe2a52d4d9ec0134e054aa41cd780`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77bd8a0cba01c17f8b1b0eb73c0d14db4e94a7bd4f7f9395e06388fe937672b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6b6ca7631f361d206d9f169ad43427ac4bb72f11c7bf819676e9ac4db5c5aaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c60027ace391db6ee18224e925d986f7ca5198ca079a3aac67cd2fa56b51dca9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05f8ba91a14959d92b2b1eca531e91b49e94c579dd014f10f2355b06790db076`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5164c87f8b36989faf6a130643d04fdf2926357021b7e807bb448e1ebca0646`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41071e5224c12225b0f1f5312ff8a50be348c534a54e4ab769a8c0890e72ba99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30eda7ac26b048452443a00b0678556896b0e0748c1db71f136be6e03a771759`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bff0862623a2a81fc6a3c748ee3d680983060a552e0a06962c5654e1b9d0a5b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f089c75ad9c92a9dcf36559877166a39419a7c5b379409e3bda67444a3b4917`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c48059261d994217d8cfb40821f3a49fb0592b1f1d4b7f1ba120c7b524b73334`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `923886a9a368dc7ab85cbf6edc57a8674a6ecc9a1c39451486f50e10bcd07070`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cdf50db8635c8e76808671ed2559958272e8bfacbe513c9af165b7ed75caf29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf21404ab4b057801446d3d63100512e1b90c01ad300d99117dd1489b1db58e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b238381bce10b37df89a314d318984c49085dfe713341de6dd3a342d71c94a4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6db225c580866a9498424f31f45b9f9538caa36faf0a139514f7462efcde678d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36c34fd6b6c57f0b551e6b1d9e5c143cb5d14dfee526e2e5b57865389df85ca1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `424579bb3d8686e622c15961d22d7bbf14fe736d6f6594ebf5810d29dad7de73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d32b4affde580c067b56032a5704a7a04bc2edbc7332fe4e9d301a04f5f24af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `022c7cfba81f66eb5c1edc3390272feb8614ac8f19d4a43afa45764074ae706d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24af193c7953e6259f1b88ec1b9a1129e7aba67da907b1de995bd7fdf0a83e2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79c08ee5142deaee271954a2675ffdcfb8ac2ca57847f97e7bd990155cf0d48f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ab8e791f7e49b07ca5e26347f5b1c7e4ae4502244ee5e5248e351c4a9868f84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfb69c762acbcb8e1c41a3c0a41a2f9ab488e5b88b8eeffa266e545701ea0274`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `265a38bab2de0184508aa1c51bd67b2232ec5193e3ce8ac605e742985313da1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0415290337718c17b31f8b62420b4c881f45c37c8950b5b808427250ff4417f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f948b7804b6923fb9bebae3bd0c61667f33f64131f52d9fb388af33b8d2d16d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc2478bcc8adcb546368acf8cc821abc366b46c24ab7e61b463f73ba86155ecd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afcd2e755b5a44c295bad9b664a3d9a3ef7ced374a820a914fe92f41cfbc55c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74ea84df51a68e5dc461166485221907bcc690d9905de88874ee1f4d703e81f9`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cc570aae1bc605ac184c6dc7d77e55f0592f03e55f5aea35a34b649af39ca84`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `030fd3f9f8dec07adc676a9a1c05ff65499a8d64e141420ed20428b1f828ff79`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eaea14812dea681b0c030b44d2dbecdfb612eaf1d71353cd8e5e4d605bdecf8d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2cf3622c992745ee0728d3cfd71888d24ccbcff81be22747e0d0e6565fe8c537`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8838689ebcda49c6aaee8c3e5dd7166885fdb040731494086cabf8de1dc1d55f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7815867564852662c8225a05c41b033ff35c8b9bd4d1ad06c04001a1e42599c5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e63ba5345f071490bc12bf924ece5133b50219acb6a08430b6864f7fa01883a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c38a21ac514616576267f853e6aef1ddf57229291d2b81dd246de032173230d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d5a39ea22c61c1aeefd61fa9e60038d6d92c7c8a8516dfa0eedd20d1368b0b4d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `132390a14d90df57caedfcc452d0ae6cc26ba072e1c7c0f66f77cce1c964ceed`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55f27fef2f9408e15a8b5a3ceb9af78ba3674a0898c8b1be84d28387d5b02328`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b9c48de68304ef4f85514c9cd6c072157bde03075d7962d52977422e283d127`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53042ff32ab7148fdead51bc8a28ea5ac85e3214454911045c82f63f7a7e1fa6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a702cd0abd5fd17a7047a297bfa0a607eaafb77a496b7a9921151282b58ae48e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e96200cc1640644b604f29710e6e15dea911a2aa517e7a8e8bd38cd76dd2bd97`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `01f40a83883fa295f49986b2069ae456f9fd5defcdfc5e55d4928e7400e9e672`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f8d9c77cb8541a0400111dc1c5b21e96479956f268a8a95896bb6021d1adb73`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `82ba7f61316bd2ba7ea67d92786a808bca0711b41739ea8e5f89530c2347ff13`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16de40838430bd79dc1132ad87f88c44d4d3656a8716be092160804211c94c2b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9bef70f066a47ac0fb492f6aafc71a1a932c8544081707812bf1eadb0c9af479`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da3b8e789227fe92ff15ba5b25dd849bd69889ba375fe10973a8c93e1aadaf6e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44e0f9e8eccf1d63b1558edce126938345c32e7428ef7a091d227060da00d8d0`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `80412aef4b642fbb97fb354bddccd812833176cffb37dde1999343d217cfe832`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cdb2e86bf1f027f7684f5685f15387b429ce020635c33c18bd3b58060c44d7ac`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7d36e3eac892076be65571a59034391b6413d2998fab278c06aa3b23f6a615f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b4527aa150e1370b765974cbfb24f17a1f30602df2e84ec36a09152cb9fcb4c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97c716b4da6488ff98a1db62644cb7ff2283b96f9a5ba26de6b8ee89c5e90e71`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c57100ba14e6f4b31b9c2fa248c32efaa8a37746329bf284ac5af522552fe16`.

The pinned implementation writes an ASCII byte directly or uses the final index of the selected width to check bounds before the first write. Invalid code points select the three-byte replacement encoding. The Lean theorems establish the unchanged buffer on a bounds panic, the exact written prefix, and the untouched suffix on success. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L365-L405)

The direct darwin/arm64 run matched Go, Lean, and the rune-to-string conversion oracle on 170 boundary cases and 60,000 samples with seeds 17, 2718, and 65537. It checks the returned width or bounds panic and the post-call bytes. Run `go run difftest/unicode/utf8/encode-rune/check.go` after building the registered Lean executable.

The independent control passed nine literal fixtures. Writing as many bytes as fit before panicking failed four. Returning the destination length on a successful write failed two. Run `go run coverage/packages/unicode/utf8/controls/EncodeRune/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `b636a8229717b3937770b0cce9dd0146437745c092de51c1caf0b447a86ddb1e`.
