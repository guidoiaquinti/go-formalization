# Independent review of `math.Modf`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Modf.lean) · [Comparison](../../../difftest/math/modf/check.go)

Evidence SHA-256: `39c097c5c59b8aac799ffb5b143002661b1003aadee85cb8ec32229614d7b1c7`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d139a21051000c95f2bf0c3bbaadc2d42772f65e8e70cd2c2f5a5064fcd8ffc9`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cc4bac11adc21754018f97f891e3a6e335c2599c356d9d8b5a7b2b0e7b0f2186`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `728b7591aa5b5c7172fbac3f0b85bc054e15f9fbbc3de3da700587dc787d0f37`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e447c1f5b35c31af044dbf328fc0c2f185e038cb92126bfc7e1eb6619584b382`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `51a28c60c051bc233c20e8acf1a94dc21f93a2182563fe284faf775da26ddb9e`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e132c8bd84c01d4fd7cab3c6bbbc9c34d161a48b45b1b9b70e670f1e689b3bdb`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `37d476ac068b51f5f5e5b0871ce1ff6535b393172ddbf2c1786565aa9145f9d9`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7c56c95591f0bbca3608e9dc0a863b098459a3ad607121a6502930d4013d839a`.

I independently replayed 672 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The comparison also passed with compiler intrinsics disabled. The registered control passed. The reviewed source files match the integrated files. Previous digest `de8daa6180480489768b3de8ff755f8267c2d5bb19c1b4ab49c621cd26d3df7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71095603ce0404bcaa907a6d54b0b347f98287e1795d4fa5866928a0e575814f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8495cd7decbf535837b8ea9f153be4f4c18381f2111ca504827d9fc2d78a53f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `751ada549a03003f3425e7a9fa6b6e25986e0f117b6158a34f9ec3620881d137`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `485e6014c40da4441d158d6cd69c6c981c67311f1a1455f09aec893e27f1a5a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e04efec25e5481f2888229639c49bedf5b2b1c29486d90b5d347f1cd2f51318d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43591875a7efd765d86788da5ea5e12a2338abeb9a717747c44b51a6e0115d9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5d29ad142d2416a1e936c7f62c33b537dda0b05e34d7ce0a95dd2a85ba7e725`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `741c8a9e8f9317c576898cbd02382a967a73143803fbd41bb7ca2dcd3777883f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5900caa1501d5008acf3ba165771fde5c40fab24d70c619f6c00561e36602d2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `514035655d9475a2c1aaf8b14443e284fb7ee180bd98975ca8c809873425692d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7c85687e759c3206cf121e3de7bdf0b1e531ed23199316a991b8b33b3526838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39e1ea6b0017c2369a0d9f6a1bf304ae05ae10a36092fb19b75872d98ab37bc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6a9667e0236b25f84198e08bb0f0d3202581f4e36cf65ce06e654a0400972db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `898574a999174591a32d1fc4a12f238f309702fc95b52845612b5a76107ac319`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c1dd40ff77bbfe130bbe07f6febd542abdcd8be69feeb186685c1e61a3951c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7514e5edbe292fc154975e02376993a0a0df4484c2c8e90270af09774af1541b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b12312ff05d6e14b19bb9bf1a67bb3e1ce452a6de47d587e0b65d12866d5e72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25b027fc1798e9eb62d8b72c76344af01a1c237c2c1c09671a773f01bd2e50e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5957d1a4f419f0906420f02ab6546d90a43a47c1051b726fb63e503a712ddcb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `025b0db5e37a0604afa2a28567bd83fffdeefb91457f6a2b0d6e378c2a348475`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55861487815d5b04bda837aa1852fdc7cd351518dd07eeab093ccbc719df0116`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dcc64ddc72a8ac861ea2c074c8de7e327db283b71f5a01324c92f6c3a08d58d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6de27a5c89419031b2b145884588d29e0099b6752033409eacf9d6bf6a63a9d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90fb24e8d73142e9a70ebb63da986dcd85caddb619ed0d04c37f78fecca6835c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cbaa8676814ab0bb5e3af14f7d3bf830e0adce876cf1a3d837ccdf831aeb482`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b35e63cd8eb40456a02664c064189bdeeebb63880f4ee981480898866a9a9d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bc82dfad4053c7a41825892fcf28a1ab040eca9c6c06a60751dd8131b3ffaa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6756df300eef5cdaa88de8eb2da55ef13fdd572d44e4392944f262fc6a8afe16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d503225eb8ab0e6628c50e487b4f192a5f75189ea242c3699178613df2adc604`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `188bc3baca295e26f484dbd4c51033aa6b139b24ec5fa268893e10afa12019ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8638b9924e7654cadc1873034b78a50dbca95efc5b9d1296c1d6196ae1b00300`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fac478c12e3e9d9625f776e70c7d0da94f0724aff6004b279a2ca3ea417f480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac5859ad794a9452fb6e9abcbe2ba3e6687f23c463dba9ef4bbedc97b086eed7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a0db539f5076299eb1e32b4c227cb09e83fe6039219fb132e5bc17a8ef75202`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91e970045ea2f68c5f0c823a716abace3446c7d269759097e7f14beac360cc23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b010ee6ed0f446a09f714b9316f802ee6b8449ac809d51331121cc5bb0667f09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50e6d4be6ed6b2c8fe5528beef12f3cc3422d791b8177f67fb37985ab1209650`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6a1b63dd3a6e92fb20913a37a3609138199c00af3f75c0a08781f885fa63321`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0531922a683ffa367faa2e8d7704ff9b55712494e3878fb2f1be384e5df2043a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b66c0d7ca134325e42fde8d6c0d703d60cd6d5ceefeeed4449d9887f7c4ad4b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fa4c965d865793a66b5dd55150831898f5bb6d9713270534d7f4b054d042441`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81d9f339de3e62fdeaea165c46497a7893902dae9dcb5d885ef6b0eeabdb9268`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13ab02a716b8ae9c63bf23ac880480d036519f0f67e19c13c836f8af19d6c75d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cc134c29c2a49256fbfd9585e2799e50566a4ebc07103cd78b911e1904335c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6d7f855f60f10031b54a20274a31b22f7288184253ed00a5b3ff964b3284657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba55e7b422a5e894bbdcfe7fcbc4d7c0c13b80e31501c04558dfe7a41eff795d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e75bc435e7a438888a3b41e04268d6dc8fa2858ec3e53188d493db33ae7acad2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `732ec9a2924418a752f7a237610e8eb51e1deb2b578da64c1f2327543bacba84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `630a1179e4c9263a9545d47a3cc9ceb9680ecf6de3ba017150a20603ef6b2ee2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8570d68f337afe5535f71a15b6fd676f596a55d4080e97f4e72802ec9297ed79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `910ef76bd495cdd203dbae20c34b2f5f1e5031149b9d1a65b97c5d71023cf6a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `612ed4e88c35234be4230a5be97131cdc94ea50c6536cf2c0aeb86c93f8f06e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8535eb3a755087234c47a53a5d69ee9c14483bb8b7454bb48c1822fab1ff8fc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56aed6cd3247e8ebd9e40fff6a255c87c570454d59f23afba773ee3efb841438`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a47c29b5d3025063bda9b3b44f82e3730eb7161bafbe23e41ccaff2be049fbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88e51657fcf3d29c28039503f533f41ff134d1b6a8da1c0b4a5a78c1bd1a7d0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0278c8e4155b2eef4e640d3ffa0b799859e9d1dd08948a43a3ab157741bb753`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8683f70229ca3c725606a7d3a2a66e5a9b80a8899af51cd606500ed5c908d4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7a9899337559a4cf281c87694447fde5333d33aa9286ec5e46c11b157276a27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b75790821cd2be293c7b0f40fc87aba54d094dbb0e9110210d22b3ad279798d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fd21c9c68279ef8923de292400b1ea088603a14e08ef873c57e1da99014b561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0da2ba5ee5123405cd42efa1ef2a6be8ab95357c56af3faf4e26fce843fb579c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fb8957e6f15a3994ce79f7c98e8f5ef9ac7c4408eea9b4cb97644224c3151a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6a9462c25e5513570bce13da71e0ddc430680e2cbc94dff49f8cc9f281561a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c10babd193a95be010dc8ecc7ae7a5eb9d51b16cf7b717177641a7e424165c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b19ba45c158f4794d7de0999752f0162256f6bd60e6e4c532f94b3f777713177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ed60fdce7da84d728ec4c7ec9bb6ae28c836f647cc9d6167e6ef7e4d8dc6b53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `100cc78152e27d57ee2ab562d0287e7a56e846161abffa468dcd9f980e5954ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aff2d7d47f01b14a5a26bac35f6a727cb91bb1d3ec281b7a8a8842701f1f71f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5eab2988cb6ee391ae91450e4add33a76fa5d48596d6f9c920d155d6c0c8507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26c0b88a0709a0e2842260c707d3a04424d08bf6ed4786b504df4a553d7e0ec2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d53ef9a6a192fd5355d50830c2d4a84d94e8cc3c9313b3400675fea33b31078`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb3aa21dea70992a9ba1a4696003af3ff97716d3afb346aa1abb2eb0e7709684`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d4fdaa9e465c281c25d42d3af0fc8f1eca6432777768c58788ffa2d574f05ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec315f853466b4843dbcb1a77ee37ce55e5b7e1b5895ca17141ce4f027e1281d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f3ba4dcaf3ecc73e5a4d70087469a0aff9ad652fe2ab1cc85561d85f9634cc97`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c3a2da83e5356487491e31f7f7d601a00a852ca751a526e66870807d867915a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e51449b6a74d7c0b55cf4c8700c3758ecf0752096a19da3bf349afba57b5019`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b6fef8238c701d58d72bc897c9357626e9e9ab27c7fc2dc35005d840f193ee4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `537c579ef7d92e99546a340eb7410d526ac640e0145c9d7379f58846d7232f61`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92ae05412a66f1b80ac92a4d66f93ecd593c93db6c389727914e8cd80f7ad1eb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c364830b4dbf7444970e6f39fb9c121a7913aff26a55d3b458b543ed2e82e76d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe42fdc341489ce51485770e097621c4a35c39ff5e166a67becc96c2b0bfbad7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a1233b96cd72ae4cb8208551d1ef2d24a5e93e3f4fb1937221ebdf86a8f89a32`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d25183cdc3714718dbb022dd1c9c1f28aa4ac8c7ae522279dcc7a05c9d243ce`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `95f89428e10560effeace82cb19a489d0d67d21a69d95d0760a6e4dc73a39729`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d28ef3ffb46bb9120ae51b0a0b52ecfee97ffa6f57e0aafbb3be1965170f1086`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48b7ea320e6cafce262571c47f20f0e806990751a89251ba065d10304ed0ccaa`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f93c1a4048a2633de0df583daa2fb961fa783edcba1b21a97ecd9cf9da481c3c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91aa5c934ba724f0edbd97be9411d485e0b6430d84c5c7935f8aeb29ad47e03d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b036cccac5b563da94c04ed09e32143f2795db4567475290819ba8c97469107b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `657ca8af9201a4378bf2a438bba4030e51ec6271eabd261050774693756592fe`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7b5308ee881346905122fecaf9621046a2b481c492f0628b8c15b5beaff5dac`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c17bfb22d98edc750e1d760c94af1b73121412eaec53ea24a5875e8d073b8047`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bea4c9544f2d5a078feba02300ce3206a0c81680faa8b5c8eadd2c8bfca6e72d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3629f59054e640bb793d23cdd90682217d0cdd30b8210985d101f26d692a9196`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `10c7c272b0668fec2eba2186ae25e542a125c4e6cecee22d0f69e4a52a98c578`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27d4e790c2f77592ca910c4c74b5c7e1e0b576e33c27ae0151e759a3405920bf`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ab518faca53dfb1e0b3521f7437753b0c4771fb8ca20668f30d4dfa76bfb528`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15d96bc7c7187c5824369413be65bc9b0c84fac39726b9a6fe9017bd3a254f7a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92d84f6a31e9c455d59b3c492a6a359e358c74350950fb3e963f94c486c468ba`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a6d468588f46d83c4c0a380e1cbe276cea7a7dfc7a20b096f5857920485d157`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7fe86fbd1e127b57b24ab4bc2e676873a420883c1d9ec141e210e4cb6ea15a7b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb0cc3b9dc1aa8e1a78b3fbb3d042536dfa2a32c3568a8667d638571d5674238`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1936cbeda92f8a3c9bad9a30f1d17e997240260bceddaea6480105078685990d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `739371d2ac4f5738132b51040e8fc8eab4fd01720c228689cdd2577051a29699`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9702314b645647c71a2819010b2805b11cb3a5a6029f59b4b4b3176af79df95`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09c11461cfe089ef646f7ee844e671848c7860f6e686f3f623a7ec425a73497b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f3e0d36024ad93ec9840348a0a6cef685a6fb585e0284259c2c67e48034aa458`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4a5f44c9e341be66956e809da4f06b4fbdd9289d6e7966c381020cff4bceeaff`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f181112ebcbcb83269868f459758838462c37db405748ee23a4d09a5f448c185`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d80c08241c887343c2e121bfd258e8305715561f0d9daf0f8d8c56a026ac36c2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1683158549012db24480361ffda475f7dec8965c7ca44c761694abfcbc1ce382`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7eb580f80b23d54c08cbf0252fad3606a3f03ef380d0358ca90460fd6efebf65`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e6422b0579b76f6727372166ad6530a54d5e29fb9e9c95c70f73103ee7fa59fd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c2211a691e23adf9e010a52807c632aa0524c924a14b90726f46f85be4fdec05`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `717a380a60d01b9dcf354f61f203337c6230cb4749d082e3fefa1f5f12f88e8e`.

I checked the pinned Go 1.27.0 source in `src/math/modf.go`. The integer part is `Trunc` of the input. For finite inputs below magnitude one it is signed zero, so the fraction retains the input. At larger finite magnitudes the input and integer part have the same sign and are within a factor of two, making their subtraction exact. For fractional inputs in that range the low significand bits are the exact residue in units of the input's least significant bit. The model normalizes this residue and retains the sign as the Go `Copysign` does. Integral finite values return a signed zero fraction. An infinite integer part is preserved and its subtraction gives a NaN fraction. NaNs produce two NaNs. Native payload and NaN sign are outside scope.

I ran the normalized `math` comparison replay on Go 1.27.0, darwin/arm64. Both `go run difftest/math/modf/check.go` and the replay with intrinsics disabled in the driver and math package agreed with the exact rational oracle on 672 boundaries and 20,000 cases per seed 17, 2718, and 65537. Finite outputs and infinities are compared by exact bits and NaNs by classification.

I ran `go run coverage/packages/math/controls/Modf/main.go` in both profiles. Each passed ten fixed cases. Removing the fraction's sign copy fails on two signed-zero fractions, including for input -2. Using floor for the integer part also fails twice, including -1.25, whose integer part is -1.
