# Independent review of `unicode/utf16.RuneLen`

**Verdict: FAITHFUL**

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 65,543 boundary cases and 60,000 samples using seeds 17, 2718, and 65537. The registered independent control passed and rejected the altered outcome described below. Checked the pinned branch behavior against the registered Lean theorem.

[Model](../../../../lean/GoLean/Unicode/Utf16/RuneLen.lean) · [Comparison](../../../../difftest/unicode/utf16/runelen/check.go)

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `c75ef994ed9e3b4f27fc594db65ec01beff4209961e843e050b194dea89f4a44`

## Current revalidation

The source cases and the plane-based specification agree on widths and invalidity. The replay includes every BMP code point. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 65,543 boundary cases and 60,000 scenarios using seeds 17, 2718, and 65537. The reviewer control passed.

Previous fingerprint `f45084b9da89eb8beb5d45e15063bc10e35e8a2afd9c6a924adf1de6a664630e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f3c1c43d296d4d96cf202f78c684210a516cf17b4afb39166842904159cdf00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9298403d8f186af9b5f80511390139ddde34352f9ef10a8ee7964c814c5c09aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf483b894efb58d8927c37d238bfb5a2d22decc93427a02d6a7daf76ee49e44a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e53411ea1460f19fb66ea815997b89820533088cee676c25cc0ff5e23ff1bd96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28513080c597f55cda540d82bbaa703f882036abbd276d76429e8866fa7a22b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7485f39ec84318034a11646d8075fbc3293479c4c18055e6394ecd92d1de653c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `353cb169c7d3759bbe5594bb0b7ba97057b2504a44d690d947c5573831ee0d60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `170363fee28e93ed2e4b6942aa7f573b4f255f47c26bd1549d25b588e2e9ed77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2ed1494c5a5ef5c369f735c1be53a7328cfb4fa775e58c028dabdbbbbd10ba7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `041b60f3299d1291f6cfa217ff94d2e86dc821d367a9589b3045ca9986d20698`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e354d3c0bf740615e7a3babea14a407dde2a4aaa3243927af3aa576a7e634238`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81597a584258d64829a4341cfebd1a095ceef6cff81f60090366ac2f763168bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e78e36e2f176580b23b8f419fc9e4089e4e37f322360b61cf865597f5586d55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7982dde1e0247fbd3715a2e1f79da5e209f8d4e9ec5284ce52e25c8471522ce2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a13b0c3fb2e18d7f778b41e814ebf768e30b492c4428ee1e6ed9bdc8a8d805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b13a6c592c69c4c8e6e1c6bad060fad622379b833682f8dc0eeacefca4600b32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95552bd2cd04514435bdf14ea0c3c1cda9c8ef237663bc79b585f5d29bec4817`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b44b4940ad396378f79db8937461b5f9c9a36a1849ddf8226bd1506e0906538a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0da3bcf7a1144979578acbf13d4e52a368df927ada5178050faa4677fe88960a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7f1cb83aacf4aa30136d07584688305c1ac78d55b8d161b01152edf2a48957d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c40df94beb2e1783776704b381a680a1b98d072471e4e9fad65ad7d646c7aabd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3e00b0c2fdd50a2cebe65177998eee8c8cb137b152144d69ab44ae885916238`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06936bb717d319f93bac3e8f132145ecf6072a825f801618be9fe4ca3fbfc8ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff518f12057e71763c14e1a91dac4062acc4ccd373a0d599624d31bc91c81f66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05cb560c7a66215d0999fc11a7b06a41e0ff62d44658e83fda10d82d1f800baa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `921fbd81aa07b413c462dec902bd4e9b8f860bcc4d59a896a192c62475bb2c99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f078ca569008c859455c98182f490b695a7007cbee7d73001aeda64347316d12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3614ef366c47b5c65c7593e4d469776c09b68cdc347c9affeba1c8dd9ebda7f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `169430a860eb8358cad025f43af78482f5aaa8e98981f449044458cdca8b18c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56f423319e46e8c3b8b7d0c4c76d847d42ce61ab416f1f126ca664962abe7ab4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c8f806622981197b28c227dadb0b2b97257902efe884c6f06def5345e1a60d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00f2dd5618762800145dac6c22ec38f9e331524a4f81b4821bcd567c4639bb64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b34b65a5936b62edff19760e9e13db2a65d213add3a7441a48e44a74f7fc446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `735921f1b14137c44ce73424d55f05b1ffe2b3d4ad97ea70851ba026f7f2e370`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b182d957d22295d40b72e5f6e6c490aef326b387c476e7ceff93327aad1a0f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f46f721a2ad1f5aab0c4facb7c96008d388b01b8bbae2048a56c1cddf5f0a69d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `142c4263ba038b314fd02dc6b10f9d0ffa22bfb9245cefb7698e77fc597e74a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c71dfe9ad4e0ee0e51bb2c490b26036894a1f92a1ce9e0b8d8bb4d297fa1209f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80d2b02c081d86e14c0f5a49fc869772de7b863201ecbfa5bbac2b85364646a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b6be593f1e3c0ebd02d0bf357fad969585ccd047503482ddc373bd0c6b189fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba22b4d5c902337883a4b9704f48b7f79d5fc61c868d3c957ab0ae5f86bde7dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a32a185dabd4740a3b4996a3c751d28230c605ec059727c57419f462d7fd4da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f8d6eca1c24ab876c85b14e3d81dc625df356319bd9cf9a7e49b9b0f0968304`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc0e72ed429ece9ca4bee996d0c99bd01a7472990166317efc5d5ed559e8be0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a27a50cf0fb927a8144870cde514230518e9f1467013277bb739b07cf97c192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93bee99f697c06e498ce8732cd48e9a0f5d3f90ffaaa2fd80c695387828ab7f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `259f36af0256bba483acbc190461eb77688436f40ed29f0cfedd326611a95ad4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ef1bc947a225ad65286fe0ad2b9b87c3192c567d0c5e00b9798d697e79cd709`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76c677d9bd4ab301e69733cb49764937bae6a8eef6479492a7c778865da700a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7044d0f1c45cbac04cee9cfee2f8b448e9c0f14f8da3b645e9b4798e431d321`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4c09e9542ac5c045b038d86a652c75a0bcd4bda8ca5e2e2c52cc1b3c00f1fcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `953d7c990ca24616d5c7cb6855828bde977cfa61167ae7caf0c4f8a60ae9e945`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36cc5f7db104a16fc59c7a6319d7ef564f09d5d5b9a9d8dd2f64456e87425569`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ad65170f073b36b086d6128d7b9e761d3c804a7324b3595adc6d2aa8908de99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `170c4a01f0f76309ae17811d8a5acca9456ff0ad061358e99c17e2f6e95f9dce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f02bba1792b4d4de4391f8fddeb416097d9410239cd9a951c244a60105a007c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a504802e4c938afd36b477204022c376a7bc3136fc6163dd1e8e38b22dc15a6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3569a3bb1ab1ca5ebc87bf3c3674fc00c57f8c179fabf5c0c7a266f2c68c792d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbc874221ca5e2ba614b9bef317f36c93c41585018fe97c6fadabc385f6a8bdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd51303d4a4506592325f8f6c0d8ecc1a10fc8d45a21e90364b783de29358302`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `993f57ebd5df15a51e6a764a124a9fbf2ab9a02a5cba12bef357618796fc2085`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbbdaacaeecdbcbbe78ffefdf0ca8967862c717437a5a57916aa409822d5466e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `358c14440657da5a7fdc12201b7ad5e95ae0930c9d019f488cef822661760f27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a64ab561355db848e1ae1937b6e5190b067be13601315662ece6534f330a3da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7471a4ed0389a8e1455e383ea69e64c1676b54e630f6d6c3a5a9fb97e2746f27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2251534018437550abb15a60139a286b8b07c54dbdb05ac51c126ef0c098b565`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e54c80d330fc805e44166c7604461883a362c6529452ae65d101f1eb761e5fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adbd28e3ccd017d7b0b129ef2599133438ff07fc044ad09764cca6fd6dcb5e9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e2e83a62be2b2401265be5ef36093c2d9e72707e25af72a9cd2cc7d18b45630`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9ba68a83ab2f3ad1652baad4a899a1260e8fd81ca13eddabb218a82f40e5c17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e812dc08b39f4caebfcaf1e7cef2b1576d6148d6ba786849f043cb4dae37312`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c92e08062b1d5f0e3e20cfe52534b7a968982b85f9206dcd32db37dfeb599af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `249562c1f2f466a9f4cc933595fc1825f26cd9295c9d75a2bbe26636981e3870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e2db5c30b8d6cc0b13adcf2a795e1ed32d4d64f109a9fddf09b2056f86b0988`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84fc0d9ce4040b32a21b86ea8c730beda20b47fdf706ca449b5ee837f66cbb98`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c28b413c9a3271601f84f62540a47a0f322292a41477e41d7970b2aa9fb55b62`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf59fd018af6df962ce6b77b00af5c48b395e55e7e7bd31948bfaa019c4f88cb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d02f61021dfd9165d2bed2d79bd86b59d803958c0cddfe95d6ed3dd012ec778d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da8e781bc0f4a0c1693b38fee3d6bb00d96205a2e4ff443beae7dcea85233049`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b887f767e77f004e17d0b79f7839c0dd954f5e6c34f3d02a565dec2d5edd9555`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `618f6a4197a8f1be9124a12d423911122ac07962e82ceec66e96ef6c08ba4616`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8f150e9298ffd05563ff6900047f057001fe75c00a699eaa69a15d09abffc04`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e12fa0485bd0da70ce586c7a406733d9e27ed07881d5fa3bdd44710d655994bf`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c0f13decc199e3fdd817ba32794132046458fdc8857e162b59dc3878067c4dd`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a92543f7e6e6eca12fe88cee868144f7d4ad968b0e2517ea9702f1c142520576`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59c64778b12d3139be925411dfc9604b05002b4239625881d8ad42f8eff4c582`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c025833810b1c8acac67eb602b59f7d016c120e28235266ff050bf67565f3bfb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `99ea825d271a84a036d1bcf97722de7713eb798d43ac20236b2b7b4964c9a231`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcf7d99cd037ec87a9640cdb97b6a4b24a3af5d546ccbc0bea09f2325565355f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2fdb562c81f1326a05bafa5a4891967bbe3f442c2e568980aaaec965fead8472`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8d95a3551c9afe0ac0bb7e896b4af7ced9219531ccf4f963d94480aa794ed32`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a8c39a28cedb024afdc7ba243069f3b1a332c088609a3201f9abbeea2360a3ef`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19a3079e2a510f67f5f57b2d4957fe64551d19706dc5143638195956c4995011`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ad096ad3060548b9fc5495b213a16438ba759ba7206d9d0b32675a5c4344864`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d5a4aabda1dfff35e0ce94e6de6f196a01f4271affbdbc292f731c696c1fa0e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6ba04edec67d7930a83c4bfd2a43e0dadff2718b4122887e90e24fa1aa056ba`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8e53516e1bf524dca95538d92d2b5330519e2a01765d9233f8daa93eef4500c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4b454a344d2306462b6a2bed4cb342a980d0d4ffbfade36a129a5a45306654a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `274c6b1d804f54b21c68bd993608643219575e3a7ea62f59858ec67a25b48504`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a7326037aca66266261e5d74734a485ec5d287795c285e75af931c66c499ee5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `95d73ddfa9b128db0b91fcef27ea32f22331a448b0e4114d7cbb4b191823e1d8`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52ee4a80f1966afb411528b21ad19c1b516a1b5af5f2f8a4123b544c15584b34`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b3447774f5f01613d1d4210d00b110cf5e0747640d551e957ac9950ac501108`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `abda5243de069af4b353f723fb8dd0b04244d0f4fe40964657dffd39617db807`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d9fb86f9c9e383f1c3ac59266ce012cb8dd287782cb9878ec363fcb9d99bd30`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f4da7ebebf25ce34c66ee34686216d63c334784e9186f9fa1354d2853662818`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d5bbed92812c62f5a744f2ab57eeb59fd9ecb95dd795c617742272d90bd7fbf3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8bd6abd649070727a37f8917ed0e040961f4523bb35352eeb18208b692c60c6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ab3ae9f734fefaf1dde44c122644cb7731880c1c4ed7f3934591a515354a56fb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `75c7061e14597a5e458ab2e81e9e59cfca7ed71ebedc204cf8de9b8c06c8bc4b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `34418cf10a785539270095d2104b66b33b866fd345b4934d84e43eab0a170b01`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `90cbf9cd270807bbe6a13403384b1b99ae13f0bb6a848492fe093fdd3d7a9992`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6ed9dbcb58a43c31567bd5059904173c2bd1170dc8792d0e74ff574fcfe92290`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d6836927c1b45ad9ddb2d9e00279e512f0de435968bda6cc84d7f9bab30d1766`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a23301a3cc8429830839c6a31da5bd3d93b81ca15dbe334da8d794b8208e0a7e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `42d0cc7dbf6e4230fcbaf60d511d312eaa64880cd00f4ea87998616c4bd010e8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f23a8e4446e555cdfa5997f60e8545460bca5f0ed5c46a744faa33f37484c148`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `acb192fef96379ea1cfde23ff327da771bcb7b52314b7b735f5d4c991edcf216`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0572b30155d4bc29a9baffb45eae6f82a0dae6afc75b3d9ba6a808ffd4f1ebc9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d608c1e085c86e0afda330b4da6ffd7ecb59bd6dcb2f692a8911596f712a2ed8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3575bdcaafff34c2e41dabd853f88642652b79fdcfefcaa1eb0ecf127cafa51e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4ad382a0931cbb43a28fa977bdaa118d2207cb9802733d364b9bfb6fc93e54aa`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b6cb426bb8eea856714921e48c30849346b28b5c55b4d438c7c5a4be92f96654`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b73032b59a84decfa84af26a98e0b9a9cafe28a34ed32be539835dfc390a9b53`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1b08318f695582105af89cb8490f783c0de9e8df48d1d22f7329f45c23a63759`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4e19dfc9fa9eaa4388bc8e24f4fde22502e232c3adba65c754d5aff348b949de`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `dcdb0ed5896b4617fe1d282dae64dae9d6f3b2e5e41020db20da808db6984481`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2111abbbe2dc2373ca5db429d159fdc657724e5a552f683c2b63d44b9b24c18c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ad871707c4f781141bc8a9816a325c80d15fb5981c2a9b34e698f23cb93ee987`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf16` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4905a344ee81abd3ece979512aa28f86252c7c4d09324acce217510664413fff`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `aaf62c5e7ef7c9ddb17863f6739d40e2aceb749a403a39621fa08e3f60cb9437`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `f18ff499eea6a82c9db50cb52c8da1a295bc0984c0a06176e535c1f5a27caee9`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `a1e8d45aa60be5261be1bb33f79ca5f8048b23a3327cec830f01d71b974c7f28`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `a3a65bd8ff6f0570634bdde7423e3c389c7a497e9ba1e9f7db56a8535b8c8b04`.

