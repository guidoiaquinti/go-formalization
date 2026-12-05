# Independent review of `math.Frexp`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Frexp.lean) · [Comparison](../../../difftest/math/frexp/check.go)

Evidence SHA-256: `ad901d37a07ed2071bd47b897d061e974362bcd27c3e5a8fe9f681171c491a47`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c91c4748a2ee5f59284c3aa6e73ebe34e083d7108021ed7351eb59f9863ecee0`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0e490840a6ecc63e5b25bb72ec729bb3c57ffe99d6428711eda051f460735ce2`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c5c0dd357b70ca3e9f5a64d5d27aef41c8d505c92c1986735eadd66ffe13e2f3`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3a0a1573467f69ce56e215ed5475da47141b9cf47d97c13f019fab118ecf169f`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `556104bae15509fe67f4ed2891560d65f9227ea4e31d51d425ecf9bc48ab95e2`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ca031638eaf003525b8791d48277dd23a69117462a42629d13ed0d83f8b1af12`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `e96813f91069893073ffe8e204c76c3685da94feb9659a1eded28e4778193d16`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a5d48f83d55e82b8418434c1a4dd9f8d2dbeea36ca8ce378fac9e3c6bac8d088`.

I independently replayed 336 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The comparison also passed with compiler intrinsics disabled. The registered control passed. The reviewed source files match the integrated files. Previous digest `8563ebbf866e87f360e47a7133ca9728d084b89c2d509ffca0027ce5c4e569a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b0f7bdc8fc05951ec72338ab28ab5f88dac2e72e3b41d814d4ff1be4fe28f0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8e77d066995d246b0e2b494131b15386275ea1c7e4ccd56a11e9e851a88ec15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22277b9544018d43e909902c18cbde3feee50b71cdc088d792ab021064939a0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3ffd472ba1c18e6da18b22de9093f800d7614294045c3aca2b85e5f5d3ccf24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62942e3be2f9dc917cbad84d8b83f68cc25b12dccb1c5e0ad3df27cb16fbaafc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c83528d7ace2cc28edde67a91bfe5cd6b34597165ddf8f4e61c37574c149b42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ded46be788735bebed5f76b3f17a74ae4df1acceecb1b10490e5bbf936911f13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `778579e84d2f9291ae323e19ed2fce5e26640f03150d39a9c06e2dfa01c2a3eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f228d554780b16e9db8b8f7f4ab3c607e7b965d6c7c66145a386d1695de51216`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bbb89cc839cfcf0ce2b52ca84e9ce71dbb04f790c4d1ceec9457d8e4f3305c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40fe6621df9b9e2ca4aea689e3e3367f060f7e86bb613586a9d92e016de4c3dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91f3380b1616266c48a067530bf2d7156dd27e71afd1fe329b87e7ca7f13f03e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6514fe8d410ebc3c82fc1836fe67b08d374f41848fbb8a5749cafcb80104883c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e579221fac6c40d07aeb17033faf7c84a1f83b39bc7f1ea6b674227acdaff47c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `684ccf4ec6db9cd21590be2604cf82a038a8f6d8c528838bdd536acab55ac9e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6727f2f952603e03e633320c6bc58cb96f6f5424f7b723e6d0d640f142f83c10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1102c43c5b172704d0ea593c0633e9caf5e5b040a977d1066a183dabd54503d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39c55288ffbf5dca1a5a6ed2320cfe6d42960be00839b8187a1a67f994ec9a1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54f97ec956300655fd9da4da15de54ded3597109310e22f99e9ae2934f0f5b0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `055049cc692092512d4cfcf1d89f6c3ae0c78efbffb9d294317e0c5523d266d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c7f4fe3d404346309785e7fb90dd8f7e1db84d80c6714cbc1549612c459508e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc58905f914bb5a43182e5e88109bf0057194a9d76610b206fe3d5213d59f73d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7d275225c1cde615eea02819cce07fa498ea1d41b8af97a733779dff8332678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41b99c35095778b89e16be19c9a4d57b8f563e8a838a33ebeac0c0c59dfa3dfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1313eeb894db6d298e11ea862169bd723f7bb234824b1d2eecc9b91517e7cb8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8288c3b09c1f485070b97913a5dc25e70d658742174e15efd227e481485d882`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `332c01d73866e3bb4a4b9195e4664c329459f4daca1167e0637938678a4ec706`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6c6c4290007cd87eb481002fca41f4b9e6f3350a16ed3078948018619e00cc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c2975b2554f11fd8e44810394501f0c9294f1068485537f8ef1a607be39d80b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba5b20c476b180145021aa5707b6fd33914b090f7a81b9252d4f083fdd4d7088`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21f4f5d1ad50ddfcd9fe69fa20bc0016b3ef9795286748f44b44ba5104bcbc56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c06de5aa8ebbf42c3a9f0d8e572674754628bb6078d4e04f23471fb04bae74b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16a9c59e7062d27b48e817721c2f7908d1c48479ca9e30245b5c893f6489d286`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `471653f1e835f94a9eb7d960e5ab244bd2fc04bc45264e3da5af6a0c123da3b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40bac7de08437116cd0edd52b999fcbfc813c33cb2e9a173badfb940aadb0a93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42680b7167a75af2f6ca5ab98c48916ee22ba1596ae4e35770649785bd26efab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f492eabde61df5e6a836ccad7f281596019a45cc0cb4cbbdd28774cdc90daad6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `035d126b03484c554f73f244ccab5480da389a2c59a97d47b7a6b0d666a7677f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `804764ff71368110def26a5948a068c77d7414ec5ea67dcf1e748ac186857068`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00985b1204d28307919c7809fe47d5601a6795a98cd5be09231c6c679f4a1fb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd6e857857acafa35e2711d134519f59e4ec39c30b5fee7fa5c5aa74050ee08e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1fc5b8672b4ce7c3993347290d030fd5b01e4eb50edf0fe3d8501e0277d4186`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1439e4f884da6a94494b04229842c034b23c09f06dab6d80392dcb16dc463c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2ce5314070bf44c36694482cc7c3f8f5021968d2a1c70955bf8fe342d60bba0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `950a72d093e43e228e01b1a4ee57244bcf71b40d9dd613980fb7c4bad12fa640`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02ad170d35bd36b99d4c3dad9a1bc786196b75a45f1f7cd28788879d33763387`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50ec1c3a8a14feb98804010ff8cee66ae2d59639f4c01d453e1ba2a43459a0c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1ecbf22757720551e88daa3d7105befba8a964fecfde58e55ab288dfcd11c81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `761887a57c8be18e923022d70d4969e2f1008fe4690ecdf57fc030c3c584a276`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbde3d541c1212604c114189bce1dcef455e2d90d257cb1e4a73789a9da7d783`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60afb1161cc1e2e6d0f27dfb7c5a8f99c3fa088be6f754d4b504958f4504f7f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `040b6732449b0284b33d04d66bb626f7996a95b3d1441187f0e02ff65f5fb5da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf96ecb55445311848bb8ac9bcae6c934bdd57d81ccbd78a9af7b0d803e6d550`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `265b5b59af327bda4c8795672683f3a4ec5385b5b07ab48511de3387837a32c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2584e88142df4c496415e6355b4a47954b055a39dee25a3dbb7dc378278c1e8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c840223e56b1868c291a24ae7cf6e9cb4c34b155620295a4cfeca32720af43b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9f362e44fe1f3bb88c83fd9f783f92392865070a23bcbbdb342a19fba0d6627`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b02908e00762b1829c46e20cae6c180a6f309d9b63fa9e00997172e11592d23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a8e3f742edb7596bba1379e16d50ab2a8cf43a630d64a89137fd596d73bedfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4887d1400e8898793ba4d788364dc18f74bc1ff2016ed8ca61d68ace3b1b49d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e3e55165e759540317f8ad69af47fee5ca752e66c2ebb9dc2804101f681c1fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90cf6e7f186b150cd5101fe42de1fdaad2446b05c0cce3fcd6fcdac248d7222c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79af59048cdcf4ead26879a7746d044df4cd03c67e114d149fea3e1895624e10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a885eaa77c7cb2cb2673b63e331b46deb5877468798ab970e3ff65629adc1863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `721aca1ff7426065880d45cef311961446eb81fcbe55803617611b439ce742ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cdb61c4420e92220625388022e27a823b1c52b6ce5f18d83f1f0a5a4a19f76e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32bf316497d78fa03e0c456970223cbf4be05f3460071c08a8014488ead9d839`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c90c7e1ed38d29ee569f4a80ae296e0907415415f6cc999b1328558aca89a828`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84a151f32906287f553517c653b2e495e3de397a1ea5e5814864b2b0cb5a30c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c6cdd6806b12a6901cf0fd3aa18263ce9dc2bb9692db050f0f5bcbf5b6df56a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb47068beb13373eb0f5711ce8946ef2df11783ed2c88bc8e48caaa85c4594a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4ebe2e5c2a31dae93b85fef1b800b507a7fda26bd81d8d5256aded570464fc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b90e96593bf95de38aedaf53cad285a539e3da7026555a6c7d259edc150ebcbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d4aaf0dea080911ae45cd2a389fa7eca443e249b5adb79128d71fb8202732ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `170bb3efd62f78cbd52722db56149f7636a02d2190d2ed35540cd35634235e46`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d5a68eda81492406f981c8999c41bbbf01a48c910c7330f4d9cf6c52a6e508e8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe5eca06fb4b37733bfd72eeaf10f0aa304c51aceb32c03cb29a70f1fd3a1474`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7e0284afbad8513ee13dafc8531f915bc4c043960fd183a8c70299b383e9890`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4304579651f2b85297e92cb1581553256abcb12ea12fb5ebf9630d862249644b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc15b601aec691371bb56c0b0cd313c7ac93541cd4899656bbe83e4bff90bf74`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97f0817f0d6e476e4244c75b75e3117a9d15213fd25910a3aed76f8996504910`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `430b68e5a3b4805607854346f2c8f2f6b82e88d262669b61b94675e14bc8356e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37047d20f75eb1fe8de67b95cf3eb12fe6fc39cddacc3f2851756829a4a717ae`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4054543879484f29d3a41e9af9dc01db5edf6b22f8d58df238072c72583cb66`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `40fdb7cdaca601477ba758ab6f50d43246cdff6e0f23f5032249051146cf6ae6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e1a0b287589f41e45406e7472dface47724dea747d9322b427e3d38a0714944`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `76604ce9462b71862b861e97d4723813fd74a16844716a88f7222d36d18c5d21`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db1d2f85315ae4bda2b8e1e2d688d8f587cd6795ef0a063863a2c7a98170b723`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63e4763bb46a83da311239c19c1dec1b6db9fd0d0b20b754ddeda3a83f8cd4ae`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `802178f146c52d12da8788999e7f2f2bc6649adaeb57f8feb12d94445338ac7d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92d5190ff5363977b8fcab3c4539ea7961db7dcc9c79d7f0e0e5b69bf99fb872`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `527f1b0db839a830bff3cc86d6511464af03937e41722c0bd332a7f61a13c0b1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2511c3575634ede46e5f199455067ef63a1e446f17ed62cf2157b12b5a160921`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca6ddd00dad27dcd834ea006a69d21dfea9c0b2a823c763fdee25948af7d32b0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de7539f71e607a49d7d11ded0ccb7e996b9767efa22cc771150fc73440d81492`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59fd6d84d5161a4edfdd843b8410f3c66247245906b4aa8fe733af28edbba797`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eeb1c30f6f4350c6acb914b6929bedd95c11daf843e3bd13f152260b50b62316`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `86aed8d4e0441a42a37740d1d09f3f5115faf7294114eb0f46bbefac84464b6f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `122abde7c0da4e3bf0154579023b32d868ad71a0cde70cbd58b98caaa3ad9ad1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1485e108502c3668e08a5537c921448accab08f5c98c634b793d72a73f1d1a8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d076fd4ddbf6a015e24fe2de9b0145147187df18cc4b8c8889f483c2fa64f405`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42fa2a67c930d54505880da66223c07146b8abd3a34a1539c583b763be73c66b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `11d93dadd79813406f0d7d0e4073799ef04ac8605ca325c17753b4aa75867529`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `324e21350400b02efa47ae9b40ad3f94b28d8642673d39099e63c7a525785459`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66d512d09e13c397d2e0ddfe7472be4ac5f68116e5b43ef908295a0c4fec3475`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ad640cf758a2741f26aa44fd89afa12fab5285daec5fdabaf8b3100e1901f68`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3cbc9c2de019bf8f0888edd46662f56bdb16bb751455e309e81a0020cb8d65b6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2de399c90616450a2aeab47550f4aff054e1888428037c66733248d461ac679`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `db879128aee73457e4d98a103e3e61bbd9c453d4616368a8bc7c5e13937436ca`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `acc5259a95d2a9e0c8ebadbc68599e50fb43ecd0be510bab472bf8127a5751d2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d0f2767648aa002115f3fc7d573ba0964f0a99ac6ea297336d105b5641770c4d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d8724262ccac75e3d630a994153b3d1bd210dae52087aa768c3ae263682a9192`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `be4812bb260f34e1b502ac9691d0b1e8a13e7f8c4bf8162c48903fa3df26d3c9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4ff83b6a55788a86e45d876b3320f37dc8b925d970822541903a73745a3d830d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `aee9bd2d2a4c2b8aaa35153c9af9adf49c0393fcb1365c3ad34edbef18ca4908`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3a20eaff922e99c659f56f87634f64f33404859ad170324405cfc1bd3b2af1a4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `202186823ee8cd7d2d59058dc98f46010d1b746fb06b59079134769233719253`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `43a006a5ceafa86966a59cdbed8f92928c7a0bdc453afef174435c0b9589855e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7b1a21d8a3d90aa276938f02f95812c1ea5655f8ffb4e39e856a055c48359054`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `fe04e86044aa5c0752b62287efa5adc4983f2074831685b87187ca0bc47f1796`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `52bc95bf93b4e4731315cf80b6be7603ce29d5787a05e09e48eaede964421411`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7f7769236c78852df341f3c215af057e67339f2da8fdf4ffe36c180656880764`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9f3bf1832312d521256f54cc375a29266ce2a42c068b9e040d19fbd11cd6e8ef`.

The Go source preserves signed zeros, infinities and NaN words and returns exponent zero for them. Otherwise it normalizes the input, sets the fraction’s exponent field to 1022, and adjusts the returned exponent. Multiplication by 2^52 on a nonzero subnormal is exact. If its top payload bit is at position k, normalization moves that bit into the implicit leading position and shifts the remaining bits into the fraction field. The Lean theorem expresses the same result using the original fields and k. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/math/frexp.go#L17-L39) · [Pinned normalization](https://github.com/golang/go/blob/go1.27.0/src/math/bits.go#L59-L67) · [Lean model](../../../lean/GoLean/Math/Frexp.lean)

Go and Lean compare both the exact returned word and integer exponent against independent field arithmetic, including NaN signs and payloads. Go 1.27.0 on darwin/arm64 agreed on 336 boundaries and 60,000 samples under each profile. The samples use seeds 17, 2718 and 65537. The second profile disables compiler intrinsics in the driver and math package. The native wrapper selects the Go implementation on this platform. [Differential comparison](../../../difftest/math/frexp/check.go)

Go passed all ten independent fixtures in both profiles. Bypassing subnormal normalization failed three fixtures. Omitting the exponent increment failed the six finite nonzero fixtures. [Reviewer control](controls/FrexpLdexp/main.go)

```sh
make verify TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/controls/FrexpLdexp/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math=-d=ssa/intrinsics/off coverage/packages/math/controls/FrexpLdexp/main.go
```
