# Independent review of `image/color.RGBA64.RGBA`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. Swapping red and green disagreed on 192 of 256 native fixtures. The model preserves all four full-width fields in order.

Evidence SHA-256: `3d2f4d81eb343256b2d4dc248a2149077d9380a4f7159466c8b193f6adcb8959`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `b8b0bf84cb9966400e7e5d3e8677169e4e1b6fa2b01d05b3be95af292878ec9b`.


## Current independent review

The source zero-extends each uint16 field in original order. The theorem establishes all four components without imposing a relationship between RGB and alpha. The oracle matched 1,296 boundary tuples and 60,000 generated tuples, including premultiplied and unrestricted fields. Swapping red and green failed 192 of 256 control tuples.

The differential and registered control replay passed on Go 1.27.0 darwin/arm64 against the pinned compiled Lean executable. Sampled tuples used 20,000 cases each from seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Image/Color/RGBA64.lean) · [Comparison](../../../../difftest/image/color/rgba64-rgba/check.go) · [Reviewer control](controls/RGBA64RGBA/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected swapping red and green.

[Model](../../../../lean/GoLean/Image/Color/RGBA64.lean) · [Comparison](../../../../difftest/image/color/rgba64-rgba/check.go)

Previous evidence SHA-256: `26e29d3ee8c2c109ed4bf1ca11d33487ce3d094c8caaad349a39c81087163e16`

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `e11364e445e2937052473c28036df0073fb24e21edf9765ead06ed032fa04af6`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b6fe7ac2b16fb728cd024357e19ca7f6ca91df5c2c23cbc2a96622dfc49e1a31`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c2b8d4e78209bc9044664658e4893aeb567e6fc73457eb1dbd2f97d6c21d5b4b`.

## Independent review, 2026-11-28

Go converts each unsigned field to uint32 in original order. Lean proves exact zero extension of all four without a premultiplication assumption. The comparison checks 1,296 boundaries and 60,000 samples. Swapping red and green failed 192 of 256 controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `f67a296ee69b416ee69dc4c5e2befd9b904fad98a5b39073cceb46344197b506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca573c88ad7a701d1e8c823edd48d39064410d0b49e6fa6373662b926ac24e80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7f5e32aa4df5b924d8e63325df43413a21b4cf62e6e15d5c48fddc1f89323c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6baf88ec4f7b7878a495f31a8a854761019319efc060e9d0352e606626cc305`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f42b8a552756706e31bc960ee95a0394073f9a3d4bed893887c4f594bf44d418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f46bac9e4a321fb58a8fd8e1d6510d08e41219487a5e6f64379f4b0f4f814e36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9e8c6721427d544c9859927ed4c8eb6aac4e7d87f89a36d8d1cc08ebd0769fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88ae57d1e6418471a9839d3a32cdea54d712e6483a761aabc19651f460810acf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4604a1f9b405fec4f2f1ae7231ef4bae13af47ce1c13d23ab28039cc68d3516c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb342eefaee9d14a45cfa1ab78a6d1ef32e855817be60d30929827ac7f0916fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c606c31e0fc47eebf8cda52845d526156259e3e48bedc55df13ca66e946369b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef550ab90d34093a249d0da637ddbb3071ba12c435f2e80dde2240346be6bc6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8846ee4ac5351fef6a34262c5e5715938b12e7d39b28354e06e5d4f0160109fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `837ff8c94edc2a7ae7752cd7e65a5864f1d7649279d3154b0edeef85fe3104df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dd9b6e22057e5edb47b9b46813c051c94d37c104e2e809dcc32fa4ffde02920`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51a21adff35e72d5aa9bc145da2b5f6bb265c4fc693e6d11d08101e649409b74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aae66be1c7ae313de6b5f4df606fc80dbe8210d7ec0c88a395b842f32c7c8b35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fc46783356bde93334ce1f46792661b30753bbed2faa573a543d9bfef6545e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fde5b1508e8bd8e855cc67c741c5103c1c80df74bd46b5f5cdfbc3acecff2539`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d41c350dccb4ef053dc143bb04935a54a41a1d7ed32284276619aa7ff740a466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `623b027ce81d42c59f1cdbccf0e15426fb5dfe9c7323e60b63185cc39b12b4f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31855781bb943e607f608a8b626b51165030994115e852d87e7539b58ab8a50e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3745b1f9942a7fa4221e3d61bc4f125cb6f6656ed1b906d365990b493f067c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15a189ec59cfe4b33dcec51e21cb4a16089bd765458c54b525004225eeb03c81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f223bd5115642bc436f3862905435f8ad8372b3986c98d05e9b3cd66f2bab15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b2c02405acf2a3a40ee0a4a4436dbba2da68a0e0a1de01628302b09169370d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a7a26a6a36304175b1da4c618e69fc3320be7054ad3f5946ebddb9590d2c36a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `901647872f271ff147b9d6955dce72c5c950fac5896523e22c8669532b679565`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b942c02588ef567c5e2b880ea996f151cae7fa7ec9551cb507937039978c0e67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `254248fe84c3ac4caebf7edd93f8ce8350b5fba280ba1927c5c576b576b574ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31160ce3fe96cf5db1bf783d37d889dd865fe4d21c686ce61927371dfe7d7a3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28990032b038d4f51773bae9aa1a9935917131ce15a657dc9f641b32b039776e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13d23b288da0128abc89838face7194aacfb32307fe520f0f29baa5c4f099c18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8b3ff57cf2903f6c40c1f04c5bbc3d007d8287722d509f2981cad1bbfcf4722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `159a7b786d412ebcc0d321bc59a9339a3ac727c57f1e75d56714a30d911ac9af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bdb6e77d345a945abf7b30821b25e3c4d0884cc0c58c473e03c3efdeaa33b9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db441164054ad46e7181b2ebe4b21df0a9967d25a393d8dd4e163c638e8e193c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c05549b2b4e4b60c30e91d6d58532bacf0c165e7bcd4df1a0a3441d629e43a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb4776134db5a1e1e954425719138c1f200cc00c299f73811f60874d5cc8e1f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af84a0f66f109d5c94f7360c27e729ea6a25af2c872aa4af48642a5b01492096`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8c919334861cf65d52cb5ff7056049fe3962ef2971c2494543bcb03cda4f41c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a578843a8eeb7da1ce01e920a05c6015fcefa1f94e5e00a280bdf4cbf6d2d77c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c647860bdf830dd1135c1bccfbdbe7360577662e8d8c433a5b69bff50f44f6c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dbf93f853602d2d25a32e14fff44a2fdb25e45710cfa04d8046299beda5ea21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74f9cc18f8cbd47a4ea0890b87a11392894faf15415fcf7812f2a0b83cb78ee3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `679079fd82ba8135026a5faac02bd16233be31a7295e7ba99484331c0b0c738a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bf0b55657f3dcd8042c5e79b38eda87cbef58743adc211aebbdd26a2ed63dbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e01386d59c20ba801f0f20e75989192f0fecec5a8db98ca740ce24ba1e0fbc0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ffb01b02b7722a5baf98490d40c96389a74aec0bd3f552b93e5972e7e843ebb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70b3d4311b460e599b84e63e7bd8644e086e703eabb2748f1fd19fef73923db3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d07901949f004bf6774d3f91e7680fb892b124037aa613731c080b3bff67c5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa733c89e4d49d37c13ac6c303d7f6d3ad5c2f60114e57b8b1b72cab940fd1d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d22d5cfac13ba0912331b0a75c0e4fce26b176304713b8ddaefef35542d05d1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d0bc7d015e18b1f2e6977a811bad84848b473b998ad18b0d8da8dd747c3bc52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f79d0804332797013f4a06b175c10307df805600d7e763b5b366870a444e55c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `861af08919b977058e71088f5c957b3a46cfd1713c6a62fc724ce78f479db78a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfaecf3f7b0f74c4ab985ef8ec29a972979d55457eb9c2d7c66a811d2899570d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c25aa384739b3f53c7069add900a45bce7c5999590827756e784e7aee377269`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91f922b9c6c2ad5f3e64b59ec5bc2a02e1ae7a8f41df54bd5f5fc4c4c84521c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbba23871807cd232deea24016a1a887c4d9283ff4ec4b5de339bb6d64b2de27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `207e7b0b2c81b87269cc91bb819c9447fd601e2a28c0097c47597cbdc878e88d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab73e77171d753a8c9c44f84f685565f2ef290f4e13a3d7280483a17340f4952`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cdc8b262f4a059f24b40baaf8eb20bd94dff7bc3d6b34d9ba6ecfb59c3cad87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b9aca8a7189d13c4921970f732c7ef79a416bf05815ab706a2d2444187861ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0729700b9be6810efe453c20e922c1f0e8f6500dc11759e2b41928427e21d4e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a1b3ee3e9ef754d57788305327a50dfe63df1a96e80dbe2e7c9ac10bb0a71e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9d1655c1c4ee04fc1f252506acfec3adcf4539cf2218ecac75559f288cb2f7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db1a8acec5199494cdcfed76a90505af9089685be71ca89d22443529874caad5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `331d17b39d36a492f1e7ad919ba31e748a7c4cb95863a94c403c568f9b60d0b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `642c0329ceb79247778bef46c3bcd1f6e2d0fbc3ec588946b354918acf39eca4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6438d0a9bcf55422d09f30ed36c927821b8aad1d7229680097aabc8517cac400`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1882d406146bd886e4b6a07fb895a5b0c3661b3ba35322ab1f4927294e2d736`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff5dd8eedaf7314fcfcfa9f09e45a53286ea1a4f085fb2aee137db6843a4b454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c950e46b440b760067c0e20d5fe0253376487ebbdefbdb6fd15131883eabe24d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eaee1fa5999154d00f042c364db7b722770355640696485b075134d5aefbfd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8304a0f97690787493758a3f3c90c82b473726ef43f3c75e1af323d9f4e48bd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5df53a50a82f69156571b0bc1c42af6ff6785902f316a8c78bc9b64ce8c7e539`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa87f4efd4326c0672f868e46a5f5a6749899e48f0993d4f544d5442c4d02b7f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b03783758d05f0d0fbc55d0200019f40cc6bb8240b0de95d52b73fa4babbf62`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc550c891fc9df174b4d3551716e6df0f86e1084f73bd3bfcbf4fe2f5d6c0066`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55bada370641fea749763d472e4234e8af67f7b8f9de5e7386be7f39810d088e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07c21099306a62155549c0ad4199f39ab58af1aef906a63b9dfdaceab1a5c68c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c53b2a0b4ce8d9415527993efd22ba08316eef77c0eff5dfc7098f137e3cea51`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a8f477e0331961c87614e7c7dcf8ad3b31243f5d01a68a7b4bdb97495a95167`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `695df22a9f23bbab3867ffa833ce4b6dce1accec44d946f01bd33ea8e232a683`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18bcbc7ebb023c3d54851f79f3a09379e7d56929748fe1dbc08d5996ecfedc22`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59bcb548142d9bad077dec75507f10152df20ee75666653bca0248088d51a5f0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `85ea499e354d48e8ad4ee3ce2583e39d42939f2c9f2545e9973a73b88e3866d7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6984eef451d433ad55935af625cd121dd712f876bd94f87eae80a613a7cd6d56`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e8a0b0cf55e81244dbf1307abdf4384683be8758a2ac5f096fcb86f1840267d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `550eaa738808be1f153e967a6ccfaf957ec944f3ae7b3a1f4311e62da828655e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a8897326ae565b5d5bbdea4380760f0ccdc8a01f195c380266fde4165300177`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8bef7b5173c6b42a7092b3c4f9b8e6931ad43f25213a1269455cf798affd4ec`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93d6ae6854506c75e90837f2297d5b568e201b4c8eb7e365c0ff4bdd2f164085`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c5ccce6246ee9c221b21fbbe73669107c313f85a1004584e6cb6dad8f3135da`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `499daf76bbf2956039dca594ebefcd555319bf7d07c58ead507f7cd059484c32`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4cf2023c0bb8b2f3f6006b95e8fd3918b09dcf9b7597c4d7be8f6eda6cdc79e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb1cf5253dd8c98a272b6b0782625fd35e6580ba11930ee985cb2c9df2ff6732`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf5f8e552c2050977df2b6d28c9de66bc54edaa05382348c87117b537a64231f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7ccadf03638a1cba9dbb86ab3188c505a39f3998724b9c928208be40a2a7dee`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb78bd5909c3d426a8909433e1e3eb8a34af9415b4cdb91511323d108f56c858`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `095ff7e3fe5be43e2f7804defff58987c295b99e791fb24422093c14fc87aeaf`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1ee7ff49be7767b25abe5b00ddb83cd36dd8061bd3dda436c81212b6f919458a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1ae7c9ce255013e53e576f99ebfb5a6a4dda3a98ed7dd3e1490ca8592a22fde`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02047686d42828941c866dbafc32f6913b6423c5616622c29ae55b2af14eb046`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `34c0a676d514de48248d34ef024099b6f90956358dc8a6abc6b9a5218a0b85ea`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd1695149c77349725f9e9b59df7b26a5e541b569888b58a9bfb5960da01d6fb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70ffb4642e1a6984f0e55448142ba4f16c74b052ba5d36cbb2e172649c4d0487`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed2549f2e70fc2f43afced7da38da4fafb7ce917de52f41065593c1fa347a93f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e50f2e0dc0ce58a5918668b5b6e90fd981d17a27243e718853b5803b37e0cf3f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f732706d3fbb077484022d2b3716f6209db70d040fa547c3a095e6d0feb3fbd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6dc4d37adde86800eadb9c5d9b6ab5e515c155b387235d14ad16dd6b91a2f092`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `56351a2f468ff0208ee67c5e2be640a12b74e1228c45be09f4360bc7186ed937`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ee73b7090f964f2fbb18c1f37c58d5f7be02d9ec261df38b2064176832bf908`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64c7590d159aed620a5c64afad5ff3cc6921b2a97ba68ac7bc6fefe868f41bed`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ef8faeb64bc88658dc7179cac3f6045079f3497857f36362588e32740d1a4bba`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55aadf72c8ea72ec1f74e9edc1a92e84dfdeed6338b7b680e3c2fc8633c81b3c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6de0ca1d65f54b5370509752a58c1aab6b79919abf914ffe6844017fcb0db7ec`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53c5bba607c4c4673782b2b63db5358495cdd8592c1f68fef20ff97e6bd933d3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0edc2e7cdc5015245d3587b6b9423ffb45d86d6cf53d9663deda798b636763e4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84b3e28c8c01d0feb006d6b3c64523ebe2923e3a76a660d061457a423773203c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e9feada42cff562dd39ddc59a9f59e42e955da233f566d7648eec480acb2fd4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca0b56e32f1d47f44e1d809f14d5fd2b98e332537c43fa28a400b76ac9ffca90`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `256967760524cce61fec70abf0cb359c49b144f1e526a7fb3cb33df8a9a4b60a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ba712c0bf8df8c735b61e1aa57708e44bd3bc35be9e1c8ccb1072c9379422b1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d76b0ffc19ac731f536b6e7a6f56a5da77b0be44901b273330367d144ede1d8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7cc37b85d1940473b8807410dacdeb1b24104f82e84b099f892665e03068a7b3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7fad15f0dcd41273b75bd1e170626ffd0f7b5d47977bf4bc3c014d955025bf47`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `image/color` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `588b9b3232ef6c2995edfaad5b189de991727b9c4d622b3226dc130f1941927c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dbc03adadeda7fe2c95e58fa05dda488ed7a3ec976ed36bdac8cf1839ba8d4ac`.

I independently checked pinned source correspondence and replayed normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `db113a973daefe7c1bdd7ed7f21bfb9000a9f4e034d5b50db59bddbe7b87130b`.

I independently checked the pinned correspondence and replayed the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `2794ea1f803d9fa4a616a605be5b1885661364936abd0f467ea85f998edc23fc`.

I independently checked the pinned correspondence and reproduced the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `26d35484e52419b4c1ed517c139d67d9b7892d99107199a81aaa72027d4a809a`.

I independently rechecked the pinned correspondence and replayed the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `ff98ccc70f5f4cf1e5a90e1a98de3078106a71355da9a8a5962c502ef41da487`.

I independently rechecked the pinned correspondence and replayed the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `158245dbaed3602d46df6025223ef2989c633177beded6638b32b1fd28b0b7e9`.

I independently rechecked the pinned correspondence and replayed the normalized `image/color` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `f9120512284565a01a11ca3f13b2cee1ed47701bd8257afaac187099f99eab42`.

I independently checked the pinned correspondence and replayed the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `1b2bde86d003d0aa73f6a2ef720c25e9117749646226bb9c4aaaf018750f6e74`.

I independently checked the pinned correspondence and replayed the normalized `image/color` comparison and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `29dfd6213404b69b46cbd5e963af1e5549dd734927b630d1e4659780fe50edf7`.

I independently rechecked the pinned correspondence and replayed the normalized `image/color` comparison and controls on Go 1.27.0, darwin/arm64. The preceding digest was `b377419ba7de9bb3393c72552f9f2abc99611c35589f37d8bb96686dd587e833`.

I rechecked the pinned correspondence and confirmed the normalized `image/color` differential and control results on Go 1.27.0, darwin/arm64. The preceding digest was `4691ccbd0c8a0ac32c093e0fa06668f46985b23d047de2b4f5959b523d341069`.

I rechecked pinned source correspondence and independently reproduced the normalized `image/color` comparison and mutation-control results on Go 1.27.0, darwin/arm64. The preceding evidence digest was `a343d6ce9b9938389bdebd859d48a8062702bf01f9a4f7d05d634cded49fc1ee`.

After the next coverage batch I independently checked the same pinned source correspondence and reproduced the comparison and mutation-control results with the normalized `image/color` run on Go 1.27.0, darwin/arm64. The previous digest was `98af0b7c002d2441b4c4b0fd8daf72e9f7fced4cd01655367833af3cbcf4d7bd`.

I independently checked the unchanged pinned source correspondence after integrating the batch and reran the normalized `image/color` comparisons and controls on Go 1.27.0, darwin/arm64. The run confirmed that all 61,296 inputs matched and swapping red and green failed 192 control inputs. The preceding evidence digest was `a9d514b3889217f0f7cd0665309e386c739da01bbdfc6af619c464f6f013e45c`.

On 2026-11-26, a separate Codex reviewer who did not author the model checked all four unsigned casts and their order in the pinned Go method. The Lean zero extensions have the same widths. The theorem fixes the value and position of every output for all channel tuples. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L42-L53)

The direct comparison checked the exact ordered tuple in Go and Lean on darwin/arm64 with Go 1.27.0. All 61,296 cases agreed, including 1,296 boundary tuples and 20,000 samples per seed for 17, 2718 and 65537. The independent control crossed 0, 1, 0x8000 and 0xffff in all four fields. It found zero Go failures and 192 failures for swapped red and green channels. For example, (0, 1, 0, 0) distinguishes the two orders. [Reviewer program](controls/RGBA64RGBA/main.go)

```sh
make proof
make diff TARGET=image/color
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/image/color/controls/RGBA64RGBA/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `1ae91374d5d6ff162aebc1d4d96990848eab4bcd6be47c4e234f044431f40126`.