The original reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `6155b96802644ae83c1f5a6b79ddf580e77d5b4b4c37f655720095ce5ebbe27b`.

The original reviewer confirmed identical evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `4a06a544141a0b126e7ef45082da727387751495152aeba4b19d1736335ea9f2`.

The original reviewer confirmed identical evidence and the integrated replay of all eight comparisons and both controls, then computed the current fingerprint. The preceding digest was `a0bb99f400eb0bcea63c4bbdae992e524c1eea3ecca612f33c2b4e5983f0b5d9`.

The original reviewer confirmed identical evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `451fb957157aab5d3725825e012b341323e8c0dad91eeee0852798f27d34880a`.

The original reviewer confirmed identical UTF-16 evidence and the integrated replay of eight comparisons and two controls, then computed this digest. The preceding digest was `8e65943a32c5c357a12c7d09ef8b107e2e3b0de976617dcf638c84935077b87d`.

The original reviewer confirmed byte-for-byte identity of the reviewed evidence and reproduced the eight comparison and two control results after integration. The preceding digest was `23ba91f508e55c94ed1fddfb90b2286a7f88483318d2916a8405cd5fb6a80008`.

The original reviewer confirmed identical UTF-16 evidence, checked the integrated replay of eight comparisons and two controls, and computed the current digest. The preceding digest was `b6f9de6553290f89fd1c39f5911923ff2cb47b44e1af82b85210b1a186442142`.

