# Independent review of `slices.Clone`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Clone.lean) · [Comparison](../../../difftest/slices/clone/check.go)

Evidence SHA-256: `0d79c81eb2218c6c30de183067ec7f4af3f0963f5b068d2adca26a8d87128f8a`

## Independent review, 2026-11-28

The nil branch and append into an empty named slice preserve nilness and contents. The native comparison checks storage independence for each nonempty result. Five boundaries and 60,000 samples passed. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `60b36baf322739b4f34148f80995f81144b0e4a61e4ab77c44eb388b29e46910`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9581fc1fe285d291223c392fb72eac6cd82acf93e6bc58af054fccb14a4788ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `337068359973f075615c6317d2f9da0cc327f178777ff175cbba21bf71a4318d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4558d3546aac4f2e20d6f9cc66c675460cc8f881ebf5feb18cdbf0d3a5f321d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `298996028dcd9247da41684cba05c0ea02ebe80e26e457735327963f02442599`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1788b810a6bcda97c91d733656b8d6e8b50f9bd9f4a9a7c28e2f61103eb9c2cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49a2d02a4fd5ebfea5ab361a5a4404cf91ff9e1e7fb2b60bcd57f543b286cf6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20e7d093624d76fa187cd0e3fd4db59d85e77aae2e966182b2437b80879b5e13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0af52fa47a09d4d82e2677ba92541b7599b8507534375381d69bb7b6d8b5b80e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79bc27f298da34fb978ca7c3b80d7607d7e7b98b5496fdbc6a5b8bbe6ef2f739`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aef0076ab641d4bc27b94a2fbab70bf57f1ff1a60a6f9fb49fa8e9f5501807ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `881c1e12253ae182f159dd01780b2b3204f556aa31b038151337a173ccf3a0e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85874b385a2d00c0c1e5f4968750762c476463498e0350f89c61dfaf016ece33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b232775428890c980c7236101cd9aea8912f4b0cc97ff6d6fb7b325ae9e9f988`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `300e0d8931499f7316599dac8d91e65acbcc58bd7a94c78362e457c568a95d8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dca59b5e6706288d645d68951aadba894b6d997f28805c8da7cb26e2de497e99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1c3f49b78f2d66094adc08888adc41c46604657f3656d8674cb53dc5089a88a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a16dc8b75a46c25d11deedf656bea751548dbd84fa47f6e7aa21e152b09775a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be2a1920ac3a8e67b37ea881b85929e43d8462c544de1f8667fd7378c736446c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7843a459177b1b77cc4f860817679fb2612e3b4378358231875bcb5493029125`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cad84f10fd947f44fda91997d7d14dc05acec6ac5b8a7b476ea19d09ec03179c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60509d0cdc2a0c5d6d77a330ba67e5eec8efed6a9522130afd3f4daf12eb39c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad28c5c8e01bfc6a92a3bd7cacbcba9fd9783caa653c7d066744729a7e191a99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `226df9a227b70e0fb8db2825bd081890630481325a531037e0c44568d548bb41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd60ac7ea4ff3bd1170736f4b0bd2fc8ad7b4e19c32079fb680878fb79c701e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f974556e2f735ae6bd9dc41fd1550c7db0ac497327d1491c4b7cb7c77ac9a3e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05123cc616a8bef1175c612416588b2f7da2150fc3a967ac86fabc97e88c5996`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c482f6861b1d4728548465d21930ac599f4553cdae0918438885eca5b794a8bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f62d312a76b1ff9e03db940ffc211781908405fb7868e96c41c4b62962a6e95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cdcb8aa9d168a1240e70ed5ad1f6eb24244ea43df46bb3ef3340b6e40561595`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ef2940405044b55cc876ece2ab93e33b1c043a726c1f59199c9420561edd0f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c5607bedd09b5658648ff8d53be830238999114a99b8f3094561871870f0c1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `627615a9306b7fdf265be6414092db966e58c2db351fb2e8e59bb491e1afb0c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9980108ba02582c570d18cd4881e6c7cc9d4d42b0485eede697464ffb2f10fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `526b4d7559494fdf855d97ba99e7ed237bec132ecea42418fd35f11cd0dad792`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3578167257db29521396c4d8d3603282eae0af72b6f4fea6f9bfd01664383d15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cecad7aab86fe32a83678692f23d65c9937aa60d7a176e1236cd77e96253a69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb5ea6e670a5f3e41e28293996c02eb8330a7db2e6a18ae0936b9096038086bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db1aa59e472591767f2182b9620eace07c3f3b4d9f644981703f8a52ae8e658b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b94ff0f009a2865abfd81cabe14a4c03112560e5e28018bd896f94555ac56345`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05239c985ad0cff77979f985a91ca6a038540232b60ffafcc6f756225aa682a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0480848a458de815fdd147665a4f675ba4cc5bfe037d16cc740c71e917ee22a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65e3e1d0c47131bb86cc35f6155d0cc1c9c56f3eb9c3f6534f092146a8960e74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `534af3f3d193287cd6739ddc4ea272b1db6e0c580a5919577612f8d0b064c050`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `970c2f9c009be8bd6ce67ec0323322f44cc72460926798aa562a9dcd2b696c67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0316bd8661309b30bf8a276f91ff7a8205c22814925e3f9560ec6282bd4b88d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `463fee51c5f498c821d531079cec8e09278a1f73fb7089edf931c46cfb2da830`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e814f58b4cbf0df160bc196814fe838ce6f3e519df0c9df6d330ec732372e106`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc67c34fdeeb91116ecc27c6e8e3395dff9cec1a50f817eded85607e15cb8a6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1425bb7a50e64d7b8c22b61673123750e17d55070864215f7f617a6861b6f49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dad75dd615079ff2d78d4ecd06faa9a7773e938ae10889c572504aedb9d1854f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81d272af84792c6869c1d9d25833fdad7d108adf95373f8a80f05490d0b2a278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53a27335587f229fe8d4e21fc57adc8b2a5ddab44774f48d8349fbf4063556a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e428ed6ec0ca705177345d721a4de0154dd60ddaa20ae936c821fee0213bf2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b859324030479f8018e012de3e6cb507a405900969bdd9dd9c3e42fe63ebbda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed882d7c43b7b6585585151ce7a47be90d8680c951f4952f8c4401a69c7e8023`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `756c751cf168787c1839a7afe7dce8b50375636a098dcc9498d79f5a495aef8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e699c9d686ff74b7e4446627032f26d0876fe60870f16bb9affb8967f4f5cdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `700d38817f683f1810e0215afdaac822c367d46bbea73adff304433012013384`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e97295066ca13567e2049f01d6b87eb7ba8737d4d68d2911374c108d76193ac4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffe229f7cb442dcc15896d4caba96c9649801cc217c234d375548265d970d24b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8082ebbc3999b45fe0a4969951752d94b767249e5df51c5f462e9d33e829444a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e1a5ce35e7aa9472dfde9c54c2b7e4daddc5a9ab26ae623d6065e496286484b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56d692f765d5492d00a96af73e4de262367090609c129d27ce5bbdd2c36688bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a679cd5daa8d22255072401a524871170b19c5248b4ace80f5a6d315dc0e492c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a115b0d53d64a448d8a4bd159d5005e60f6a19a8662387bc37233d600f94ce8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ac0b4102c80e4259973763f3ade00a099ec93e97dc775fa072d1c8adaee3dab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6c459aca90e9ea6a14abce6df6beed7eac7c715ec85a15250983dee2d418e06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35fd6dbde8c51bdb26f7d88385b5fcd3cdf981a6a7a96091f8525465a083fc43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `872849b97aba68f0b6d5476338c4a1b56e2815d15460f6ec488ec7250b204c07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e47f6977edb0fb04cee98661492dec946f02c35abdffef9688d1bdbc79f4c811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ffada27abb7f3238ebcccb5e707009806056f26e7b0a8bbef8c1fa78b01b0c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36546b760231f42846da20ed9692837cd220e67f084d3c4e8b2c4a661cced6b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ff5c9db3d36f4c0a5a92250c487d2109c4d0958ad49a0d1475193cca0340ac4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb87ccfa2d58d80ca80daea628d12257625265e35297836da514b26279690982`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b2f0a75c1ec0557ffa819ced0adc5cb892c3a239b29e36a401e45f729ddb4dc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `365c98866438ff88d07c9ba1363cb2ba43d135301734d6db290aa6859d9da5b5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb28f2d83c8da304e3eb176541dad193c1595ac0725fbfde13dc46237e8bba64`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `797cd8354cb93635889b3340969870abd60842b1195479e3f00184be55af3199`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ae9bd6f59c3c60eafbbf221bec2245841ec2d941afb5dba54333592c7424b4c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d88d1b8f4046a085a3db81b303e47675f86d8cc105f964ccd8f7ddea0e09c2c5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a02eacffb8ace756af067e104c6b250b1094c8fcf76b9ef9c8125ed79589db5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1dc56c8575d386e3f3966fe45907cedb37e6a97ccf53434dc6ee1612b07ad60c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1789b3ac4a6ebbde3c82c7fae8c1fb2ec585d4a4ae7b590fb5ac81a6cdff0650`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `86c134629436e4de658c49bb3e1dff548119b1bfe0ae641ba6901eed95eff70b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac60f0ecda5c2503aea8366d7958bc84cd92847193d5872e8c829981eaa37e77`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `842641fbdfd9e290a39a72c6c835059f57a28805c77c8bcb2e0ed47e5e7d51e8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `359810b151860ac02092c8224ccf9195c4ff4348eadd2581e0f7a64c684a1b3e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `447d326769f0bb3277091338140e213617e7ef1b6aa52c4e7f28ca15d19e8815`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `607106979f4bc8b036e467d952e3342a87e5bed03a331380aefdf9008b65ea6e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa0b3a5189a293be75f3e13c0d953a32efe0982b3d6cc9de6af9b34227a9ba76`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a14e4432ae667dd9fb5557e11b31f6276f65631f28e6fa9e19ec2931e1872229`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `802e2c5ce02a30607607fec2fcfc460a29c97ff7a6eee8a5010409e70e1fbe1a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc748b7043305ef74e2a9f7c81f6d66e8464a1409d3ed38db8100f52ecc6f892`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1bac911d8190dccbc036d58aa39f31683e311c7bd2eee84c4a0162655f86e886`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4964e496050ab7a11396c4eef8eca3319c7e89f178588433508d06c68827d8a8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a82186da6dcab227f5d0622d0d7db9328a18964c3536bf69d668ffe460748df6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `734e547c9bf6548ecdda7a7f7858481d3bc8c36912d8e6e6a316c6a6734395eb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d200358edfacf5a05aa991bef0fd925374dc8a300ef6762fc9ff08eacb6a039e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `305947850774933c61bc9ebbbe7c65d3b923efc8a0a448cbfc0ea9b5e354413b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b07fdbb4cafdce40bccedfa12b8e63544c55c674dc6763e8552ae916f5e2ad18`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `10a772717213168893b7051c7b9698117912d2202ac906f542c25009c49a0cd3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5ccbe4bcea47114839757ef19c828fe5e469348464e4f267e445f394923ec35`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d9afa73f58ec8c8dcbca1b3303fce2ffe0898557c2372ee91b458badda57ddc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17ba1a65d1c38478b39ee389e9645a76a8dd5af88f279d58edba7256de776f3e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec62dcdaaaf4d93459653ef59651fce3213b0a9780400c78f7729b531e80908d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1cfcce4f9602a2133057162aa484505455d59e54a804b87013de3fd1506b2d7f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b1a005af0e46dfdd95992b6c9408afaecf21a4f7f132f6433cd69ea7f0d3b56`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc908d6c162fe80b64c6f4690ed37d21b911e01abff98e7e314c0fd7f2da9590`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0808c03d018fcb8a144b5760acd01dd6bea02bf139bc4215cf219242ab75cb4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca3ef50ccbdb7ab64e6bf4b07ef388ca5eab8510360648d2de55636c35a2bd99`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0523e842521622190ececd22b778c7eae208cabf28559ed029ebd7c57eda69a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41f379355a0a868816387b190c48c29a17b63803baef90d5b2a1181c5f1eb7e8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6c77da23abf7d6b2833beaa5bfab91560a66531ec2de5a569c5f4445b42e331`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd80ba120748d28e9e91010b7ed78d1dac8ff049e0082e8fb1c20cdc09c61e39`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d05377ad45168ccc9636fdd2c6f98069ae8ddad26e6fb3c64b5b8530841a551`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44528e9022b72b878768c34a09b60b1acb7b8fb8f8dc6443dfd0430ae65f2aae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0847bed8003e90fa45b59248dc07a02e449d5266107ef5ae1a3ee25fe870267a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9902cb04c209776c0c189afbb705301788d7e1f2c87d045b8db85bf304a6dac`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9112009c924f0dffe97a1df87f93fc336d4c416448c5786415a578b3346eba1f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8db9618c411eaab82b24a2a31ea203d311774d7f2e559f7ee7101343391894fe`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91662c3b29b145a9adfe73f65e2a50e51321928b2f94d0cc6f9feca72b45847b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3610f343223974e99dfc03f007436a2b2005967430fc474c808b7ffa90bee974`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54b160a9f1984701317cb5b4f2bb8dbbb5d485dd725d17afece7afe8b3a5c137`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ac1ea9838481b4c3b4ade224a9ddad03b50ccf916df3e839d26f97a717ffb8a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70ad237e2afec9849f8ccb9d75a95b7fae8a3d821410f9562d9066d4be26f5d0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db3c74d1d0683fbe9283153836c0d41b785fd01d0b7c8788027c116785c6f71f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec3723d937cc1f5a72f072048aafbcd1155bbd058aa14296586c949907ed4edb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `slices` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a9bda2f399345ec048c93a74acb27ff1d6adced91c98c736640f85b5ca220e0f`.

Go returns nil for nil input and otherwise appends the input elements to an empty slice of the same type. Lean represents these branches using an optional element list and proves equality of the contents and nilness. The Go comparison also writes to the first element of every nonempty copy and checks that the original is unaffected. The proof abstracts capacity and allocation. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/slices/slices.go#L351-L363) · [Lean model](../../../lean/GoLean/Slices/Clone.lean) · [Differential comparison](../../../difftest/slices/clone/check.go)

Go 1.27.0 and Lean agreed on five boundaries and 60,000 sampled named integer slice cases on darwin/arm64. Seeds 17, 2718 and 65537 each contributed 20,000 samples. Go passed all five independent review fixtures. Returning the original descriptor failed two nonempty fixtures when the reviewer wrote to the returned slice. Starting the copy from nil failed two nonnil empty fixtures. Starting it from a nonnil slice without a nil guard failed the nil fixture. Dropping the initial element failed two nonempty fixtures. [Reviewer control](controls/Clone/main.go)

```sh
make verify TARGET=slices
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/slices/controls/Clone/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
