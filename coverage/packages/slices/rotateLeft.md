# Independent review of `slices.rotateLeft`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/RotateLeft.lean) · [Comparison](../../../difftest/slices/rotate-left/check.go)

Evidence SHA-256: `14c063c17de64512ca539c91cb0ea8cc05f831586b6fe442707d6d9ae6924032`

## Independent review, 2026-11-28

The three reversals respect Go slice bounds in source order, so a count within capacity but past length can leave the initial prefix reversed on panic. The control rejects prevalidation twice and reversing the direction once. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `b57701c053ec3cb11c0ca7fb1da715b32bc5d5b3c095fe4db17074314d29cb44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bd0c715d81b927c9a9cd00de73967abe599359df8cdffae0da709131524bd83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e6e670bac10cee4ad8e7fa6d7b4be0d6604d18f3394d489deeaf4dec0506db3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b64ff3ea819e4f38ad9fb76180fdb1147e15cff597ec05318308e5670165d48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b17e5e7bd0661d43a34b9271fcdebd640f17efc81c0a062a6282b371a684ed7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c63fefbf229b09e9bbffb52142ffa6b3ee5fc3f5f80ae38449cd9094f2f20a0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6be94d214ed2b2641c4611f837039b2cf6a53b777a79168becc5c5095021440e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b23aeaaf478dc8b5525da6c9a2394b83ebe16f0d8cd7878cbbf7e710289034c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7ea0437a2a35fa44dc96ce5a627a8a07ee73faa5f22d58ad334f5d1d72c0d1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e01b317ff3f3a425325ae3a509c7216d9afaad5a322e850bdac47fb2883caaf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01348de643f5b1843df5601faeb4df75def911088313f3cee9004a5cf12459c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3b3e05c1955a0ad71c492a216baa260946a1ef271c554789629d8bd5143d884`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `609b4fd9c9fdcc2831bd91f99d05d5ca9cbc405f56142276d1eeefca6d323aee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b914c2ad8d51abee5d790468bdc5f48fca66ef9565d0e57f155ee899f82c93ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb42e079efc0a8f0dc2ce57dea19e4b6d9b1a43a97623788e36f57580b1f18c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2df44693008004da3259845e38dadbed33e5131e5d9f1b33c30d74c64830d44b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `446110ba164ee5363b726b16a0ed680f8549df4a552ab2293c1f77d3d61f8195`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ea3a1a8b99983395ed7100c301aa647fc634893d10f0acb4b1edba85cc429aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93bf480a492fd0bbf3e87b29a7603bdb68a0055862e80408d994bd20263ef4ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fe01183ae62410548d1f80f758d49196b746f208780ed06011b7a498c7085e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bfbccf6e5af41812864fdd9a6f2e71cd8e175d58a7b5ddd7ceb7503d3072ddd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44c1014b12a96df0ca5f836ab4532b95eaed06c05a0597da3c77a24a91d90e7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a26141dcc2e4f1d6efad84561708baa2e5bb13a1aa8907c721f2c711fce39e85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34c979d00027691df8df420d9f1200e93e1859a947570fb6edf3b401b29c5418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14b69516a54e7faf538078a3f1a28a8f2e9840d547a017484ab1fffd0ce4bc91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d84e8e046c6068dd3bf1606b76862843e45baf24b39027b6297793837853ff0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `213ad72688e2081f1a472e836c36a709fb7ec3356baadb4144c52e899f8f7509`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb76e4d23d67e26ee943a463d019d13674d65fdb379bf7908596916830324931`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c80418b8ff7eff5b0cd89a9ab34c25517e4324cca786fd2d9f85bf762e476e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a490c06e93a9179b493fcb0a8a612d9d7dadee3a7dea3970ff3c5bbbf4982d1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc0bc66e91aae5c5a1bcfca95d18a0d0700f672b1a0dfa67298a04bb7469ffd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38d5d7b8f8e6791e8fedd96c78eb29132f860aa2366964798af6083720c5313d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `648f00b659eadb4997181605fb42d31aeb391d3251e19dcf6845ca8f969ec021`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec209c576adf375e8b986e1ac7abee06d632b56d761f37c762b51c6d838a931f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93032f1224349dd85b6977200f63d50e2991fba37b0972718ba444712b7cf75d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df0a86117a33712026aa0b0f15a05f98d0860fa418967c8202e8449b07195a36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e82d4f50c2cca09a271e194dad06861974db363f07986dddd977abf36b0a7e89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2db4f75090571d218b0d6711924765d21a3acdbe281a695a572a160ec92b2c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76f3640ab8e999d5e2d6c80d85c7028e5e142cd15f7e8052b84259b528c2b687`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f282171590115f113cfc0ef0a7f6be882625f6d9559f6f47ecd351cceca12ba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebae01d43011c2f013b54c12e7fbdaf65eceb7fd9db8c457048a20be4d3e8fbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52626e6872ceeefb3e0f36cccdbdd96d92cf10818c34595713cfcdae9b80be58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9ed7ce136dd241bfedf1796bdbe3bbaa412ee502c26393eae5d3faa7c9d8776`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf7ab5486ffabb48fa4505f3e7c13a9a8e7f3f90f037dfe9576161b41997a57e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe8f78abc0af4eeb12bfc71d29742ddd18a562e7eec3ca60aa4677619af16e02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7422498b9303df35244cd29085eab52164d5a959687d6e88ca27678a4d469461`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a38704df400d402539ef43e9e369240995e0b761e27119911ad21dce93e0c004`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `867d83ff9b2a244d01f46edce0ff9ba923abea5a7ca2e31de90135687237d121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e6fd8d6bc9591a68ad461db8600a5a6d19791329bff39c4c36727730209417e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acc4a5e98adafca78dab905113732bddd6330db44c3192edc24436d513d7ab21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `927fe6e47d1099fb875739987b04d034f6912337f3fc9ce6e6a8440122534d0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2fa86b42ac0f3f6b4ac25d2cb79fee0a4f9684621460ff5cb9d238d122679a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd57487f909e1651e3dd1cf89120e245d555dca297903a638e48c319f2d50201`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c18997449ca2fa95afbc696685599d13c905d3a3c46acbd856d8f947d22eae6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57c0e1250b903dcdc5e2b734304a64e51a87eff62816bbc02bf75ca6a9608674`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8646bbfeda9c730cc3c6ddfc964ccd629d61af42fbd6e4078bb85a3b6f22d8fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acea0ecfd368dfc40d5845be98cebf47c823f74c270a9438a36e83840ac61e93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d99366976a1d8d2a6df98e73b0ccf80bfa2a3878e036ffb151835fe18edfcf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89b68b6c8527ac4fc731f672939b00763d82c01568d6e2fdd138fb3db880e140`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `794af18eee087ea6bf5e3132109988cba9fb265046133d42620fdff46df63478`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec9f3adb3078831ba0b90de1ddf625afef89669ea01decc2f02b9e6b377d3d06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4637e89842bfc6cfb5af7857cb48ebdcf4e41f7a7df39c4c63d3133d0e52ffd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c53b1c640e426775f531e028b826667326d73cf609305359b581f49d9cda7e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e3d5671e6525c8ac496b1a26eff53fa575fb21bdc5d4e13ee07ed1e38e3325b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d6c2a60c7e333c8359afb728091fea83d8e7d5c28383db8e8fd44f8cf25d048`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2212003d2a05e13742eff3d662b2c740a043efb45dce7265cc315d59d9064f19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `689affb1fa62043269c284e0b1e40a322bd27d72da2b32773bc53df01017b2cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb658ee8625d8822829eca8bcda54d27ffac5b8bddb6d892a0ff9b5f09bb5131`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f568f6b9e543dc820f456b1ee00f51b2f3bfec06687f4b139d838a2b5734b7b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b61926f65f85f1ce65fc17e990b15e2789baebc5146987ed655e88b487e9ce48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f90a287a6dc00714396f053467257fdafde405af7dcc4bd5abc33203fded4b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `114367b7daebee1bb3d2f35c36f867783db5fe6d15527e723ff86108b743c81f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `834a40030fc3841e028dec89e1e18e2a446cc789d0136bb58f4a30466ce59ccb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8913de1cdec4079c74ac3f5b9ff313155443da24b0c8aa94e4222a708d801c10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e0b513cda791fc3d6ae1c2bce016448b3d710b58bc107c4662c0a2e2d008d8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `550c5aec313b5effaded4ff915327a5e2e214beb155644e5483178cf72ed2fec`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2cff91ecf63f4a9ac54998bc04944ed73833f881857f21e0c18fd9ac03a13b9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4fbe05b65c194fe100cafd9ebd08cd56aa50aebf92eb88fb8fd94876e4fae5d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e4b275e34a08b62d4ca4d632dfd844af2fc09437b797f0f980957ad154a9bb45`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6cbcd425afc2fd4e66cd3dc03075abccf18bbbbdd3832223a4181ddb8e51f73`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `750ff1d528b45564385993934bf729f58853f7f610f481e0a1a8fbc5941a0023`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `911aa8f70f6df3fb58f40a8f925eeae3afe10d54224c2151c97245d976dd636d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `531bcd17c42fe0e28dfc6603a1042dbfb7e4d0945f32db6d2f404bbd32de24a2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b09e8dc917301785acd00b4bac21f930e8b8a856a7a09595bd58c6e3245ea4e0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9845e1a0c6790f00c919190abf7927677d9d434e8fe1e42b767af35333eb61f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `631bedcb33de16b4330907b797a563d79c33566a2fd274341f076a0641c59694`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94c40d3bb7ecc54d22c75e4f2b63e6f8ce796d16c947f96194fa9f97e6a1ae8b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `877c45f7ba3e2f6647b2e0e19db904799ea3309d6ecb946c135541741bbbac85`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b187dce94db399c79229d1941932f5b1ab2e14f530613f7a57c2ed21e4000598`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `348718e5dd75773d4c522370b73a0050459055bf0214357112b7c07bdc0c8c37`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e3c95d453e5829c5d850f8207e91f4200d6a7ecaa22213ad7e8c94b2326b445`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18665f3523bc808539e0bcc91aa20ac25934ddbdb8b33956f064ff020c1a8d61`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `917571b368d7d382d43b1b696d79557bf158eb03e8da93ddeeccce891eb18cf0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e49f41ae07899d433ba44b8f5d117f294776a5d4e963119edb8dfe1f104ee70`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1742e41bd69f906017e4e1caba490f5bd43c7061d2eb3cdf9a2a4e7aa849edd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `65c2c354c08ae66f0ad6cb51af93bf6db93f68498e3625ebbc565b79cabadabb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57ce309da4c44b04ff73b7abbc900d17271114ec70eb7e169a0be93ac62b1502`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46c966d858af16d30616e5ddcb871fbe6811ff9f7599ef2785313537d0d19e1f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6452cc4c1e595c689e46aadf27d70964877e8a18f76ccf4334e9d46c4b62f0d9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02e837ad136a16695d54d9731908ab82b145d82c2f93be917c17ebe60cfb6c2c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6de192fde74c2c9b1fb0c1b14ab1599a3fd3ad6a27f7a4daf92123ad621336ce`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1476a8937eb6178ad1f20d8571200bb98d0be3e1d67b8814f031ec844eac5ae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e549b996e1c43059d75aba0ac4e20ae84bb270a143191017499f46e314892bf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec18ce7a726868096f2ccf537e93bccd486608a38bfa4e8e248ff7e138f1f5ba`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `01665d899ef3e1b8b2e41b67d509216e46e0234f6764ce178ca2421aaf00de96`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `730b519055693cea83848c06087a874b50160c695bf3d6b1f01d42467ac04e33`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9322c67bddb4a30d808ba1789a891def76fc950678a453735dd459de91764f0a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37f65cd7c1bcd46cf7f5b71b939fa66923f65c202974689060ec9cb0a68787bb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70a5e124ad3bd2c30b731033d360ad7532dcf91247e397263a71d7f45655d494`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b87635d9eee8297c042881e5c04b1ac4a3bbc05aa0ce8d6cc9b53f55e62178c0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e3bbfbdc32e3b61faf7e13396aa9b2a484af5a1dac458e1a8c8dd5683601428`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cddac86c4039c9012875f9dfa60f60e990f943292de1fe9c21efad54a60af5f5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f55ae1dfd187e1e56383f8db6e35ffee2fd026e6190825b3d9769edde3aebb16`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d805c5ef82aac9a022f2cbadce8498f46aeb1a4b180251d82bd61ebcbcf19a23`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f40e8fe909391503c048f5638615586f697a092a25e4632b457384b908213c33`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a3cfdd3340492cd7d483750f549a0175539d8214b49054e63ae8b35e4646426`.

The source reverses the prefix, reverses the remaining visible cells, and reverses the entire visible view. A two-index slice ending at the rotation count may extend through capacity. If the count exceeds the visible length but fits capacity, the first reversal succeeds and the second slice expression panics. A negative count or a count beyond capacity fails before any reversal. Lean proves the exact visible rotation and preservation of spare cells on success, and the full state after either panic. Runtime panic diagnostic text is outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/slices/slices.go#L443-L449) · [Lean model](../../../lean/GoLean/Slices/RotateLeft.lean)

Go 1.27.0 and Lean agreed on 19 boundaries and 60,000 named integer slice cases on darwin/arm64, using seeds 17, 2718 and 65537. The comparison calls the private helper through a test-only bridge and checks all capacity cells, external guard cells, and the recovered bounds panic class. Its oracle rotates by modular indexing and reconstructs the partially reversed backing on the second bounds failure. [Differential comparison](../../../difftest/slices/rotate-left/check.go)

Go passed all six independent fixtures. Prevalidating against the visible length failed both partial-mutation fixtures, including a zero-length view with spare capacity. Rotating right failed the asymmetric success fixture. [Reviewer control](../../../difftest/slices/rotate-left/control/main.go) · [Reviewer fixtures](../../../difftest/slices/rotate-left/control/testdata/review_test.go)

```sh
make verify TARGET=slices
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/slices/rotate-left/control/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