The independent reviewer computed this digest on the integrated checkout. The isolated review digest was `341834a69f3ef7d770346a40c525321eaaf39fc819e13291a7db44ca2a2bb016`.

On 2026-11-26, a reviewer who did not author the model checked the Go 1.27.0 source, Lean theorem and differential harness. The model follows the source priority and validity ranges. Its theorem distinguishes invalid runes, ordinary BMP runes and supplementary scalar values by signed plane and block. The driver reproduces that classifier and compares the complete length including -1. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf16/utf16.go#L55-L66)

Pinned Go and Lean agreed on 65,543 boundary inputs including the entire BMP and 60,000 sampled signed and supplementary runes on darwin/arm64. The sampled cases use seeds 17, 2718 and 65537. U+D800 must return -1. A mutant assigning one word to every BMP value returns one. [Reviewer program](controls/main.go)

```sh
make proof
make diff TARGET=unicode/utf16
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/unicode/utf16/controls/main.go
```

## Independent re-review on 2026-11-28

Reviewed the pinned Go source, Lean model and theorem, differential oracle, and reviewer control. Go and Lean dispatch to one word, two words, or an invalid result. The theorem and driver classify these outcomes by signed plane and surrogate block. The control rejects accepting U+D800 as a one-word encoding.

`make diff TARGET=unicode/utf16` passed on Go 1.27.0 darwin/arm64 with Lean 4.35.0. This declaration agreed on 65,543 boundary cases and 60,000 sampled cases across seeds 17, 2718 and 65537. Its reviewer control matched Go and rejected the stated mutant.

Previous evidence fingerprint `ed794d8d503f7ca1acf7ab20f7cabf546974f413f77d900d2e22fd07a275b943`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent re-review on 2026-12-03

The model and signed quotient theorem cover invalid inputs, BMP scalars and supplementary scalars. The exact replay passed 65,543 boundary inputs including the full BMP and 60,000 sampled runes. The shared control still rejects treating U+D800 as a one-word encoding.

The isolated replay used the integrated Lean 4.35.0 executable and pinned Go 1.27.0 on darwin/arm64. The sampled cases used seeds 17, 2718 and 65537.

## Exact independent replay

The pinned Go and compiled Lean comparison passed 65,543 boundary cases and 20,000 each from seeds 17, 2718 and 65537 on darwin/arm64. The registered reviewer control passed. A temporary Lean mutation that modeled returning one word for invalid values failed the proof. [Comparison](../../../../difftest/unicode/utf16/runelen/check.go) · [Reviewer control](../../../../coverage/packages/unicode/utf16/controls/main.go)
