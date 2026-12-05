# Independent review of `slices.Delete`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Delete.lean) · [Comparison](../../../difftest/slices/delete/check.go)

Evidence SHA-256: `bc79193b95c0c6f60c405c89bdde872e2737d66b79331b5d1bef8d37c3904683`

## Independent review, 2026-11-28

The pinned bounds check uses the visible length before invoking append or clearing obsolete cells. The control rejects both skipping the tail clear and applying bounds to expanded capacity. Nine boundaries and 60,000 samples passed. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `5c8aa3a27709b5ccda9f5bf929274583236920bf15902b44d8b2883479faff47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c78c03cda2c77ea0c055a5e9370b94c40c22701583214bc478939e2d5c3437c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c6dcfb3c48ca8ecd8f7db3ca640cfd582fb97fd4501e6dd81c8d2a6e85f2e15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5510d61b75033af995dcf7c6dfbecb1b1a755175421da02e3418fad4c0c28262`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a377cb298eed577f55587ec40105452fc48511adae9088ea5b33e5372748ab6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20e421d92dee76584624b94d5f8caf18c68a624edc5ae95d99a76bcb3550f51e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4094c8b40b2db05f2040ab0dd94639a406d36351e649036d3b7da4eb61ea4e1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b753f0789bff4ca3a1e096c5a812ab67f746540bd483e41e87abe10de199306`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29524379ec696ea4c192b00d4a3ef600e9369776bff7571f98d9966480ae5b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d27bdad478c585e15bf793ebcd2a957c04fcb67ada2d29830e25de4f95ee196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcf61d8ff4b0ead07b31fbf39ca6112d84e7591983984586048b4e3208d996f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22c066848d7c3dca2d3ae0fb007eaa6b0eff8befec64803f5d503b51ca9784a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da901521e7a3f08aacd7a3fedb98ba0f43b3054ab1a6e5e9568d746f5be6bd3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fc424d1a7a0d3e849f26e2da80702a02c22477bf64e17bbd99902e926e1ff6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0ffc31ec68b3a9bfc964f3f78ded988cc0a9409f292b7f8d2368ae6aa20893f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `455b89de7d6f1a46c295e1a47c16a842c65d7ef8dd2e4b5649e3725c0fcd9dac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f60b4407dc8e2ddef20f34b15bce121185feab42d3c0216b9da800d367933df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cb90c942919275313d8845ec3d8471130bbeeb7dea3343abf8f9a9ae8cd2228`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eab24fda68527d571774a04d3c935d45d6b78858adf23bae79159136955125fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76aa82b92e8f252a0d952ce8526a9821d46fb1eb869dae1fed0b80f9a259bb98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74c41c13d4c0f6a8cb48a204f998f3555b9ccb9dea0c213cd37727cf0596e456`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1cc181105001301880e91557981a1e5ff7b6cee33a7afad4c2e8c0fbd4edc4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39c0baf3814d44a0f980e5485b48c4d93727ef3f3a3f18ced4833930b2bbb6c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f60e108c20619109bd68288a94297e98636fb45691a9e69a456cbc38c1099d70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c36c6502cec765c6490c43ae34ee72509d52256705c8ab0e1cc36d5ec9fc40f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9b609e290216697da3348740790d14e6d5175eff88f61c2011439d5ab59257c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c1e34700f9a1360fabe4ccb7478bd2ecfe981a5275103fe181f461f335a05aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `693c7d4bf21752ded789bd07364aef3bb5aba669f11c2ec566451add81a79f07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eee019c819308db5aa3448c2b51d9ed6437b45d053d6ddbb24bbc00c25360d18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `950eba7457058f51d05e9eb671c834649386491ba030bf5fbc09e6cd0d9c191d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23f6b7b3e72961bca18fc271844c6b554d2ac3babecf6a9856d1d21d467edffb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a28e49bdf1e445cf8fa2fbf6921bc79bfb83beab8c6432034d8311e58c4ef8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d564c8f975b2b42840d3afc63f3ace4ace255451d9709fd8bad00c0af4d9ca0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa38fda712c52dbbea41fd64ce89c1e1dc6e545c1d4328c46fa7dba23ba5c242`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48f6a29e1e20e0457aaad9138177755dfdcbe97832369e9da1dd8a161a428585`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `312f0212f7af0b7b1e1373cf25377d0351b1a08ffc81ee15bda6134a884ebddf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6913d4bbe5196d1149fdb31627e2de420bc09a9568675f9e86054bc835fbdbff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92daac6ed5007b0d3c38c8dd79bd7141b2258d7603f9daa695ce379b8c55ca0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc39dffc226c6d706ba3a126a1088f14d067ec18d699c9414f78459c3cb6dfd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ffe830b9e86999702199158616f92704176b433ebc8241533fdaa1853a9809f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eee65e0c9383a42c7b3379f8c64bc825daaacf500f823af2e9adbcbdb226e22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7adf50ea15e705c0eff4e24c922dc6d2774c80dcc443577a810b7ebe16bdb41a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e35dff0eaf60889f401f06e8778829a009ddaa778502a227054a594d6db0eec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab43108b689abfc74555bcb5a63ada5eeedf0a075a67fee8c57989f89c5e218f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0653ae13914b25a2f05bd23a1f72f41f2adf51915aff29b734db79f7223022b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdf23393b7948eef7bae48f4c2c43e8963f79b6841fca403728ad9e1a51ec063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c0fad1fa1da74add336ef090615ea625f5f61dc18e154393ab3b2d3fbdecc48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fe54d87c6f0e43026e9a87b4cf7051b0b229c3ec1c5e8f4e60bbd5c9799405f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50057a56c35a4a711aa13b694ca2c0646dc8815bcaa651f799e1796708e78cb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e334cfc565ffd944eb11b9b8785538826ffbce0e9e97635d34e36192e140a867`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8878595fb90398bae30db5e10dfe07cb6e145d7f12c9d852d91fab8e05f4ede3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e66969bc5f0856c53749d02316055f8e3d28ae769454a1e52b27f3f51d1589c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31fedd951cce76872b5f1bdf809718cc3f043dc18f993527162e73bf262360aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f83dfb90ef7ff6bde961494698c44dc9fefd09a6a36f757c48d0f0a760952191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d68467977bdc913efe4e94f797a3bbf1e4edd48895ab1cba7e68e133fcc38949`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6abb16ed9024402db10033e3ddda0439529bb634398677344a447e006564505f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3556261653bcf0ea9a6bd1a16c76370edfa7d3f26b0a8a98531e5d690a356fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3a063f9074752f74ce31a1a09cdc80de9f7c7bd03a4c6a2169559caca76871d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a0496967d22290a9d782eedd6fb4a0381d4dd75168d77e622dc4a6aa431e890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5a5d951899767b098ee7da57622baa6d16e122a409aaeb1bf638cb864e20ae8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b14bc97218227e4dab43783171df7fed7e321047543527a0299b57e2f50ad4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f06b2ff845cce03c5d20538b0dc62408509f0fd923df4019ea2e87470759964`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70f118b3fe1edbb444240c86705285bf879f9e668fe6ed7782bb6d636d83f16d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba0357fdc9251f3ef474c35e83f160c90c9545f70c806ea4889836968cce0765`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba5c7b867a254159b6da6974eae6e9847b4f3333e5047e680617a4bac27205cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b558c032d88e756cc17754734614ddc3924e1504dd56f4d09b9a333501b40269`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d79ab114e2606d85fdfc8a0f7ed900e87c5f235bd40e830ed0bfb264f853c750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71b46d89cb14c8140499ee74664d0e978c23ea23d6adb43635a5b09ad62f9f61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e0909f5b2d1dc814ec5c7a8b36482bc4fbc765f9a68d4f123b803b5775c01b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9527b2cb93ebfa10cd77ed57792c841c623c922b8b8218710bf7228610602821`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a13d6d48ac4080fba2bc61d3c66b44628cb0deb65840eac322d109f4ad14769d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3986e56baf23c7cb7052a8ab031d06b6e1f340bc05dd2586d41b3dc8cfaf6e61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a89eecb05d644d1882ccc7e6141ad5bfe9e6c6c869a861e4906c6fa02cef4c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d0b3e175a7c727ad868b98ae694c7398dadd6d1d65ca8b554b4e4a8379690ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09be169222a6566af8136a80cf9b3b8c5047e943d108d36bf0c3db5bccd94911`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9dd246b752af975150ff6bcd007716fac14f1171ddf6a926aa6d7ec8443a97c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea3e4b8a952ede435df8d6cb1de26c0af5b3dc61dafe14e4ebe2b519bbda3ba9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9729ebe794b5ae64760db4b46f9de7c7ae4feefc6904a6c3e29fd9937c1dc2a5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19b337323cafd012ef63be61a827d99af1c85dc33c66179eff26890946979cdf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e684afe7d4ba02ed99722b544bd7853bb72980e82d822a714dab4ba4e75d1f2d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b2a0d731545c2a0f72868cd96a2c5033fb65ef7daacfb53d835a82b19f826ec`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad81623f5a87e02f4be241df07c5e59a3784972cecd173fb868d03f7611e2f02`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e3b3284cfd193b42a76d35e7318235731057fc7f36b0adca4635ad59f3ee13b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ccc16b245bde1dacf355cc95caefea9ca984618a07a86f8a470167c238620e1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f90c04086b5f190fda3a16c2a3a5521be0046a8ea65c1fcdc644bfc3c2be527a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `235e5f01ec9ed888c948c2f549d469f0e545f5d81f6769d59d6c7654765637ca`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c19077f434cf37b127c7a6e201405fd2475c6252bd0e02a90acee583e3b6bb3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `015385e3e499879172447fe36cc468d5e3e51d0c9c21d8d4d068b61ce70cfef1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e8fa9b361ccf0e3321a245f07a4b5b97661532749ad87cc3b20828e1391623a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `167452fa815ca113997fd9187bc294c292d1a322ba296cd4bfe5c3ce855d50f5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `acb24882f24574fc5792d4eeaf313ffc92bacd34c2313c3b7f3610147152ddd9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8def3e0fdde94942b3bb060d1aef6922e89ddddec3906ecf89c285025936a54f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c857bb39170ca63bec8617d3a91524b281128912fa0cdf8d298cb15ff553bb7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49bbafca0c17c8c6e5744c2919b2dc2c82a0d8c7e56cb5037d04352fc7aa637f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c24179cb6ad153a387a1a6f5ed5504a8a9d874f4d86447beac6a56bcc96f49ff`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `835947e66f40082f96bd50d32a0bbdd758c9413a7e3e00ea2f8167cf253dd298`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `65fce5381cc934dc54c26f95b7dabb66ec450b6506425623a010b92cbb88b877`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0adbe2ec87dc659c168fae5d51e7db09ee3e60607ccffe4416d94fc6744eed1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19638727b4233cecda6f8c4cda8fa40779ae2e9b97ab9eca124f80027b2b0d1f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ad80f754309be7873de3599f04072152c72ec5025d8c9e8693aaa0f98bbacf6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e53871c5ee0bbcd5f66cf097f7725b8867cc3f4254b1032565962dab1f4822f4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb36677949518399f9909ba25c6f5627d24601e1bc672b2d28690ed7f091ba1a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f0e037a0a157703556d40cd525632c5ecaa21042d8cb27b6e7298917f448bcb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `382eb1d005e6a373e793ab7abb909eb89c5c2c9db94383ec9022b07d4c2b493c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `afc07a0dbb98bc83af65d52b797ee87738ce20de200a5cb7296e3932c2efdd87`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e71dbe47496fb80fb8a2ff8fc204c8e89551e1792ba39558f2b10d4d3511820a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4c53fd9b4a6c4f4ea33bc7133d28cd1e66bf220f686b4bf1f3c80d55faeef20`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac1fa90dd048cd8d172a406fe482607c9c1e9ab0d75b9024aa3e3cf4d63a6080`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0670f9ae9325917d1719c64c78db4d7e5b0bb2b262ffa9540b2c6192c9be2f7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce29c2d0bbb854f3aff12e92b6bafbbaf3e1654ad09c4173be9b3925c19098c6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ab4069c2f1be0eaaaab78953ef74d1844bd8dae64f91bd9e7963e6eafdda603`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a208f7fe8bf239c8b339ef713d2ddd40c7ff9a092b43f75351f3ff6c3d0ca196`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fd7a8985e5461eba119fc8a33a2a4b6b5715140d0bc32b561fa77409260a43fe`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f81002c741a71ea54990374918eb57503f3b0587dc808d77c2236710a0511349`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a35df81c365bda7ae5c052309443308675d833729ba2e2643f62851cbf408665`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c7718272c9e67cd476773a5eef4ed0c776c2fdbeed778eb0271e29967025c1ae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4555d65e30e9600132aecbdbf6eda1472b80e55ae7c5a1f85785ff0f1c367dd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f4c5ba13745cea0cde205a83828df8376f75b7d41e06e37d706a808112f98179`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8ed7664d0d781962074e86741db5ea627b547b24fb5dca8f5b5cc64260f2107`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `33acf9e117b9b4e771cd54480d6f543aaeaf4c8e989bb0333c7e6daee512be09`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81d4f03d455595cb2ed28d3725c43f7307a23e11983e0f7d9f2ae64987b485b2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7f932afb074b99ea8abf6e57d26c43b0069865a344e1026fde36fb5923f05df`.

I checked the pinned Go 1.27.0 bounds check and subsequent mutation in `src/slices/slices.go`. The initial full slice expression restricts the indices to (0 le i le j le operatorname{len}(s)) before any write. Equal bounds return the original slice. Other valid bounds move the suffix over the deleted range by append and clear the (j-i) vacated cells. The final length fits the original backing, so the append stays in place. The Lean theorems describe the kept sequence, zeroed tail, and unchanged backing region when bounds fail.

I ran `go run difftest/slices/delete/check.go` on Go 1.27.0, darwin/arm64. Go and Lean matched the reference move on nine boundaries and 20,000 cases per seed 17, 2718, and 65537. The driver also checks nilness, capacity, backing identity, guards outside the original view, and absence of mutation on invalid signed bounds.

I ran `go run coverage/packages/slices/controls/Delete/main.go`. An offset deletion keeps [1, 4] and clears the vacated cells. A no-clear mutant returns the same visible prefix and leaves stale tail values. A capacity-based bounds mutant accepts an upper bound one beyond the view's length and mutates the backing array. Go panics without changing it.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
