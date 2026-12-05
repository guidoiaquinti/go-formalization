# Independent review of `slices.All`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/All.lean) · [Comparison](../../../difftest/slices/all/check.go)

Evidence SHA-256: `bf5921fac892c1b9015e76d13ab3904351fe559ee269e81d3046a0a0705b20af`

## Independent review, 2026-11-28

The source captures the slice view and reads each current cell in ascending order. The state model accounts for callback writes, early return and panic. The control rejects snapshotting, ignoring a false callback and swallowing panic on two, one and two fixtures, respectively. Eleven boundaries and 60,000 samples passed. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `2db2bf5c1355cdcdef4638a4b5f643fcb4db7883dcc1e109a20d757d39dd6b92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e06bb321a1f73bb6597bcd7cf98b73b92f471f592a7055898dc2752c7389b2ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18841346e358a0fd6c862e3e5d5c5112f79a9823530f4f49309cdf01fabe5d30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5ae6e05ff1864bb8893179882425f98bea7a66b129ae4442f84edd04a1d1fc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96a97c49a08a9b72e8c6adaee2930568d2bdaeacd4c69dcbac1c66763c2941e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17441970ffa92176db7a15054b6caf358238c8dcfe638f03c00faa3a9e5efdd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69178af0661da3598c2fe87298089c4c78e1974bce599f97bb3fd65efa2b4381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad5bb92a36d06001359f015339e9be5beda1e783c6dea5cc8876675e81acdbd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39ba29dcd482aa4d3d97c6c01bdd14ceb53ae61856734564aae11d8020004a70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af611667c0e9ec6485be2744358410b9b3fc1773fc0ae56516ff59f60d40573a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23b1e2ea6e6a8e354015b29af5930373ff8e6d692295867c0cd84cfb38db9331`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `893b8cd11f125098bb9e786d1b45a10bd0912582d9abd12750315ee667b7a709`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be5a5fe9b7c4f9e00f8600784ea0472f26f421dce49f3d78dd345a65e55308a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4b49adef59b321e95f19faaf2ffa177fc3a3a4c6f84d932fc2342e414f7ffe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d30bcf17318e68a92c27da8b1ad2a3788f8b42bfff463f2581194719adcd648`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `728863789fce4ae420b0f9ad56ae68ad95de680f4f03b07926926f9e1b5f8824`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a436b33ba500b60b2f3aacfc4a91a5ce65cb2d81586eed17cc0df3a257c86fb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b705db1c493fb7633751bca1c86bef899ae80a67e5f57725cb0203d337669f42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7349adb60998f25057d5e167fbed35ee72b8b744c07ff0d8dad7cf1a803c711d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `537f21fe5334c6b9f426fd93f398cb190cb679ea236adfb306beacbce5c2ae29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6a9919e9af193fb7b323d0e95f512eb57b90b8acb388ef0e7967f8363dfeeea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9df9e9fe6bf4a83be2960d8a395677ebf80ab1452103c4c3e7ee62f77b377f21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1467a19c8ace3e4491c936139eae2d128e426e2bb7e6bb112a325ddae5020402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18acdaff97a19c6bdeec80e586c4f8b3c8ea40ff97a1e366c6f5f3f8c1ea111a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3e1cbbf863864ef8f38e6c5e976a8775bcfa015fbd632f29b6efafd39a0ae3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70c0b0068a12698a8a60fc14b526c7f7f5fff66c4ed32849c7a4b339ac13d56a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d410e7e4a2ec7b4f0e2fcfe1e85c1645539e5cfc592fc93a43597949330d2694`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8217e63bea3c1cb17de3b041e8d14267a046f38cc4818100f853887094db95f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e35f03d304b6d23d20df899dc39b4dd55f4d66813ff8b6a2d26534f0791f9ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b499f07ed9597a3588702bfeb8eea2d969350190e78a9eda48d5a2e0b9b728c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `783bb000e1c09114c463e93d44f042578895f3886256ebe42304281fc159e9f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3348ee49699def879a45d03e19ed15afe6d6469bd7745395417aab808ed85c7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fded1cf0cee607ba1b6ab55bebf1f4ea8f22c001a8a8bda7015680fa86b3592`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef61a2aad25eb0e2096ea3010a3ca68fb9307b1b4219bac92035354c2bc88149`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a77c28e1a237cab38f568a3cebe213b2dc8875136edf7718cbddd765f0b455d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aef064bbff2fbea2f298ecb259da12d2081f340c6b1feff80f8f4f8bf2749ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df4a57bf4db6511fdc539d5c8df3f3959dc9e30cd87bc623ad1b0e562c0261e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da9a18a72ebb2537cbe89d4f2ab70f25efb630f0ea2fdb8b621742bef887880f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d20bd1184581eeb9cdb56227af97eb4a3f0af17dae8395bf1a75201751bcbf66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85b864fb25e77f64be9f8a44f44bc8eecdf82f14a6746c8f646f8cb6378ec929`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3d36dc1fcea07f5fc94bf09637810e2c08d62caae98374d8814e500ec3d76fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebdb2523b9118d7b9ab993036a7833796647bfe0fcf1004cdc06d2f3c1ac0d61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6b6d8f78a3bef9f24782a9818382cdb3680089db3c8b825f48ca6532fe23782`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e78a67dc3ab1e15ed45be562efd7f86b9593686cb811f15036d246103a432571`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2635110a6feabec904b6200dbc86598c00c7ce81b2851c57fdd0096d1441a72e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f065fafe2252cb6b53105a4d2cfe429e19f7ba3a20884733b17c6842d438670b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2acb51ed5bbf880fe1668a34f7f37e6374e6e7018c5bec8af08be101ac2df0c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de4339f3f15b346b2e98ae3e16c405546680813d4753607422c413ed6fe1ce19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f132e5970d1e78edd1543346e0aecbb9da0c80f8dbe6113453cd94a0dfba7f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d594f9349d02b7e4c07313271496bf7b55e364e136807a79437f7d052721b6ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2485083043a8ea027f49bea883057fe51a0731eaf0c953e47fe0ccaa784d7298`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `997a62ca7c5b72d490b7d042f43a1f2f4a48001e42f2980cd4f9a419129b7548`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aac969acf8f3ef0ad40aafe564697f6287fb8e4fd113d54c61fe9cbbfc61ad12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `538dd1fd399a19e6e9beb7e49a7c77308d7d1a85e0574c82a0ac2696f0647e0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66cbef95aa75a60ae7b17cb2f33fbc5983e6a466d92b68e4a5a69ed9d3d7a6de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8726c3017640ef3194050f76db870cf8abaca9409d0dd4dd38a67305f427256e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `182606addcfb1f544af9f14fcb910c05265a886e43a4e72ddc04b644a36646b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fba573a4926ef4ce7388aee5d246c8bfc36cf9995ad9a69778ff3702a07d2562`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8309b57a732f8eaf4a36aa11c57fcabb99e6c198f905422a260d7dd9eeff8bf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a6476bc15273acfb9810d9fd03d63e037cda933509432bdc54559a8331dda62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2bf9809d0cab22e98d601d101eef659bf468a28d61d671fbd8f5ec1d2e2254e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e768287726b095558d9d96d0a9c7d3b0440fe0a73d0b1ccd0faf1a16f8248184`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a517166f085cc08e5797bc3e0127d49b88284b0e54316b083dbc649236da2ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90d80bcfbd0d1cbd07bff126d748628c70cb7d71e5522683cda7045ceab1dba2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a687d09a1a6bf99c2ebf10f812855089b662342a8fc63efd22a85e58906275d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29fd359920afe1ef2f1c2476b234632590496f8f80c960cc66888192901fa6b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3354da148ae4143b05447e33d90431a575056f2fee6e339b53a0ca412f8df272`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc92a2c36329d78dca540c32618c2f119a2a8179813062f12ea5cdf23318f78e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f42bb0f38b7b5d7ed2223353439ee3bfe4978f8644c3a51b6db257e271cd73eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2acd4fed799fab9c1d2b0692a649204b4ab4bb3bd98f0bbd3dd369b4aadede35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b7e04f6794657656636df4711a9ca9e44c8f467637f23170ea4869fb34e123`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0ee163d9f10c08bdba6d66f2fe5ccfef1c7ecbd7f39444351976376e919c7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `156a7053e6f9151ea115508ac11918f5a7d48f74438ad753697a015e397ce842`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fd838c0ccbf1ec7d44e047cac1ff7a2025b117c97707f364647748ea176cd79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc8533df96b7b2b3c1b8b30c56a3411cda431c8055fff9530013c40f24a0ef01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d26b24604a4bd0da8a7f49afcb12a25efeeaf7ac07ceccc00cc44fcad80f63e1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d24892207418869d33a4cbca18b3743cc752f206a60398f37bf4e808b1267c96`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b734fb2cbaf9418ed9a41187082ace0ab7d5a0a32fc936b40505a74797ebf61`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ad31d07a949714706941d00011f3bfb9eea4883e503af5d7c7797741c9d6012`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d8b77e26cf7e585b6fc6601b469c56e7fb5bebcb1881e81dc5a88bd220477a82`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e96c1def12d2632bde3ff05a0a5e48866108c2636dcdb2ae58ae6b0123427aa6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7ab27ac5da1863a1daef33a25badd0317c972fe0fb3393b8fa24d5dfded2c01`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `314c249a0ccd255ee51e416421be9ce1a29f6cff1ff3b86b06dff78e22221296`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `67710a52d0120c8558b021f28e497a60f506631639a6ff0b21cb95d4747ad732`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0afd3e28cf633f6864605ff5522fde1e9b04a68a5aea122c8156a28f79fc3be`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a93d26b3b3137f0975e7223513b6ff41015a1b50a571bad870477c0297154719`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e685832925f0ee9d5dcd68ed72230f6b2ffdb02d15407a99c84544708d78c0b1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `758df8d4a2e167ee80a85db2419b3a71ff3898b704764886e93a9324da08b413`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cdda32104d4a37abba0bc8fdfb1e283d328d05bbf887075a968bf3cc43ed8d28`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e0bdc2415845bcbfb88e622b51bd7217cefedc834c6d05c67e0a8729e62795ee`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0000015c14cdb4ac07b192bce55a8c2758c4d21f5bc16b72e612821916de0238`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d9936a5f7974c7e87c20f62627177913a5cf258138f0b98d388371c30643478`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df0d072c3c404fe5e5a694cbc5edef6bc76b41e96935fc42d40d06dfed5d2b5f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb54fd5b2365b603199cafd3d8344021d42123cd9dd2c3fcd1f3a28a84962fe3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e66f842a017d7b39a7625553d35dc96837a055e4a11429ca513edfb1765dd2ae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f64cfaf6d4460d10233ffc0a72315938654c8358a84df065a53653538a1eacf5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a4e1e4014fe0561ecd33c32028e4f9f66ccd58f3e7184befd2ec644ee9e085b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0473cbb3c8200ad0be3ce24588a6c13c3363bce9156005c2c8327bfabf6e0cbf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a316aa5afa5256c3a865532219c66602d9ebefb3c54ed9888678685bf13dd1d1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa6ce72f3e4d10d63447f2a2f78b6f91d3c4103c7020e8ca172ca14fedecff87`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `75ce5e4201bb346622946e541f226ded29854688ba33315aa9027762251a8f13`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1bf022059702e653b7660fb7ec4cff62b7bdb78e3e0180949b5cca7b24fffd34`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12266fec5f48c262f5a71c3d8c06a6a8822db486afbd1c6f440be0d36e556476`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0e46af334ddf58d2a336432ac9f65ec3e6acba55e010da3b5151b42b7dde8a1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `35ec333ab4999092ae63792333a6cca1d66f6db679a75243d9ced6e9bdbd8194`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d1ad94719813538d480ade27b67725957ef01d5a3abb4eb6ddea487f6c3fcc8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2079354f4569f49b30245be05f32021f7b95b2842770fb62398a2b8050547e80`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2630aa583c11fdcbda75bba00d8d161254352c1ecaf2ddc47c1d4576d1e9d421`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dfe49b95e186c40f5c70714b13f88b018d4c80e4c1e6d7b2989c3219f9fdd5ca`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c71a66c31ff6b11dcb8ede46eb2bb8d0a8ef1832a0bc9a53356ca987affb69aa`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `444ebfca769356fa10c8fb49fb159a53251db5dacfcccf13103c68ada5ada5c2`. The loop and prefix lemma were renamed and made available to Backward. Their bodies and the registered All theorem statements are unchanged.

Go captures the slice header and ranges through the captured elements in index order on invocation. A false yield result returns immediately, and callback panics propagate with earlier writes intact. The model represents the captured length, reads each element from the current state, and passes updates between calls. Its theorems cover full traversal for a continuing callback that leaves state unchanged, behavior with a nil callback, and the first callback stopping or panicking. Later stops and changes to unread cells are exercised by comparison. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/slices/iter.go#L12-L22) · [Lean model](../../../../lean/GoLean/Slices/All.lean)

On Go 1.27.0 darwin/arm64, the named int slice comparison passed 11 boundaries and 60,000 samples using seeds 17, 2718, and 65537. It compares yields, resulting backing cells, and callback outcomes. Concurrent mutation and runtime panic text are outside the claim. [Differential comparison](../../../../difftest/slices/all/check.go)

Go passed five independent fixtures covering nil yields, traversal with live writes, early return and panic with retained writes. A snapshot mutant failed two fixtures. Ignoring false failed one, and swallowing panics failed two. [Reviewer control](controls/All/main.go)

```sh
make verify TARGET=slices
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/slices/controls/All/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
