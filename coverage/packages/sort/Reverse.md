# Independent review of `sort.Reverse`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The wrapper preserves Len and Swap dispatch and reverses the Less arguments. The native control distinguishes reversed comparator order from mistakes in those other callbacks.

Evidence SHA-256: `eec7166137280ee963038a9cb0f901c85a4a6a4d11271939f6771b30f3647f34`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Reverse.lean) · [Comparison](../../../difftest/sort/reverse/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bc6960b8916778d2e29a49c8ee6f300ae60c91688c234cf21d984c3c221cf68c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c9763fd7b98fb9b6946523c085c8a264f11fa6dd658b2734071061e29319a55e`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b91aaaaca33bf023d7ef4780f3953ca0deda831a8bfbc2b57cbcbcd6c3ec9d0d`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `537fe30c0467a3f09cd1a1e9e036f0538552e03e70bcd4e0d30301d223f72232`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5df9849e5048afded35589b35eb0bb6305173b652f03e3156d86404d8f823609`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `db26dd550c94cad9a9478ab8c71d6d82ccb893bf6a37852393b01bb48bbaba42`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `c2c70e2f580bc4de99af847b08522ffd0ac163faa35b423046681f344e7e42ae`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `e411e761114deb7f7c7e64d9e160c029d50c3381cfaaddacf8801c6e3ccff30c`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `943cb149fe542a256867217b26166e30267df72ffb31951d144282cb2edc47e2`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `45d744e42d02bd6375220206f00c9de65034b27be1722fa921b2ed7d57a68f91`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `11ad7c9a30d49e575d2a536cb449512f2469d4aa537716a08cc2836dc0b8e145`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `748d80e3e06ef7d1a71214d9dca04dab7fb696aa6192d1a78911433ebe0e5ac9`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `f7cb6ce250cb145fcd845e9cf6eae31cefd0e25ff13f70a69860189137f49e8a`.

Construction wraps the interface without making a callback. Only Less exchanges arguments; Len and Swap retain their original calls. The control rejected untouched Less arguments, reversed Swap arguments and a premature Len call on 3, 2 and 4 fixtures.

Pinned Go 1.27.0 and Lean agreed on 4 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bc9015fd3dad0f5c7fbcb2bf1b39040db0bd349fcf1086947877610a4b93def`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `154526d26b45dedab7ae907cd336d6fc8b9863fc7ec0f5f44d6ef302368dfeb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dbbdd8a33cfff45a3cf2d854614685388766930996d61be4a7f95e7b92cc19e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b422b36e59f78387dcd9e891eb9dcfb33d88fe6ecc7f1216e43a65ce084e133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `918807cbd83c79dfdf7d99398fa2e5f08b04abbd66414856b2c41ddefc867737`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9cc13f3f8fc0e62c739c82e09379f1f7180dd9deee47507a7dfea16f72a80e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af937e5acb91f95d9d6ad289a9715a50b7040aa2e0319869cb2991539e9652e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10eb1c747d426995ba9683569c81938b6a88ce81a3aba2aaf8b271cf88736161`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `529a30a2e39fe6de80d90e70eb2e5cba0de993dc87b222b7535c3279c095cff9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e0d2f44f25bcce520efa5a5e5ae2b86e284b9cee916a7857b688ab80ea3ba09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34e7eed2cda321ac6cb2d185b1868678f2267ea776e744a9bbd18b43a0666d4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5b56ca4939cc6eb01b4bc2986a06266c681ba4514ca1e6b4f24c4e15667c16c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a477656d6a6966311489234916eddd509e482be341af8518fc07c26e3080cab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed10495ed3ab144be9994df9030515e1d412f0b283700a169cde73745f5ff3b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `162157d079c461501036ad0deb94465be70834d779d985b800e043d22b649ae0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `696727e655f47f1158c829fcc673587d5a7ab267df1e5f5f02d2ed3c23b0fc97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0002de62f42dc8c2a5e11999adac0fdf5bd6e688aaa337f7f758d375ea60492`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28e443caca3e8e0c1c28ac1cbe3cb40f690fd434d7413c8ca7a3ec04cd1b2a48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43adbd7ce11ed3acedbebb215bb7271458f2f8963ef1dc40eac2b39fd9a07959`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1169ca8d38f3e4ca245e40f11fb0f7d20ee73b95df50a42078fd0e876119815c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df3f43ff6179079d71281c400943400f97d77cd21282565efc2cbde807e95c19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `929dcdf5d48ac27b5016021123a31b52837b86b668de22c61c63452129da34a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea5b50b22d61e4b09d4145e8f1ec78d5642442387d11e850bb518b2de972222d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac60574284e76a0c40c2e3aed00691e75f6ca347bb32b851e497aec419592b2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f2c93068a0921fef1576ab3710c79cd27c02a1e9cbe756e18bfb63b1f3c6033`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95bffd3152d74ce4c1fb3870f311f0a9c4d682f639224ec913ff6656fca04c69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `797cb3def12943bd0dd3ad4de70c39f8198f74d3c732565b40932be925082773`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb56e36d52d589ab61ec11a5603033500bb0177b4690841e5a34c57042c84ed2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9065a513d71d48349c055822090dae8ab84a08dda4f10866838377f5f58d306`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b8034d376949cdd3d4184c1aa04cd5bda0d79c9cb876ad0ca9eeb3240a159d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34a980de52f5898199ded6d6dde0004cdf0bf732a3e69262b5fe93461c6cf271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b600a6803fe5c1a3974bdfac92b3936b16861f8a48be2dfd2e3639f25f5ffae0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b23d9cd2f26295699b96b8a119422b212d1f4e12c0ada502346a93d8982fba44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5e4386050749a75b48d7b9740b91b175dcd5859c39e58c84fbee7d6e68d1bd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `866cc8b1f9137d8583abe8931dca7f66a744753102ad6eefa77eb4ac118351a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5b8687b84d7c03301e064b40f28355efe9cfc1146a33afe0a16087f082f7310`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0d84358518d1afc6c3903bed59b49ed022cbd03e47a975a8dd813770f68f906`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3edd668bf306069c47dcaa7acf70884dd101f10686999a0e319607ffb7f308ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `713f90374722b4bc2d4f518c575662792d5d338f8177e2923fe0b3fed2177aec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c1b3277190ceda8d1d5e662b31ccb79be9258b99588fc30d9dbfabc5773c861`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41180f449ea88b8ff3b55b888957ba78b02fbf877d2fad8ebee3fde822f39459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c10e5fa1eb2c0d491206f164f38091f8c9516fc4fdeb9a4be1a8e5c2f5005a03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79826bf5ed5700ace54167111893fe8154d33480957332f96e9233d77b4545cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42d1f0568c86256d419e5aa82b6a363c587785d709476900a94949d431c676d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `534c2510f73377aaaeb2f04e79678c09679d2d5c4778f158006578b1cdc5abf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f725aec5d1d48ddd84bd472c72bdc920f5619302cd0ddf55974692d95d7f78c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9467180d3bc6c13ec284e2a1b9e75f3658b4b5ad945eb2b4829c0a11452c67de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc5c83cf0829cab1007a9b9ac5c738134b2000e90103e3b6bdc8ca6e6dd5b03b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9a258a939aa29d13128c25e57f5ef696e9c2cbd644058954dcfe91ae3b7b92e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6cf1bf985d391084e8431fa90224e9d56f911610e164bc8528c9e62af230536`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70b1abaa98d45689550a85d164f9e0fd1d4215dedf91e5986b6bfe8a3035902a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23657c1840ca59eee7179658824c458b4b8661daf99d63c3caee5fb463aaddb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22bb5706f2ea838c5fc93835e87d6614a58048c9f08b67526e290262ad4ee06e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23524cbef61f22ea48fad63870af621d767d1bfb8c0ed8598387da681fe59eaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bfd251469e1744beb1c01ae210024a29c1844d4a8dc4ebf9b22f58cc78057bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adfd6ac586dab16705b1991465ee657d7f98cfb6f272051e17f19812fc3ae751`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15a6f65fd02bc27a88dc1bf645b8df131168d927bf7571ab13df52eaa5b39877`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c27dfcb8173137465ae13c8cd28225c345432db84969c526865765b70079e19b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d1c5ba3fd7cb8659402447208c11104a1011963329f738057eabf063ac4171a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4762514bd49c445912c794de5b662ffe44b3cad2ec698166124e458242c1f83e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4a0f669b67918cff42f54cc5eeff85635a3103b6732feeb81c0a118dd402a37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44f0662b63fbb0680b2264b070140d77e1a2a5b9c2d013e59dd8990085432809`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9ba95b5f13c2cba5dbfd63cd426e231a57e72a0f19d932432a7915f01d52192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7af266f45f8be3a336a6a0dbc018a46c81450c537a4fa7d681644cfaf5dd2e18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffaee1e2e6dc5afd80d834b238e4995f99f5f0cb948ddec7d4c768f88a5fabf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b61df6814ec77bd794499c6179170a51418cf3a5e9203725b5c77d8aee2eeecd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb713c12f7d537d0e23878db7a6f5be7607701fec799512f292ae98dc1cb8ad1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ccaf22d22e4f963bd97a97c407d5a889c7740935551eafc1b0253190adcd0d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd43f9c037571c66fca39d0b2a6aac4688553cf9b5355e3dd0d4738b7dce7aea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `707376822c03e1cd3b46a6d293ddb41786763d0729dbfd7d9e3f9db4a5472878`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4b452643b96cb6f92c5d15a1713d59d01d5f08912db5484c73603006ed5c7ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e05412cb8ef0e0f7cff615893b464294ba0f097af8e2f2aa888195429a1b01c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbd02ee0291b6599a7e41d655e1e6a02c23af44316029e90d13bcaf64697d46d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0a2644ed1f0709edb5975281d5017f923717929c011f8972da9cce232a9f16e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `351766006833ecebe42cd4097c917d8079fc2115812d4ecd678653097501e666`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ebf75a269282689f0b30e9166bd14577e6bc957a2e42f79a1f3afd172a252a8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b2aab4d92a1389b198f3dcffac04cab56b19a8e0495ba7e8ed658ded8a711788`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dfada93d9b441583f2d4a23a332ecc5f47fd79ea70488dc805fc6efaf2346b7b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `258bf7cae6309345eed3219a2057f6e47a6da14d9c38c28ca3a80a2e3d09bafa`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70b2c5816f83d02265856983a177beaab588675a91131baf953a2c070fd5ae4b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ebc40e9758ec0651a26ead5ddf31d514b240c231915c5081c743fe99e41a98ad`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff846e7c51b2e9391fbc97dad565deb3b5cb0399297cb9cba931281911d011d9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e21c58a12f64108284fd390d472525a375d5ab19f69691a89d75e9c08e8383b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `857a4a993809c5a00279a3a2823f62740eaa2140be4ab594fe7244b0bdcb4426`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50572088bc0d8a37a08ac1b41e2b206a264cbdb415d8827b28e479cb2919f973`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7c9d89a8d78861643bbefe9f847ac2f127f4ddc4ddb2ec10c513ad4b17f489d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed7fbe90dba1338965bb1d0651f91be0950d4b7165875b8c2cf2aac31975041d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d97bf2cb2441a4fdaf7b9c47318dfaadcd9eb4dd79dfb4f91aacc53581e0525`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ac04546375bbcb8d80fb95741cd2b85652d7b1701f660d18ff177c28f134bdc`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8847ae8158c533db9af016555ada0a818599ee3adab0b1af0328818d6418f0f1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a49b23b21b6af7642b438623176da77bbc9b401e0a26c4b20eb9c63ef5496542`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd681ba4d7b1a6a586bc1acccbea5ccf71bb528c567b53ae4ded60c55fec8b99`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `248e5caf6b2b99e8efe2e2d150452616ad22a3d91781c1376a42bfaac817e698`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89010dbcde42b241d104a073fe17c9e1c2263aa5378139d6ca8dfd4f8ef95890`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc29076c32da9e51dec67c90314b5b99d32fd3111228df137c860bb5badd7b5f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c24ee234e1b34fe02a3271ab79811e8451f6a8daf39fa9ca3fc5a206173aa8b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54f4303aaa50ffd70c487193069a5b9564e12953357ad8faa014c13bd0c37cd4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `05efd1a56272cad19e0e4dd29b5773390f5c637b99a6f2965622199fb03078e6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e300010941e05f7ee59a025d2fe4ec1f11ac23b89a2a030be9ad0e972fe6c56a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f1d128857e53d5761407103e0a97bf86329e1aafe5a4bcef7c8d4201fc27c0a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `480943091f9aa2f1b802d24711f39397ace38a8aec7bf6719da6a176a27c0ab1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `515af30f11f582b6bfb8a72634f1a4d4def4b8369f1717d1e2078a125307b643`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `739c7c12a26c45f32ffbc612f9ab1d3a4988a0d33413ba0601965df5229a3bf6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6963f5097144a4ed76367647d663c8aaf649490d637494d1fad8e97053b3ff02`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17e6d2c0a3f3fbed5f14363ea3cd7c6fc0772a29008ef6b9acac121e92b2d0bc`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc3f435f1e5ec79548f5be875639fadc03202189d227fab579d743eab879f581`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `000296d2dfbfadc77cc31e34e3a854e38022ab04f454e499e135b6bf3a9ba38b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc284f6401410066ff4b35d0bd2032821d1c16c1b2211fc7c2eeffa47d7e97b9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `347ea346aa4c209a6c4b4d92f141f5a02845a1e06eaa3cc43b91f0a80dcfcdc5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea23dd6986daa5b70dde48749fc6dcffe1da42ff3e2b7b0ee1058675382f4db8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2783d5c78dc22c268ff6dbd7683ff06055de09e0b39695c46c054d8f7ba7c773`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `730d01c81c77b0c9afa21ddf98b2b6dcff762916f2b8fa0d8f37a62c0156af2d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6b25bd12252738427780f303e352a74319a6e245d32373f04422adf07d3edadf`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `294cf77b7a348093aa4839abe0e70b44c8fc1233ed4aa0c58e27e73197791fad`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7cdd65a6ffd5a2123cd6b09331b35b52acb138124d9d4e5f8d60c4144e158cbb`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `082ea681d2601472f2b52dbd72f3d5e0d7dd3815cbe4f6d8fe2179100a1d4371`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `73c3e8f6a77d5abc9c343c341a5492c961f257b6b8e11d96ecfd7f9c2d0940ef`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08539eab850ab1c7b8a1a7d54a5791755ba61445e74ac5414adb7d1ce8f06a99`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `345af02ec991b4faf832192505a6ea2801b9aa5e5f43b9809ec88f3ed5be360d`.

Go embeds the supplied interface and overrides Less to exchange its arguments. The embedded methods delegate Len and Swap unchanged. Lean proves all three equations with parametric callback outcomes and abstracts interface identity and allocation. The Go driver exercises every method of the returned interface and independently checks the recorded arguments and returns. A separate case checks Less panic identity and the callback effect before the panic. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/sort.go#L90-L104) · [Lean model](../../../lean/GoLean/Sort/Reverse.lean)

Go 1.27.0 and Lean agreed on four boundary index pairs and 60,000 samples on darwin/arm64, using seeds 17, 2718 and 65537. Go passed four independent fixtures, including panic propagation from each method. Leaving Less unchanged failed three fixtures. Exchanging the arguments to Swap failed two. Calling Len while constructing the wrapper failed all four, including the case where Len should panic only when invoked on the returned interface. [Differential comparison](../../../difftest/sort/reverse/check.go) · [Reviewer control](controls/Interface/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/Interface/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 4 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/Reverse.lean) · [Comparison](../../../difftest/sort/reverse/check.go) · [Control](../../../coverage/packages/sort/controls/Interface/main.go)

The theorem checks all three method results under the scoped interface abstraction. The control rejected a wrapper calling Len during construction on all four fixtures.

Previous evidence SHA-256 `3887a363e23f31e1469c854e40cb20726d45dc2b7fd5278de146a38e16fa05d2`.

Previous evidence digest `c7b105b717260b27a950a68229c4766d85c8eb5b355b8e393bcf8251a0ced2b9`.
