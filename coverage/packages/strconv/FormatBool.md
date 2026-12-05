# Independent review of `strconv.FormatBool`

**Verdict: FAITHFUL**

## Current revalidation

The registered comparison and control passed on Go 1.27.0 darwin/arm64. The replay exhausted both bool values and checked exact lowercase output.

Evidence SHA-256: `a5c4c3345c53b12b1625e9cd460ed4598f6865d3d18539c8e476d3d56fe68f7a`

Independent revalidation on Go 1.27.0 darwin/arm64. The exhaustive comparison passed both Boolean inputs. Both format controls passed and distinguished two incorrect outcomes.


## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Strconv/FormatBool.lean) · [Comparison](../../../difftest/strconv/formatbool/check.go)

Previous evidence digest `17bfb9d0e0160e2f42cd86067127ecc09cb1f6c155751530624c8b4cd53d1c9b`.

## Independent review, 2026-11-28

Both Boolean inputs matched the lower-case literal. The reviewer fixture rejects altered casing. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `845096680ae9e1e227bf65fa31b0be1e5d079a311ff2ad36c48e6335c221232f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c1331b2889bf82158b13c8443a6ed71bb5c34ea140f543368df52d1bbe3cc8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `969b5213b369e13ac3755ab0313f4641c49a5de13054035e246b7fdf96b9306f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71713e24d3413b2d18207be28a0bcc22e239679a0f1c5c30dba1b6aca73799f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef7e2386a575fe7cb22f5d8db312e9397e8849f4cab4224c33b721697c2d396b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eac614b9912c10c6315c8b28216923d7b04c15383a79b24914a829b439690e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56251ddc1f7b2c555071cdea3c86ec37e94efe257bd524c834e30ed72ff25327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f38ac86c2e5d68121e1b4fb1fb9b89ed95250f2e74e18ac811d0475c2493e242`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d4dd4ac6b0c3fcef40e49dca1bdcca6e071030e914c1a5ab0eef2870b12e9b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6d7fa5a254b94c7a4173196fcd7350a84db09fe3c4352b8886a3c7ce4fb965e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a613378ca1ddbb5b9950c7c253f3e93ecb5833d0d875b4f7f1b2e5f1d1c046c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cdbe83245ebe5671b1ac7eee3735092be3e9ac294457557e8f0f64d2de9d54f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c237aea7ba796321e2e99731056085a2a8a884cf827a43021a8031617db24713`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac2505427e2a5d96897158ace7391a8225a324a269e7584f5a988beab35b5b92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6cdb5a5c14138275e9f1b3a3f04bd418958d97704defcbb602484ade663a736`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06ed2bdeb23aca96942fdb0c996cad3f7a924389018be33b4064fb6af478ba4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95913e94ad05c3f4dff6503757c409d49d07624fa0b249a84a977a3a829cac1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95c7d832df61225d3e93891d3fa747428d63052df0136edb7a9a50a9ba9ab9bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c9798bacd6f1cf909fe2a81ee5f551ca7cae165d31052f30f9c0b82d6d68ca1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95d56ad1f0afac349d88c597df332864268e1b993aaf26c825b12749f41cef0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aac7618abbcdb428110bdb7a10cde73b41d85919debab07f3262834ae65fbf77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `226df8ef454b85c67b88a0ec4f8980656708685bfd2506031f9cee56eb4b8506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `008de5f8ee065e8de72316cbb43c01d16c8d2a660ef72f8ed693224b37d6279a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73e0f096a2447f12e82a059132b8322bff551912577baaad87f97a1a2c713d39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `815cea2935680368aa84e02c4aba7a2015bc93d1d831380d2079597d4c7a6a96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9173fa6869e3cbe290956e89d1d42710ba03e1d81a29a5137d185cf887cfc41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a124370819290a115ec68b9075e879db7b366fe46c5eb174c7cca60bfb298c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46c78c9d24118cd427c40d449da57094387a549ad8002e70417bbcc0054679cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee0b7cbb96af6f2ad8b8a1d320ca12ae0dee23530f99f113cfd1d2cd9a2e6c48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cc411d51174127288699ee71048a7710fcf67e85e8a34ee242d3fdb3643ab28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea75ba2cba0f5db23aa7db0b06c47440622cd33a64d0fa526adb87d32c4c2507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0824e1ec1d994d3ba5c7688f0117e15f2b8912ac13a1b9bd90511824a04cd00f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7b4e06f3980c469e86517307554f0c8436fb2a44a42c1f199f2a602b433354a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6354bd861cf3f830563276f3adec8f74eeda9d0a108a1b3df271aae0a96a8581`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a029325d2a234ac688d574c3d101afd0324815c9b072db6a9555cd6b257232c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ef6d92b3f0b1288204afaed45688cb25f81b4978765b07e2f1be8ecd191210e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c730f75e53e323c31fe001a46a746a79bdb1525ccd4413f6dbbafe48f48aa30f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec7be8966df2f36ff372a86fabad2cc9b0f6dbb732725b1d684728c41742584c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7901bbe87db3a695cd707da1b47e77c4d1aab87c73d15f8a501ca3ede118efbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58ce8d364eb4c7765223db87454df9a9a3a07d2cbeff5bc9ee9b8b663f8b4841`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c851570ad13ac940a667acd1aaa02495b011990482d2b3e38d9b570fdd4f7c7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6cdf3526ff92cff7e2f2d8061fa4f8554e11ffba1d856ab1b837dad02397d39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e054ddbe96662386ec2d4c5b96fdf9a1ed6f70e84ba8966ee90ef0a63073002`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77892443c10fb7a98d01302f69d1b8be1bfa6dd9d785c762feda7b58a7786c3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89c5572e309ae3d1399821697d8262272362247adf0e10295c2dd79de3c573de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d15095bc52ebc008ba23231c672b2a4909e2834e52f6b3e39be11ce1a210fa40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5d315a5776c8cca68d202fa9293abd75ba4abb99ce198b36bc5089839302908`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc56d0a7154d867e31e0814337396e1f3ed81b37f95bd85926c4e288867dc63f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `727a985f2aee893c3277d288d6ad97e1b80f95699a47528af36cf103d9351729`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d9e70196bfc7fb6577d09aa0203b705c148032c9c16eca81cf10e52ae4a8b68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bfea1d00571cfe07b2dd15a5ec02127e50a4b7fb6c1454e2b7b29f6a0cd0f1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c18213b441cc49ad0f07a977520097570c89be2637bd9a4d033c578eae5f956`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99c5d2c331465fd45a22b5b8543c3acffe243abe3ebf5b7a84a9e8e6527f4494`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85fc54b6d8bb90bd049d7f7f1acacd129700de4bef20bc967dee3af72f800a96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8841c4d60a5bdd9d1d45883a5ae382f61c9f4aef258393d4c8f5615e82d90b31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed562e3c9858dc1a6e6f4040d658e3f882ba544259295a9121c41d6912e99115`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3abeab92fbe5bcb5ad9cacbdc26f7b9e3768277f4cf7d03dc2d672bfff9e5d0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07536295b3787c5c59e078de11c89c19739b5e5da7d9b0060fe02d5fb4d2e60f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4826cd585104dd0b04b99f90b5bdd1dc39d6d7dd4b01251a29f1b3468f5156db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1613e94c95ce63a1cba003e873d115892d9e5198d277235069e6062c90e7c167`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88c0c4d383b4e22096d8fbf525b091bb1a34949f8d24442cfbcd2a9cf78aabdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `035030b4777bad324be03a767e822087e98486470c4de25033798fdbad2b1fda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a8d89b5dd77f1b5a3958003cd00c7c8e58a04b864f46f4de000a3c592e03af0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `161edc3cb432742d76d4789bc3557e5e083ae784e90cfa172486e5a45132506b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b9c4797cfbe7a382ab68a27552d3c99aab4e6b419c1cd3bd9a2f71a87ed1946`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6d41250fe7efcfc4440e5e1329f12211367f5a824a91cbfda91167cf831b512`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9af2ba75dba3c456913e2a2774b1f042c493573ba08ce642d53628107a521958`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `649fcd7e3740bd8248196787fe14ae42e87bc3c4ccf6760a3d76387017be12af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e95b44b87a25644cf9d1ace914c794a00e9735421e10937817c91d3d02ee45da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `816145dd8d54f0b7bf98c66abd24458a66a1ec91e2a3e04ddf3443bc9f8d4821`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f38c299ba6e7e138e65fc5b07d807a4ce2f616024d55129015bf6c2c8c33970b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c683efd817417a4502bbc3c62dd01d64160b499ef1b0e2d48ac9272ce940f23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2fab12d64fca0ad25b5a78eeac6d865a2f04389cbdfd3a121018836b4585619`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7485e02d785c348dcb32307c60901fb7f0b766719f93e25030bc721b82b8127`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `411ddea9dcfd25ea8f436ff53a08b2d318f46cf6a4ff9b6e02adfc5b10ded12a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98ddfa061fe39c8f309b92058f8d4d662970b61b6cdc42d0a8ef4459013abf38`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e6fcb11cbde7a18b4d033b957b6e9828e35ecab6ca6135f08ee0cc23676cc4e`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b46ee05e26c76acf1a2a888929fd2ef15dba7c632dee9b2480e7db4a9c996419`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e9ba93277978656ad6b5c74ab37c8b668d19f96653aba5a98c7c0bbcb771bcd`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2dbef5d96813d14c164fba26ffa9567f7ec623993fdef7f580a4407ebc2295b9`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5afdf015ca5dfb95fd1eb564bca7a4528c3b53db4e54ac94e73bf4751ad57f2`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d5df93b6fe5809cb18b8172592ad0b2575d14ca4e4074aeca034a1392647e3f`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1e468ccc04cfc039e6934f62404e2368e24b6e5ab194fb14f0bc203e73b92f7`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16293ff3d7605d3df3893871b0bf5fbea364c71929a0051fb9a70b87957205bf`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0015262fb86a884ce1f46340d189126a464b947cf2c547400654cd2fad2a17e`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7566da2a7b1eaa38967a5625cdc128791939c954406632e3cc3517ef5966e1d5`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `383b522b84e71a02daec8c02458f16be5c30855245a3286ee6531197efc3050f`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fad385b90ded663a0c43299172ffddd76fc20e2cd84d1d392acba75c99071561`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb2a52e69fb7a62ad5593ae15dc51a4dac721bb5e727d877c59904f371758e3b`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ccb885ff4eb208b0310adf1b29bcaa7503e0194f4c5718ef65945028e56ed25`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87e88a82ac638d49469a02c04d8e6c9214c260f7ba81f399d5bbcd7c9ec4a6df`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f21f9b9844e892916d066a8bfd4e64f48e849ba69a2cdc2aabbb68e69164f526`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b59907c2f751ebb6a1fc592338a224822e819a6de1082d84cfc39f3c2bea74f8`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a12dc3f7f1abd0bed17ceba745889a24202360341dc3e13c702972c8b4a6c4d`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97d8fc3f114b6e00b368fbff26f7e6e48ea3e0a65814ff69b524b595753eb8c9`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `80c6ea65aa4e2f00fc61a6571a0f1d1935b5b9e5ef881bea17ba58fc8d630eb7`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a87eb5074de41528e6c3ef4ab8458e3f94c8fab42191bae1f2690b76ad86cddd`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e384f4204131e13e459f0c6b1d356d567a2f9cc81d3fcf8f59786e21838718c`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f7eab24f3f6c56e7da526b0b75117f68bf7e753b0b3305475a5f270a217c1f8`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2ef2ec0f4b8b8c4d52205066af374c7353c3543d9a582b286d090a252196c8b`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `567a44a8e698147204b0219e526c127c8ffe4d4bb9ac64c7a3510f607c0f4a84`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f24f9c93be8cc4fd58f51234519aa520b5b402a9e6fcde43e97b168d66ca690a`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a816d016c6ae58d41dae2200e6cb6392ddcc50ef8508a3bbd3fd0b973820e165`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `34b2f70deb729bdc0b683a68f4c5ed87e84e6b7484a9b58ca2256e7b495a9a22`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e511c48656d30050afadbcef1d54ef9fc63f4f703c0ad1974c09f44241a5600`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd1ad1b3188fd977b08bea8b2aaf815a3acd754609eea092c353a2f9a8fd8817`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `667893ae1b573b23e791be692e8b301cba64838d6346b9dd88760263d142ae88`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d0acdd8dbf2f3a9a52ecc8acac53acd7d2f260145edff8daef9157048acc5cd`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd85fc382394fe170ed82ac0fb952b75a853d7576269da7f7c59d56b3abff76a`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e575d735221ab1e4a12d1019811c8101b9afadce3804962a34ae8ddc09998410`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6b33f9d288183e0a97fc82f46b62a7737d3f5fb925be0d7284a342c307a5872`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2402ccdce47d6780ca536892f0bf5ca94f094081df009d8e2b34036af0ad4f95`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0938094105f2e652f1f468fceeae126c5be92e322a1b2569c160ac606c85b586`.

I independently checked pinned source correspondence and replayed the normalized `strconv` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9bde66d3e31860d44cd3b137b39c117c599c0d46115f22a1bf2d1f53d10b201`.

The public wrapper delegates to an internal two-branch selection. Lean proves the exact lowercase output for both Boolean inputs. The claim concerns string contents. [Pinned wrapper](https://github.com/golang/go/blob/go1.27.0/src/strconv/number.go#L28-L30) · [Internal implementation](https://github.com/golang/go/blob/go1.27.0/src/internal/strconv/atob.go#L21-L26)

Go and Lean agreed exhaustively on both Boolean inputs. Verified on Go 1.27.0, darwin/arm64. Run `go run difftest/strconv/formatbool/check.go` from the repository root after building the registered Lean driver.

The review control passed both inputs. An uppercase formatter failed both. Run `go run coverage/packages/strconv/controls/BoolConversions/main.go`. [Reviewer control](controls/BoolConversions/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
