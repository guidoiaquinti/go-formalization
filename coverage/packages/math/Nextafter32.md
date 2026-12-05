# Independent review of `math.Nextafter32`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Nextafter32.lean) · [Comparison](../../../difftest/math/nextafter32/check.go)

Evidence SHA-256: `f75622d47d4bc61053173cce09709be03667ce9b5b10829f76175e3f2d2d0f60`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `172ff3c8f5f6108bb7639be6b0f542aa43ebfc82873761c1d7fd6ac9394cf934`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ef50cd68e561e1b7b72158c25d1e45222fbee06b3d0312021872f8ad16e17590`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ecd9c9dbe4253c592bf795eff26b3ddcd19a1907b6448158921fbfcdd60fd8c6`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0238dbe8373cf9302ff067eb6d74bafe693e1ca3f401cad93fa72622265d50ec`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e3de59ff0960c6d6defa79b6af148d369e069312b0a436e9b1f63f6a8ecdb104`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1ab4f14df2d2702d3d02f3517833f44459a602058f4242c20cb2b91df0172949`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `55dcba9cadf38e3ce827a727116143f8ddce0233d8168550f5836f4070bdba2b`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `957f6743dc4c4b5b469c1f1b3edb8a1ecae3101a45f3bbbe4c54b5953bea9c5a`.

I independently replayed 576 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The compiler-intrinsics-disabled comparison also passed. The registered reviewer control passed, and the source files match the integrated evidence. Previous digest `13413b32bfd66150330fc9eaf2ec7bf4cae7d853f4d114d451dd8d378c0e08b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eade3bfc7572f751cd4cd7c372cc726d20837ab0ba425b88d06111f9f8f032ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71c8f1db60178d6792ea40300b4d74b1fa6c0724626f28be1cef0f2a9610638d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7a99aa44fd831b6b81490b082dd52243113a9fe9b88d5d954aa590b0c6e38ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d228429ccd962b352b8cc59313a146c6b1a02f867d3d32cb4b3aa17e9900b8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `655fbbc69735f54c2458c8de3828dfd6bf627d5eb8ec5b265de0be945d3d49be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `192423dadea3bef06eb38a2df6c7384e185766d21fa0e5feaa47f4efaa10115d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0a0945624d4143bfbfafbee2f4437bc263aca9ca0d9b4c100971956ac45bfd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ee8d87965167d55716251b863487198fdfc7246c4a739e16b38bd315c249879`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a99852bb81ad87602f003a141513173bff19563f041d3ca2215968b165f6b57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `349d20fcfb090220208fb509e17c6d0fd258fe194ba3152b2d87756507e02afa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a429bcdb22a928c153b85888d42939c4613ded68b8fd7dceb3e794889840330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f2999087bd8b6b2a81f0ec58bceebf075fdbce6310f35fb461510152b876de3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fb152df4b8773eece405307fbd647ba6a89553ba45a0f00bfa7d6acc845e1bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0095d271b9fa12735f9b4d58bd32189f725617cc6d135ddfdd6bad9aa79a2c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `820daa32962583e161d6e550580e7c075f396c9ac7d79a65caa883394372d605`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89d253873910ad399c836c1e21e7c95e2e30d06204349f8341645c47dd2fde2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `884cc8f36243fd8d3592fce0fd8295c746d0319b3cf8a7d3ce512110d17a8c82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `712f745f180c3f645189942c906b0555a697cc8092e95f27d76deef527d56702`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae7e60e2e886117955d3527836d2765d912d4e5781701735329d9382d221f448`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17ec34911f424424e3ad90b77cfad40032c0043d678a73ef6d84477668ddb5eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63b7e60ae163eb93e82012220e69e6c97846b34973baf230b74c0999e5bbbb18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e3b184b375318ede7debb9decc0cbf961d18831f06b181b16586b6b0c7eaef7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5c2d758501f51a8ef3a91c48c0e4ef034f8ba2535db4bc80800efaf4fd29a3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fba40a0414d713a6a062953649723de08791e6db98c4c450ee5cd91fea50bdb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9deb5fd683a82573c1331b2d846f045de2857769e252d7da536e7fc576105a75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deaa200fd9bbd628d583366e9a1106270e6a56b5499455d61ff834606a6cb572`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64e9bb6507d1cd336e9e9280b84e5d3df38c1544cf4dc550c8679ecd6da7d020`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `404d26100304dba70070caa55c0733249906b863bf185777fc195ec402ef5d12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71ce913aac3f9b278cd8c6c581529bbb98901bbbbb1c7aaba168b7221bb92893`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef8f1820bf2e9736b5683171cd5c7062c8c093b95a256e4be387238b77015459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `880847ab8a2abf570920fc2d4adcb73025e7c375f23dd88ed71dcce12f3dc7f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `999146834226d8b543e39ab5ca4883b44c3d0b54d2413677b5a8a89a26fa8b26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10d9ed6e694dc8f8c42260bcfe59c00d153d381e2546a01878d1633f4c2c02ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8cdfdbe6d1ccee2a6c177a9f1ff78047b7eb1dd7fc9ddefdb2e85ea04fb7c22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `692070b1a43778158ab1de984de150359cd13e6b2378e440b598e32a5150555a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1513773b927f785dc405c28c24f43a5b2b70a0d338302e396f85374b94c2aab8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77fd8584984d713a964804a03c3cbca58b7a737e6def5242446201114da58f95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6027202d1218d07c93644e0fcf78a95d1d93e07a85496887eeb58ecf218b174c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `980a2fd1e473f7d3adefbfe47d3da7f6df806f128c729a4df858e9efdd545e62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f78d6e0a44cea8ce87324d32c8043ed26ad00e61b0c534303991d8ed767e5531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09dd9e7782a7d597b429c84ea85a730b863bb4a9e9d604adcba4bdca6eadd424`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b9a258cb8f2459654169f807976b399213750e97b12c1602617d240a9e2017a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `405c815252b92dac78b7c021236232dad0a4fa344b460d557cd4f4eace4a7bd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e12f775984630fbe0de985d7947eb665881e28b787ee6594d7d04c13de07d260`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0cc4e4aa1c71a742d0f87942cfcc9db056c1b120e40c86150fc441b627b9252`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb38811573f9d54ebc7ea85eecdea64a2a3a801c981f1d09dcab7ec3dcb255fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65335f06ae83e8b87b496c0c6298530c9e80d13d9dde131132be50a50dd3b8b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3205feeed65e6da92b114660fdec77a04d85713bd48a6dbe970750bb19ac2970`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e09111945109a137889afff95316194cf212995b445376f88d56b391bab85590`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c6f16c9e386fa338b3246d0516c76989ce7e76baa35728230fd8fe5cc40a39b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb6e5e6e0a09ac8ee02eec4ff7a1f8b0b7bab503a07acaa72482e8d680195605`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fde8db955453602ddac6ea1667f1de4bd9b6a566899deb460c081d053e20173`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a7edb277b91df65ebce73aefd867ece73a6038956572cd6a983b4a6e5747389`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c979edcd3b3d3036e6c66a1ee88a7dfb9571c37dc216deeb600a023ea14f59c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d59a1089a29d8c125575399a22531ed8a976260df7cfb59ffbbaf32fefb3912`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6b8a068fa6a2c282cbee7bf5d060a7ef22e86b3bbcebd47611b8db3f9cf4241`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8376391c6388b46a3d66adc22f7fe2ddfae746f7684b5aca6ec69c6576a1d39d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7f40a55deb780f208f738bb284ad50f9d5a9b7f57693927b71ca0638287ccea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cd2201a1e69d20152466cbf0188603d7db8dfcddb165de48f4c48a888f532ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8071b2aa510e90a31ef471c7d468dbee24248c762849a8d5e9ed8a46ff1fb167`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `538329d20fb2f02a7c3d6eec79ffa7d86cac40079a3ba2b7b0f9f5f2703bc08f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaf93261c87f869fe3a3dd0ab2067e9865322ebbf38de1ceee5dbb4dbbb97453`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fcd57b98b1cd62f72b8e5bbda09c824e99a469b96f8ed4b931b745138e416e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70cf441077eec33b834c4fc474dd7b6fb7374db5babe282776b416a180be89e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0359a572abd0fa1fe7e83cd8dc3835e5db94a6838867b9997d860088010d6efb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `527cccd7260246ce6bfba69651062b9ce34d85d4e36ca0e2204d19254bbe6a8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56b4a2906038baf8f33d9c9c9110e4fb28c0fdb3fb356dfeede6aad551c3247f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8920b9f2d03d5295fd0283223a61e7d8f3f4bdb70bc43212997f16e646125e75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e52beb6077a95acb7655691e3f5044278c0ce4e45ae0b712f044b633a5599241`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5df56a83ab60d93461581d3c2eac96c95e0458e00ab0a73c95fcb491517dc2c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d046da815b87cfbc7f41ff1cc2d705b539a44ec4ce9dbc0b26651a9cc52cc1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21121fd836b779913cd081943a6a38b3ab2b57bec98845d46f021c52b4549d5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56736b427106bbe9dfee8348bbb7159f10a93ab38644babcb0d7170123786e35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6024ea89a3ec17a0c91350969191fa6f16435a34915793b9c7d4dc38f3cf8d05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12768456e205e99dc46be6c570ca9320c6e8fb314218822a3ffd97086ea92d21`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca02534f03eb6dc4398165192a99341f33040edf2308b3dd34792ea509911ad8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0bc3421a676406bcafb048814255942322b6785533fdc5af9254a77fa00e83b3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91477c3354eeb34f64338c007bbef59b7114d6fc9d74da4be06483d6c6c34271`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c91889b89fa2ed57dab50deeaf9f88c245d4925b37d74c444711ab0d17c4a7bf`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ab169ce3232d936628dd84f2d66c938bc76ed72fe4c83f630ad34b48796730ae`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e45efe900ef80ebd21dcdc21ee7f2c6cb7430515b9abf1205a34ddb6ec33e129`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e794335a262903b2f03688543e7a25fe0083a3809507c115f61bccc839d94fd0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe1913c304f7c9284c6c2a6ce52994254d700876b95464df616ea2d01045cfe0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cda6fad6488b4f1f724708ab65d992825ea2a42152e9fb89df2d6a546a9a8432`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a11f3322dbe525c2077765bedabdd16bd4f5b936dbf4918d21fa679916cfdd38`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ccb6e564122fbaf5f889feb954068387d3b0a6bef72d6d41b09426d95ea89164`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da6f97ca6b73066dc4145ff612e8a1b96376829926dce597bf9b58b9cfb84339`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b78abf667758176a6bc706a154fe2c7275d65979d3c3682b8ee7b54b1c755f4e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f0b8f65e5628ea2e236bacf2dac626e7debb7693ddb155d945bbefc34c796b4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53962122dc96dd9181f29602a17dc439793b2e91a68e8025c48d078e7b78dd2a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `247993e54de97ea827c4eb50a98c618a5e54c3d34063dc248226e590a42a2067`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ccbe7d0d4a1993b0365c46d9dd543022a351c862af10a2298d29b6677a577bdf`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b0aaa12c987adb47b04d1314da430ea25f21b8a5a4c87276f6b24efc7187203`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bff909e5eeb9979ac4b3aebddbd57551b4f1c216b4f91640dab7604c17e3a6cc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06927ac69ceacf83c17b8aa4de9e4de23867b91e34e881b2ef8ab8f101b1ac7a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `961d5b390ee8234c2d321f6c723e54ed3affc9f88123e66e0a81e81b71cce2fe`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4cbd07428b89d5f0215c33b35ae6b3e704cebd3f56cda14c2cfe60240fda31ec`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee9fb259b7a24308b8c47b8e6ea935bbfe67a5ed79d24f4ebbef97d2aa9c7827`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d75682b1ed74688989497995a6e7b512616661000023fbcaf333ea253d47e145`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3aa019db080cbcbe6894d9cf548fbd7a01bcd5e64e158f032fc23bdf09b69a3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a43bfadc63d2faae17370c6a2c45a76bbe1699b279367cab6cd6f07395c2a94`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3954b3705862bfebb1cda23f6584032599470aa7c683a0e93cec6403e9516318`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `51ed29f406159b4dafc6a265794babf401cdef601144a0771758b7138d6de09e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3511043e81ade0546a123c357ec0b219c2abd8b03403f6f70612a8c52cbdf278`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `56b63e37fa8b595232c5dcaf0c1e5e2e9968ac6beb55fb1afa27fd0d1d0a8635`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a7257470ac47557281f870792170237d9e097e57e4446a02c2a9fba40a04324`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88d3a8a35f8d4c93bac4618c360435db9ad90ca1a024a0d531ca73e06ee3e4b8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dffeb6b7b1d7fc096e4127a102c4d713d6a1ddd583ecc98c1596ac8c5540c58c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d5b4371752ba87146ea89817ae4230613e556a08e2e02544ef50d21ceb2a023a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `610005d36a01089cddd4682cb59a530792025801296884b1a5168ecd33d902bd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7fa83d1efb0200997c43c46dc9eeaff50c849976d1a81f4854ae488b1f60a7e4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ca9a81f7fb545cb2f5cd8058c66864046cab21a6426df49953fb2fd9c8720d72`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ad0487626279cf4cd31f2f5f975cb2bc9d7ee48e91d87db2e319a76f7a876fb4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ca920602d76d6929859af3b928c4f123f852903e0f3383f393598081f03bbb82`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `66ed2d1484086b6ec65de41ea020435efaf08fdc8509160f11dde7ea09602ccb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `80bc70de05d03c1a4bf66824bc5cc6cba1447ed70b597fcdf51e13f8ae123bec`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `658b3535a25370d7efe7503d5dcaf681ae461f0debebc52cc0a9fd856a2e347b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `45638766a3a1c1abdd3078995cc514a0f16ab2fac2eb61484e16dafe818474ed`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e7021e015c3f09819945deab4bfbda60cdf096f528969ce7a4a3b2300df7a1dd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `95c1fc5adb58caac57e10a7119fa6487566fd7b3cfaa6b5f8c9e4d074041f527`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `df5b96da00fd37312d8e65898ddba4288fd6161caed9806d8432a007e578f197`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b0243b6be745fffc9386b4caf5f52d9bc41bd114f383cc07eb8a0bf60f4c2040`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a7aa39a9b1c878230ede4d6568cf8996fb50169e8752c5d35fc647338b0f8ccc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f6c99d9a9a980510e062670495cd17d9aaa94cd6ecd62036b32749aa0431f28b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2638fa1b4cf1d9eb8870f5b350bdf90d22665a36fbf1e046cd3d74b8d5be927c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `85e01f9435ec3436f1e7f466779bd8a3364ba3cf2a699fc27c749393444b7058`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e876922add82c372411fac4fb9f80fdb2d160f3f8206a52d57cde9d5ffb837ef`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b7bc8ef2a7240d92576cca897c637fc33cf1e481f13e1b1698e234ea962b37c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9264556fa02197a4d4570930780c93aff57ef6f494472c614173b34530ad4ec5`.

I independently checked pinned source correspondence and replayed normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `9b4cc2132eb37683b7d6837027e048e794731bbdb7de5fab047bed0d1c8c833f`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `28359b341a047c7e6dd18f4b5f8ad56dd82eb881cd3ab0593631bf729b377043`.

I independently checked the pinned correspondence and reproduced the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `753f8f072774bae98411e4aa0b7fc7c483bdba0d22c39b9c0016b6df09d7f212`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `d184cbd685dc9b836f6563dc15b8075f8aa89e64b30d9927fd3ff159779c82b9`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `c50cdc4bba6769bae97b8f4ed7796f25acbf78fd57821aafad3f17ecea452576`.

On 2026-11-26, a separate Codex reviewer checked the pinned NaN test, numerical equality, zero step and sign-dependent bit increment or decrement. The rank theorem fixes the adjacent representable value and the sign of a step into zero. The narrowing of NaN is checked as an observed binary32 word. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/nextafter.go#L7-L29)

The direct Go and Lean comparison passed 60,576 pairs per mode on Go 1.27.0, darwin/arm64, including with intrinsics disabled. It used 576 boundary pairs and seeds 17, 2718 and 65537. The independent control checked eight exact transitions. Go passed all eight and the mutant that always returned positive zero for zero results failed twice. One counterexample steps from 0x80000001 toward positive one and must return 0x80000000. [Reviewer program](controls/Nextafter/main.go)

```sh
make proof
make diff TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/math/controls/Nextafter/main.go
```
