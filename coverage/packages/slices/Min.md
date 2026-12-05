# Independent review of `slices.Min`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Min.lean) · [Comparison](../../../difftest/slices/min/check.go)

Evidence SHA-256: `c92e6e5f495a155e3a93df916b1932be504c3c6bddb14f95f455e41dd9c7ea3b`

## Independent review, 2026-11-28

The integer fold starts at the first element and uses the minimum on the tail. The control rejects initializing with zero on an all-positive input and checks the exact empty-input panic. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `8d84f29c8b3312f192d5dbb0627e4089e0c6fb613eb68b71cc36903cc8d475a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78e5238e5d444e460e2af289d8851c89695237456c2a855f1ba50a7e1491dd09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b797a07bb486823b543ae21686dacd61aba2f80040ef4f03e24f735f3aedef35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bb98f3cf1acb981901fe256cb497f4b74c5e86b19cf2d489b3b3c4f69ee58b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0930ff7a0c0c6649cf7033b3a45ec6a5cfcbbf312d107721a0f824637647c9d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f4ec821e91c7d4ccdf7436ed13d31308917c3d379194cf9f93428bb839fb7b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14e372fb5a8c5a3dbfb9c8bca7408417710891a8657969adf7fb400a7e1cdf14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dabdded2d1ebf3ecf95c2944e80ee47050b5b543976bbc245f4bb6140841d945`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `225d634126213b311ad4aa55767a28258826e9161d906ab49d2442ae0accfcc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7567e7394b62cd63ead8b852efaabcc6566d030bd972254833163db3d828e8f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c22a6b6ac73ba385f44a528475e58133e32516eeaefeb47bed3373a46d6e53a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59ac4481ea72723d6d071a7a436c0fd8954704480e369821515d0fde17dd1f59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bc342be8c89803daba4940c8618eb9f0108a74cd9b369e13370eea8c8e69cde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92a391bb1a3d2f5761c2121bf70e0f4bd93c57a39565139f0fcccceaa10d2e0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0f74fd534cf7effbb4b903c10395d79395d2791b0849a89035beb79c39709c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b35ea6ac41ec6506e9bca8aa2c3fbeb08d8e1030dc477752b9c1573d1ff918d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `019cec12662cf1dfb5145b85b37ce2c0742f53280f4a8b0e564eb4660aaf6aa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd97a8b9ce970fb68ed1d46eeb06240e78cc438a85aba290ad72984b604fd55f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9aa5cebaefc2d2969a9d36b931745d0482ee3ea52a4e38d1de5fe6f3db3f17d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59a62c602532efa402ac6fa59c93204473416f74c1c67a90117ae77a37408d7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d844f1bea1ba6240085c95137f3356a9bbbb87f0ec8cdeaedd3dbdda80854811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62c28ce01a2840e4d7248b1ffca094e03fdc0f935ba1c21e9106bba34a0e400b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a6dc84aff7aa88559ffbcb9b81bc7755e86300852c44c51c553e6f71337e2cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bb097fa7258d70aff13fcdad0d8d239723998c175131f49a02d9d041b702f65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c1f584cf4463aadce1d2980f23450ccb7111e187762d4af17efc2641fbfff93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eeef8697e99024b86bd631d06e8975b2b3b96b707bdb94148a36d13c44920ac1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d47126fb3197bc3d2459dd10168dc8831df07a1cc05b7fbf66c85c19e8a7762`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecf94727936fcb388b1af8689882d3bc9a77c915e539cdccccc87457a37eb1c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2920b04f00ece7a2a7ff1140ebe927b6b66fd537e4fd2e7aa85a7ed19fa47fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `951f6319bd1adbbd6395ebc30dc2a0c41fe3c8a790618b9392fd0ca6c50b7606`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `824c2f655ffad53e441ea41760965b3f6d620a45f3d5d510ea1f7eca4316fc72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `712f0f305de88413d16d7c9a5b47458419b5068cf650425a8facfd0fdd67b8c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af514635b94fce622a9b74e943c3636a2b66b70605450999fade102e91277e97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5956379a8474ab835d5cc2389e3d2f0cf90b175e7b788b2084db79d2f51ad317`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `347baee29a3495b0486bea2c55f1ff7f3f6b1fbb2aa2dd4cae8917ef9cf4b580`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3ae465b0f058223f8ad345839f0f6c7a00a06a479ff1231fd37191da54c6d1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18521cd4bd9629a0f094d0128942c537393bf37cc5f4b139bb0d7b705a32e5d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e60d90fb5160911d67c1985a27cf77b42ba78c2b0a8aec2d051f6c2743e924cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed4ca0e81f60ac08f1661144238b70adf97a99bfc63b12169a3c5c812da895a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dea3d26c7116b34e3c4a0c79fe520796323b0c30b6667d1dd9cc441f79a5f24c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f847209e9a210cedbc1605006cba61c35c20664b2036541203ebd1be36407321`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db570bf9e2f26561fb89f0c71878c3455844438c472d6990edf495ed893b8b2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d19e7211571c6bc55cf5e288b9829d1fc58d65bef24470c64930d005e1cd531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28e63e29b94746a94fef58d0e31b16a2c488b786990ed828705d98d8a8049133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d14768a8f75a528b9021d9aeb1799758f062b051b63b459df5fe31e770e9e591`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc98b2e48f80a7aa7b2b197b85b965a31ad0bbdf3289b96ba3082e0dad1a6f86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b3b1ea39b29d896496be0f9912dc77196e40201801e1036d1d1a8e696848a93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a136e92c055c878b69b71a726c33f2a83ecc60864182560ba427cf024e9c6c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cb8cfd47281ffae16dd08ad2607d691d69f01bfb873d488f9271d5926b0ea2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `833640942c87c086ead36b6a70b2002fab6800ab1ad6c54f4d5c3098b395088f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfc1cb9061dc23f1cc8cc45e3a66ffcdae7ce20f21152a51e10400f69c05c95d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77a1bc073eae52cc3bbd059a4e160b3f5712f0e4d759b734d423be45dd998099`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ce22859e0f8810e9761040aadf90f600b9e0f997fd8c11f053eca7ca91356b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67d2e57d50cc89620133233cb6f72b1d7f7df2e63eb641dc456d5a4b6342bdd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c74cf3911969280a7fb0a71c92619a10dc76a53cb1fb8190c44309a024c0a315`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a151100e1ead510f58499e6eb9713c414e267c0337255a54129534e011c8500`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5909a8ac10ab08b9491926300eb29005c505fb360ea025a3b0fb62caacea4070`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2467af8c2428647ed9e267866e959f6bf201760752b29d4353636b31aa8e701`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39bcb2c4fbc3c449aa2a4978a161ae72b2f1b60495e3b596d18f9605318cb72a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `041eb42de71cd51b98b10327b131cff92e7e89e59b56a8b45d57afce1fd642e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53ca581731313f58aa9497177f5d697ae4ded3a2dbb9d44128595d1ca81854e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d36c5ab053de73af90b351331774675ecc32e1d3b52a6b7dc32012fefa679848`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb5aabc3e448f7c163bd112471b34d13adeae3bb8bea10b75dd389b2e45df5c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0efb2e70f1405e714927d3c0729929b80b9d919ecb17f4ac5710f9236a308a93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83a2eb38e22e1aabf0e3fc422d57838656b8709c0e8615f1e0a675ddb456c6b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16dc1d48e3425ce38fcdcc5d06d7933b838b36dbb5d17c16041f00be86a3778a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4f3bf7d390936e2923795a5756f6a5b4a229754fdde7c1245e983941d47ece3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2261758e56140341dd0e1488f84d2d62611927f9a23e3c70b583c5fea644b23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce9862e773b70d6883da44201c1b21ae544ee4b2ef8afaa6ac783b352192f33b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47858448af3966b9e12857ec586ad992009429aa6b8c7f83737b552046b35d5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68c6e32d9d81c26c9852aa0cbf74288226b9e27400fdd701f7d86669c07186b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61ebc61fa0fecd3531827ee9df9c69c0a9ed5c139ccf849a2e911add18d750a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee8760aade2a8698fdab026622da98d5cbb86e38b60248bba4ecf65080e6e315`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6877d2030c65f2699d8fccbc7d58f1fe12555b83fc03ffbc035ce16fa1cea6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15a5ec7f6756cf324509b89dcf071cb9e86ac1d66ec6b7f8650afcabfc14c441`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55151106a879c04a6ddee92fa0467c0af2694b1dfd6da3295cebc477cfc01ae0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac1bdf63fa2e6f5f89478f5c63210de934a5e83a74fb7466e84067b6ac77b5fa`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6857a7f78522ef77aa3fbd58a0a3ce9826065cf01eefd85448d66bdfd7a3120c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87408a834c2d78ca1c7ea273335dee6e8937fbedc11a5bd03c8db5da09885368`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e810c0faa042bfb2d37fc2e677dbd1d4f91cdb5ed513eb10ade6bbb2f9fe25aa`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53ee7d6bbd717b7018e64828417fffb9206c178523dcc0a45ae6356ce719265f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f996dd6926d02fd814c1cdd69b06d3f005268d2df101e7db84b3f325c6b2097`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `074459eb43a167c09c4d322c54cd594e5189d68495f13ff2079648ce965d526d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9f00c8cf32e880c722bbd5c9edb4c5b02bdfbd5cb4b8bf49994a11053c5c279`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d46fe297f273511647bd2fa6b11e1d028cf16cc3790bd309b7d0088ce8e273a8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5762488f12f60ac6c647bd6c3f9bb95fcdc7ae184bd61ee868f8a3168dc06e79`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0d85fc8f7bb872e06f2657c8e75e76931c0f496e0faebc3f097a5e28ecdcbe3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5dc41bec4f518fb6280ec5a8ae4ce2a341f69d619f52d553307ee70c2342ddd9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `880ca5e4ad4ceed7955f9138acffc6e992b1afd5db6d66ce5b9c9b863fbaff7a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0aa620d06a2c2fbc164fff516fc951604e9644c0342716a82ddf404f1cb0c55`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7a850135bb70d1d54ff78c3efd08499643161a37e76f3e7a4c04e07f14049ea0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a455fb16b67ef7237cb5e82519a9efc14ff1f39335b5fcc002f76c5cd7dc445e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df593ba6541135a8a5e452893aff585a3d180c2307c8aea8d4b666a1c0bba26d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3424fa42ccb54771b89f93faad30403624fd72f6ac0d1f869e94fc34a53f5340`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08892b92514409bd3695b0166d586412ed7b61455dfe7bee1b4baf1b7281faa2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15dc6633ab2aa8c0ba9fd6a7fb10ba5a7521c7e01baef0be77d3d48954ca9e0d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7a6420c6c625fdb5d7aba33e4f5435330b2527c9552f9084fe6ebd7a324ee1c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da5f8ec9c6ff6bc040ddb5f190c6dd1ac33de028129a92847236b171727989da`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `13a018020aba35b8ff684456aaeb6fe6a27ba80c96d595c9d9e7122f2a3155eb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `071c43fc9f000ed0c49d78562de9e45fcad2e74d7a83a098a537c3a29c61aad2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2abfb201e0a6cb3177030fe93e8f94d1bdf1b8c929b775e6bee9b45776a95598`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `65bbdfc241c0cf3d24e9a39bca347c671c741777afeb1d084298a30b91004b03`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ba8c98cf17d2215bf8e1e36183c27569a3d6e93fb6e3a3d4f2a4331d39102c4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae3c5db4b30409b5657217f8c3863d9ab5c177317a6bfa129800cc2d2a99a973`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3260b9207b0434b3059ed6a43feb37fdab772f0195ed57efc1d7017eac6aa554`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `563e8ccc140018df1c7dd429bfe3967e0d665754f4932f5e4fdff76b54f52893`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `035495f81400ff392041b5eb5e77daeee8eaebd6598a8e0ec12f049445f74dba`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b78bfbe70c8191c008a712d990ae13dad9ec1d852c72c89d67b8f21dc72e742`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d4e133372a677a1f425e4501841925ebd6ee972a99b362ec35cccf5fcee1eb7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac497856b547264a0c98f16d160e01a03bd103915a058886b0c0db06419b0097`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48388404446d3633d2abc4415bc7077d6fdec40379abff9a36746472238616ec`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf02020bb686f47f08bb0f89b7c0bea7c55d10ecd47a0f221399d78d2b2e47d6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3febae779824771466a24e1ad49e38dbc73e41221b9549fe38e26ebd89610881`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b90f4f79dd8c69bf99e771ecdff04438fe123ba15a30f598025796abdd1e095c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ccea18b6d6b29dffc8395a8de1a27ae24da8c92fd55bc5166b40d1daebece3a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15b14b34e1ea197cbf91ca57d94460d3596bd7bba148063d20f54cf39df2f041`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9e7f013a052441b714cc33a1a58fc432b47885fe90019b969b35d4e22f3062d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cfaf6bd1aa687a7ed10e8ca17807bb35a7841f82aff7d70a4bc03603f573f185`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eefb0c6110d4baab51e6ea8581d3de3ae0fc4cbfa77caec280caf3195dfd1ff6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1a0bdc6b2dd359f6b567b33204c6d70abbb38defb156f662078b3d170c70b33`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c603b62f598a5bf9ac0b926664dcf220fac5c2443f1f7de5cda57ecd87ee3b4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee7be2c084db0bf382149727cb647ffe5e2c65afe634595516b400e64f63ea87`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `602b11af74b19413eef2a7aae20eab6a0ba5383c4456e5f00ca6c7d2c0040831`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c67d3728797b5656db6b41f9805273a7f984c90cde8ecbbb70b014d094ed2221`.

I checked Go 1.27.0's implementation in `src/slices/sort.go`. It panics with the registered string on an empty slice, initializes the accumulator from the first element, and folds the typed `min` operation over the rest. The Lean theorem specializes to ints and establishes that the result is a member no greater than any other member. Go's floating-point ordering and special values are outside this scope.

I ran `go run difftest/slices/min/check.go` on Go 1.27.0, darwin/arm64. Native Go and Lean matched the sorting oracle and exact panic message on eight boundaries and 20,000 samples per seed 17, 2718, and 65537. I ran the shared reviewer control, `go run coverage/packages/slices/controls/Extrema/main.go`. Seeding the fold with zero gives 0 for [8, 3, 12], where Go returns 3. The control also checks the exact empty-input panic string.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
