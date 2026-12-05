# Independent review of `slices.BinarySearch`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/BinarySearch.lean) · [Comparison](../../../difftest/slices/binary-search/check.go)

Evidence SHA-256: `6d8771e83d73a47ae4ce3177c730cdbd5bb82a57ae77ccccd74dc63982974cfc`

## Independent review, 2026-11-28

The linear lower-bound oracle checks the partition hypothesis and the returned index and found flag for both int and float64. A duplicate fixture rejects returning immediately on midpoint equality. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `48c8b7f186685d18f95796e3f60360e57de432f8ef03ec346168e3aba9a3b9dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73397779708fe2f30490903f9b7f775da0aa2279ba57bf106f521d4e24c9bb07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75b4f39c08140480d125a2378d427abd4d270784a711b90b9761c30fbd77098b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a330ff538cdc19c36882e7fe1ddd4f798bcab75abc4a46231d88605cabb36d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `630397c58bb9067fb74fb3e983b88bcd7a976ba3919f2a547e8553bcc3dcb0cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `887bb2599a106f46a1557c378910a95110086b5f76e41e407624c835d7ea47f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4edead2161047ac351974afa76b43db92c19880865cf32370dfb0ab76a2e35e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06de42033c2b95719b6b2ddb0cb83c68806f24d4260a92533b9684b27f40eea7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `553d47e98e22d07b459abe24eeb9d4a0ca82d279c91098dc91afc81e1e926161`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `881132181fee73d45a316a4e0945e8ad18e9fca532ef5c980a92f044e1de10c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25b72c975ad4de451e8d2ab3a05c1dcb8c1776eb034d287f6ba6db98e3d44c20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0faf61666e8731b9d41ee8a40252d4fdb9cb6e9a9dce81cafbc69c500d50b34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `277e2b237ca0556eefd210fa6689134a1c40d56b9120e5721fa4e62508e8e044`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c889986541f4331e4119c97af81c8768f6f620023ff807a7c8a1deeb7ba914ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d40f4e98e334c433ad59617d544d7787b78f835bd3c0c31565f2f162f9e8166`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f38667a424a007657abe5171e8d64e33891e3662b3b561bcc900440291acdf7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0887ff29ced35f475050f4d80207f7fd7cdf08b7af2d8a20f3afb2a8bb048ebb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aa12e213df9d4ce8615424690bd3389718c7327844f105f23c9d8ba6614c00a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f3106d0208d5858b6448e61245d8b7eeb518b814a32e9a7b2ea930cd965327e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c50920db64e2a0b8218a866a761dbd11099bc36d6f2de90184431e57821c1848`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `612250438b001ccccd95e5812ee917880fb1126b591da572029f141d1bc6a300`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4947208a852fcb972788a70be300818431d8fed5deac88597518b5c290f077c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66f155fe900b4634751b9d5924a045dd352bff4382635a61a4512f5788ce623a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2241ea3df88c0267a5197f3216b4319abd67d3110b8cad7d2e7d08418d05941`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c5f301d5ad26722418c2ea5463fe8cd46a827949ecd8ca6ab38f27dbd7c3a1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52461cf25ec179c092a92cfd42cb1934fc486ab8f5133a7e35a9cd19e2869c94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7604747670a2e8f91b59b24f55fe8966fd14ff5df095b5ff1aee4fe95c36a317`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44d6a157b12ed40b1d0284e29795de1a86087265f2f8c2bc60616b6dccaca2af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b9f315c1078a07a45ec3c092432c3646fd3d1976e563a42fb845e5e6cf9c05a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb75da03241c156653aedc0620cb34f125b76eceb90c3785b1038a8fb7d8a0bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76f70a15d3147cc834887c14a1eb89bf32bd5a1d55409c196b3bf1b474a5111d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f39b2d5b6005bcb62f0a88abd941e5889c9445a1fc8745259dd8f4655c25b40e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62a542ef4b6fd5f5aadb3014e071d0d55e6210f0e149fc4b9a78d6fa75fb67a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c733859defb37f78f05ff9eb6ebe570ec76caee7ba288cfe83d39392543a551`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bfd3c4748340a7a4f9e8820547fd38c4ea43a5f4b3a862b4b97eca500663e1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94a91eba68bf792003428e691f8214c2c98876abd67be0b84840031a64574be6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63ac8fc78ff5a0ce7b7cef6c0b07b425ea94fceda318899a8ae0601f653b2b93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79db9ef87c95366c2cb6a3bebb9d1d74bd24ea8bd50f981d4dc6ec38b48c5722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7844dd66a9045020f0c668c6f9c8f29f7a0a23c305f9845a5b086e952bdc817b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bd108c727b3116678a949b99304bd39bafb640be4c4daf47d564e61d19ae704`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35494de97bfb40b7e8aeed1aa06a409c1900503a6d62646a4d34cff0bbe072eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d10a7c9974b4082c1c9e2bb5375ffdb0cefec1a9a996b738e5df87e363dff08e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eee353b8b44c804e27864be2f993b4a4fd1b074981ee8cabade34cc8f2b2b61d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63a8fc5a5d2ed178638513adfef92e46f70a68b26c15e9790eac1a948b98c8b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `530838e04786ab0d7ced32ad32b093ec8727de61b663d9c459ce9dd9a47caf38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4400fdfd1f4418f490b769a3ea9c8bf4bd1ebb8516aae1022e06c8d680a2909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39f67ebfc7aee727aa9e2447db8d6b39c44f3474e3dab323052a09f7fdced900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6102d4001a56ae11f6d4e84ffde06057bb450c4d619fff82719a3c0aa365008`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f93468d978a16fa5302394dc173276eb0291c22c63dbb85991402490049f3187`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `771c8ec960289e25eb971d3fe9d6bf358a0241c554fad229e51d8c9ea1eaeac4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cad676cd7c1b1bee63198e41eff04850fc5fa3a113db5273dbeb9ddda11eb8b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66f0fe1f3b804b05c8f3f343393ff33807d9700fbcb22a22383fbfc2132ca12c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66afa7caf18743eb03f734b8f9ca0c57781005f6284590470250a7eba64fba07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3dd6c5d816f734e7146fe98d3f80f2dcbdba3ceb51ecb6cb396df1acc4447be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6df53fed1f7a8d2bf5934904bae05d278f4b1fa376b61fa0f830c684f3acc26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6483b303c3bb8d30f3b7380fa5021940f4a7443e3dc313dd1f0f9be418aba6b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d44e0229e390f1c4ae7d95ba84b4ee8cefb7f99526231a1dfa4fb8cceb53137f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5bd91f8061cb0200480beb8dbd83cf6e316b9f58e5325b659d2ba8e308efe1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b992707e5e2f3ed528ce1004633ecc24d980a690fafcc69157a44534b8b0d045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc7b01cc789b215a9aef2e43b8a5de00f33a36d09224a19a577d58899f4fa1f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c638710ea4e8b81a24001cda2ed3b4917d096ad7eca8355ab7570120f021b66b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `187d8485024818084eebdc0a70093f77669da01517a881708fec6d3380f17839`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1aa97f5a0c57df0c713e90be1e16b94939a06b520f186e4c8a65c7752a49469`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68dfc1237f8390e06aacb23845263874bc61cd3466b890a7e67347f37fe65e92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52a21428bb6153d97355b831e68bc83a000c985363c014788e1f9c4a0a28cff5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d902b0ae812d297e0663c5d0092979468d06b4fd10028ed8a2d38d9b3f83033a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9deb91ed2098cd7817143b291b4930a0bb1a2d9e58f663813972a2f676bb3af2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44adba69688101ca1ff51b85f0b38afb7736951e7a29e9fb2fded2b504120720`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b5d021c9127dc46bd36454e6d8a4e0fdd00f1124c910a72bf1d8cadfd9e0f2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3d907db2400aa45c68da36efa1f1e48b65782091c37cf0e4d15d19e49069cf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d06eb6a1480f6bfc6c00602cd498008d7dfd60b21776c723c50e0966a50407af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf047636651f40178df2b1b0d858a36f127df00d8a1e5c6477a669fdc7b00c89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3036b22b36656c84d27c5f6d3848b5fcb554bafee33ceeb297f66acb7b3678b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7279ac2d5723da9dc205e2896ff2c0f739a74b4b835a9697dd2de642bb459e83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc026425a500f394e4da4d6a46ee1d06e1de30c92a641f68b8c1b035ba3b186d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cdc98dc00de0f41943627298f771708761d4c7ee0f4d156d13141a62e99be63`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c12ba7c2f502c998fd16ccd3620958d769140ccda22bfe7d75563ce9394e9150`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `56f0f5bf836b97cca252e4982b2dc6e29267bd222233ca6246f7ebe1824cfdbb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `458269fd17880483b002caf718fed73b0008cb2ee5ff26aaacc767898676cc1f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `33a646a80dda2c903fbad3b6182e0333edcfd8509c4bdad2317e142b3d3fb787`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `32f6f0cb1f44bf7c748d2889598935bd2ffa2bcc2bfb35efab26580f680a4c95`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f46addfc539b1c27fe2f8c4ee4e39903fcf3d2a502f0f346f5ea958d92b69e1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2fe844c37e9ef7903c517314ee897f5c4c72bb6e4f3c08d28dc7182c25dce45a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4fb5a8af5b5774f8ff8b938f4ffde61b9a599eb679a10cccc10d1fc2a2d35f5f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6cb2cf6f77c6a50d3aeffc7a53ab70e4457d8cceb580479bc7ec6d2dab097466`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c956a3f5cd326d2d8a575cac48255048daf54691a380aec4674ee52376073e14`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4eedb02abfc3bef39241f544936c4b2b2e5180ad648dbe05642a5f9b8bc8c5f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46bef8821c3ad824ecc23749b35aae710f722e0fbeb718f2f8af1f88d0ed168e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa2260c183b1e2eca48cb467fd7623bf96bfef0a1382203a996bf9a377216a74`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b40106a6e4ad15e5318fa983fb56a327a8645e73985891730e5bfe053ec2fa48`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f263ee81665a6c263a668ce0607380c5acbc602c0ee713fa2d8922a8a284a0d3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a6d1de2a872ce0f31917a092cfe285547e68661888d4e08175b8b4bbbff6339`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e0c4463583683dd2d81e62dd09a6151fb80ca2818120ee961a19da39783060f4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a348e221e2667d5f4d8537ab20fb18e4f6b09c30ec60b5534b9fc09abe902900`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ab34e361a15d778faf64fcf0438e7005dd3916b7e19a68b62ddc96168e7d469c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f504ddd6aa694f2ac11452e7454f17e7f04e1cdf22eadbf05e192a7dff1be369`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `01c2edc09176e2e5b2b0a3d98e39db41fe2b6a6c7011902933d5106518819347`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25607b860ed9753eae3c4a3db0b9fb758f340b6f4aabff8e220491f970ba3137`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41e5d3cac0de5b31091f50e8e506d6e6e69075cb5714948d9e2578a8cc644aae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a710dec7c1f51a5b0bf0c550c3aa5082f8b202ec8f1ce9545bf0ee6e4e148409`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c65e33584a33af37a991514787200e69c5f8dd9e1beadd11d27a9536ce2c3ed`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af513364482b11550fba05aa816befe5d4fb8eac42217ed0988ca5e99305d96b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6587ab8961e0a0d3466aacf74d8f36d8bc7673131f8abf6f3c765410c7e63e7d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3fcc7e3b39e4b2b2dea83c30e2dddb6d3c9637139398f5f6b0bad0c7991ab6da`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `887e4f928ee208af0ae2eb593cb0288bf1d8c76d417595fb04e88a52c8a8078a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `33460b4ef4c51f12796eadb5cfc0db396348428f7ed785f754740d09b841a563`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `016246bd20f18fbe68c21ee19780944d654e6c681f7f50dca75a976dbb6c28f5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `26c862a313fbea5689fdbefda2d24bf120fa39a551a9bb5f52d9aa5d949a163c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5341e7a99f9e0f5f6b30c913b321242913b306bdcb3bbedd822745d0bd60ea14`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac2cec45beb15c04f824eb30f79e437eb27dd800d08ed320ab79f0c415eb46b4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `887faf8a16e8398d3341e06d0eeac7239f2bbf993666e4e1ba513242761de97b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89fa600dba8bd1040fb0dc62928728f2fc3432b264170b0acf42612ecd9529e8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec42b5b026ddc9b662195567334ae308b8291e2dc473e81579a056cd38468ddb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `325a292e2990f1533d7bd31730f40a3330175345fafd2d9b7a61557742035667`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5373b8ce558629921a208dd3c9065eccbb8123fcdd48a042836357fde5d72f2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d54f50e3059a79bac324cd737eae3ed7100e2d0167ec5c8fdc18a602fe63509`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4f2927e9d438a96f12c243172ce4f5b04d130f929e08f9dfc4f765b83fa5141`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `680c9a0ed686fe2e2504adf53384bcb34cbc085b0e1edb8f64a21a25c6f820ae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f5f8cfa0d6507f33ae1c6a5331dbe4badb5c67250c025f8b73deea68c0b239f7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7dd8eeffbde2d19b0a0eddcd7134c8ddd270e17a6e5bb0bdaffbab58f6a3c4c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c12d79bcb0aec69ed819cd95ea5d53696a313701ebb31b611bba871af8e6cb47`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `213f33d7fe10b7efedccfc2e6cf758ab71a790748fbd9aca8a3279e38a7f1b50`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5cc0d384441b50c5388ab59f8c083aa8ac5fe02a3b5f4862054ca17e70c62f97`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf93bbed9b1fc1f130b6143fabd8200128cab607bf4ac12c170dc90d99a2ae67`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5926bd682a1bafd22abdf08212ac571861ab7f1dbca4cb6a05d84758c13cc2a9`.

I checked the pinned Go 1.27.0 interval loop in `src/slices/sort.go`. Its unsigned midpoint conversion recovers the full nonnegative sum of two Go int indices before dividing by two. The Lean interval theorem uses the less-than partition to prove that the resulting index is the lower bound. Go then tests in-bounds equality, treating any NaN key and NaN element as a match. The Lean driver instantiates abstract comparison with that equality and NaN-before-non-NaN ordering. The theorem works under the declared partition, with the float comparison specialization exercised by the differential.

I ran `go run difftest/slices/binary-search/check.go` on Go 1.27.0, darwin/arm64. Go and Lean agreed with linear-scan oracles on eight int and ten float64 boundaries and 20,000 samples per type per seed 17, 2718, and 65537. I ran `go run coverage/packages/slices/controls/OrderSearch/main.go`. Returning on the first midpoint equality produces index 2 for key 4 in [1, 4, 4, 4, 7]; Go produces index 1. The native control also checks the first NaN match and a missing key's insertion point.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
