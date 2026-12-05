# Independent review of `math.RoundToEven`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/RoundToEven.lean) · [Comparison](../../../difftest/math/round-to-even/check.go)

Evidence SHA-256: `2a9db1470f098cacb97994520daa058cc69a9f51777096638cb358e9a14ae58f`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4f52972ad3aac53146b456b102b23d19a9048ffa63171300add46588c865243a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4966a5a653bbd1b1109b07af0981d19dfbd478308141781f2b513ef64aabb62c`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a8637f1c03b9b7a4c44230868ad621e677210d67859e74fa66eea1331e99791d`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cb5bf30a7c5978e846a80723c6b1c85c68e0700edff3624b1dff04bfe609b76d`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `165099d2d522140f22bb80a904a04e7b1498725f7ca3bb67ab29baf1b1b72d88`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d57665b968c2bf3fd5fabd92bf114357b4258d022db51db431013734de41c1f9`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `5d4c0aca83bfa47d48019cb6499cee5c771bf587b0ee8cdb0a2dff1762b62b19`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `6e457d7766a0d6e65b807589cb4304154f4014be58e49b728bdf2fd4223ba58a`.

I independently replayed 1,086 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The comparison also passed with compiler intrinsics disabled. The registered control passed. The reviewed source files match the integrated files. Previous digest `ebe3f7ebd2aa6fddbe639720ad87ea862d6fe36deccddacdd3b4520ab110793c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d11ddd648fcb35598aa42190b42a8c22234b042dd2a47868e63db183878bff1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fd904d9de83548de1b728adad6e81978fe82e2ddb4954859e11c9c724ff3fdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `274699182d12700f89a3d67c9fc21f0e969c569006457e904edcdd96d7130619`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `338baecd235e34e44fffcceb63cf0bb21e084b6f5fb4df363524911a17c3d2a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b7efab84ac176c0497ae867032b1c0d42b8a0cd860730c48c62fa42eb9716e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `597bd0d6532ff29d51f07f07129bf1ae0a77ac10a6f3873c50e5b723981a7863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35ad7e2493afbcc41caf6e09aaaec1fb5d367c70c5fd60ad0f20de4dfe2f8e95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1676b2b4377c9ceb4b20e325b6bfcaa83507306416d3ff17cd37ff67f1fa6b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39cca30e423119c95b061ddc0627e5b8f4e0ce110f82bcb7cd7a4eb7b27bc75c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f1a3b675011c7c37f520ee5d893a528a031cbaabaeded573fd8c627a4c384e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32e93ff75297f14bae83318c38408a7af2a66098590086e09d29ea1ff27af36a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4ad9229754366c516fe24fec2d9f9c1b414fe912434b2c49938789354d603d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d08527749f4c66aae76a376caa6d3d4d4709485b2037886dacc067b8e682823f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ea93f25da4e57cb267feb570351d11e82141f0bfe8b20913bc76f06f2ef0829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bdce6e8c059d899a94ec91a4d085dbe1898d113b28ab2977c8e428a99262e50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `392a38eab22208b282e638cd5937cc21132ca60f2a92e85cc8474702ada446e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `790a13f52c4318b91a71e869e01a40e8cc19cfa0031f1fda76e5f9ce7075d3bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80111d6d1e712a851aa9ecbd9df4a046a1dfd4acee1ba8b0a337e91d17fb7f65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28eaca1751f675c79666493d096dbb066e807b4934eb1907b0b477a7c4b4df52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bae218b2ec018128248b3fbbf2eb164f0e7af4e81bfb9e293828737c8c36b4b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3507e6c990306f5917c053b5285805d7cb970c1e514eb1b867db5cc6ff1cfa3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50f9604ad7711776fe51b6efbed432753b11238b4887b446828e3cff8ba2c971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0846013e4c17221ca02d0ed28411c9e2b029cbe27cf3c9b74e60223ea2ab456b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65256e30c3eb24631b9b4efa8fd55c699ee0d23413985b097cf4c8b496dce1ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `223756143d9cd0d56f95de5d6fc8f0076bca080a7b9cdfc78ae580c1bac228f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ed56efac8ad639da4c2d6d5bcbbf3adcbbc02788b7e00132da8b458b3d47086`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0ca712a5f90ba41cb2021d8504c76f2b7d5862281fd2ae96e4bb9fe6f36148e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29479c1176fdb24892444527b73d4e2937148991d0a1efd68ae7c8ce67302fde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2637a3ab4b9d6d6cd3c23b8f12a8c17efacfa6e268e69e1a1f0056747dbd4bfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `752197c7f9b11887ae9334378a2f2abbfa70cdce9a45090a0c1b8f096ad878d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee5a86595fb59416d63a4432988be9d460fadec6460a6586a4255361dd99973d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4fa3c90fcec1da70261a612457632d03449e3a42c9d47aa2e28184c6d58003f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3487452f0aa56e87cb1476aa0647b92deca94bd9c518900a723b7255b95166c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68ded34eec8d2433b29d8ad8eea2983ee27c0f0c3f6a292b876f38838723242a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a32afbdfc4d7b0d26138e6b3ceb4cf86d1a54988745bf17ba6cd2ae562f6d4ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `521291cb523d33d9d00ea41dae473f0387264c5a101ec07b5f068c66a68e20e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dee022b6e2773568ff1467b3fb990cc5dd701d425accbffffcc93f43dca552c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d134d2bf5aaf558ec21ac7c66a335f9f21a803ff09fda013ab40a82aa28bb3d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `542f56b2173155b61e722c3ffd25a01656931ae548807e1d965ce512ca436c70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fabad0ccd681fc2e681616017ca7bdaf4e42835c0cb6dc52a02a7eea1f2e631d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dba5f0fce0dc8b146b4fd48ff1aec141bbcebc94d57c29a7535c1bc9fe440fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca253cb1f3e8baafc48085eff6941550e1e2ea14ba15f985d6fa2dce3124d2e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9d28665ac2dee7a868c79b8d3ca3322483781f7513228e4389ded62dcd98c91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b064bb04a8e8ab247d69564726d33a688d1c4d187adbcff726c817cf8f67b861`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7443dfd6aa9345d7324e1129224483c665f0618b0c8b9387edb1710b48b02a45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f1667539ba4d752b635779a59f3db354be28ca3cc3ca3c9f638cca85cd81623`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ffdd4b4dcba186cfe753b9690e987b428300486954a0c5d87f4611cb8da6a75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e588dd2b128cc93b3381a80316b5b17c422ed72d6aaa6d793e66c2a111fb3c6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14c9c4bbd9943e6f3d7cfad0e6ac8df84a69c916f197398958469c3f9bed80ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1330111d1f784244417e98a6cdab83afc1c346109929bb47861f9660cdd71832`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f39d6bc5f7ef3985d3b001b2bd42eb1a5b56393fd7e36d6d7d67690b858ff620`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6e35716d08a67a9bc2bceaa696f63389bf17f31954ca3d76529956a257bafc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d1e3fadfd8a5adaeede4f823290510c840bb0dd71eb8ec16a164d3ee788bc18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a255127056a290ba5bb567741200540adea5a107fd668efa67b35da14e258286`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54b58879a0430a5e6e86688f11632908fed4d22f673ab6440543454ebac87b3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a01a4e9bf7614d049a8afef2d7635a9e262bdd588be8128610a99e871a8ab62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35ede533477a6580b0bcbfdea6531ac174499ea47e83e67335a8386a436ab8bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f6084bfc8eba0fe4452a0785c58817041c813ec151573888c433f7e6cb01fc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30ebe8aae746841e22c622b09c714cd10600912238ee2fa45ce9b72bf7b0d080`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a7bd5d6ffc4287965c60be749f8f96727efe558d49e3a4e0b1be9fff20abf99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66fb348ad14c60b5513b5ab44161b4388edbb592bce16ade3ef5f396a97e2b26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `935634736ff5db26b256c3c48c131e2d9b88fd8745c64fff12dd659f0adb1de9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e0eac852e7952832f83d324ef564cb30688b18106ffedaa60fba56ec696d5a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d22a698876b098b62d0c9cd994125309538ccbeda2a10d22e80d2606ebb6649c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eabd66ec30458a783202770cbaf1ecec68652816a0dd1c03040c789ce8f9a037`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5b9b589da86677b22d9e4e1c7a042e67b12bdb0feb11e6276dbf78df7755fd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a79dc5ac65dfddc27f4fe818e01813b43c1bd513befc8f9c8f38d6a2d8958357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c06cd250ddcaaa5749824971a30f54d93b6d8cd19bd2bb124e31ba9d6583870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18dbe4edffd9d1e5d39e30b22e1580d8599233230c5e5ffbf17e8b16961db48b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e4c362a52992f54ca6fb2a6ddded9e1f6f43cb2f75fefa9ff80e773481ef7ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a754a7d6337e16afae8dc8cd38902871405e8fd1c6824d60ba15de8406ceea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2a2469d764d67c6b9304535eb6490b53bd3a9308f9362b069629166743266bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `072cfcc1b3a14638152b5ad2da3d435a149b068f996c6155e4492752d04e79d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5204be8aadea15512428f3740a86771a33cd84e7108a576a89530aa3099de21a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1130d3c53508bbc05dce81f640cf2ad0054644fa954d62da8cdf2a1552a38d4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d81dc8ae0bf73e5540d70255cd35c7ecfdc7e964d345d9a4497e338bbebcc2fc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d70d1fb4801c88b10612b51d1fa01143c0935c60d4ab5347c89c657e47c747e3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c552c298a864a0b7a4164c442fab233e5f00402e436d7e2af9aed89a3885be1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d253c4bdc4df30f45b298427fa0ccc23d72addaf995ce9c00e21859e8f87de10`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `328372d5c0692c66a44a08042ae4098dfae78e9720241df43478fcc8d26301f0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b33b81987cce4c1b63d233360a867f13bfb1e4efae82978d74e2f5e6291a830d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2359d722ee4e067870b7e715f7ccbac7d3e44ad001111447348f1d55dc89087`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02efaee6c4ae41644f263275ac69698e5958326d207f5ce5d2356326eee6176b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ff8426c3c59a9c18649c112e0ea1650d4ff16cd9f2e8031b2445c9c3bdff031`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da0866d0bfe02ad0c97255f9e37cdc6d3d999411b64cc0675b17355e586199c3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b2f3923110dfd5a582ffe985ec0102cf670b5a664aa97eeadb4cca99348f056`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f62eb70f42c1c395c5c3832243b3b9fcacae2458552466f8b3a0871bdfcbf63`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6aa78333c86ef9e27427b43631d5c82a964d024972effbc4bbba4f6ec6afaccc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc112314a2e76851793443dd59454165d6bcc3d9e14fc271834a7c14927b3cae`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7363b0987a327d7111c2b9fffe33253f7bc734248e0e258d0b620e6027c0bacf`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f338f1bd85c0d468e9b95a17a9af6a7424a77e6d19c1cba4187940bb89cbcf1b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93e95dc8b6e894b34810b2f53c31e4ef875cb365458c4bb5d4c7e4d77e5d2500`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d3003d0b171fe26dd8fad20307800940977ba2a0acfac7d804045da14faf022`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ceab355b1b09fcc32ce45c5ae9280427aa1cfb6a5fb0b7871de2543b1cc9b2c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c44a9643f219346a1443d44835a64834b3cb3f721e0954844028df7c836ed30e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4749ce75d18581ff5f783aa66feac98b7d180d37cf57be4fc58c721c682fc994`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06b84b87767f1b76c9c9cb3ce040b0ff4b1b042ff020cd7fc2cc7441a686aa8d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6485158a6d476c2c5e7b97ea93217501be2753fd8a214f8999eb12c5a7802288`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `086da8e78ab9feea2ffed727244a37ead548edf79a7b5a74e68bafe5ac0114cc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `868ba237e8fcd29fd53993ff6523029bacb6a5352f4c6889ab5cde08a9904668`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f1923c411b8bc9eea56ed10a2b4cc34e256d3826176823c4ee74a8e1a26db70`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc00ef60eda52258f6610cbfac713bc6abd541b54298c8617fd9193e1255056d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79b8dd1a2de60f61ede23ffb5d1f025f1e0f43f63d2bbb450dd6d7494880bbe0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `14fbfb7375148bca0e93328e1dba07e4f0766eb4f644b8c3fb65fb6a449bbf59`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cac400d2d8c98282bf362b97ce428bab4e4d79625ffcc7f3cabbdd6b339206c8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1ded0797d1c7bac4deaef7c915deccaeb6742c5557d41adc9cb0fbdbf62b3a9a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3adef3de32f440a3b782403982a0419fd638416a3f3082ebb423ea8b29595612`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c2a079ba83c543c9aa09e7a522b697eec070327b6ba3e79ed9ab36b1f60c443a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8ad4636238a8c4576690999450ccd2c68889a40745e95068cbf34a916f71e130`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `09eb3c2652ed64398b75220ee68162cde02dbaa541a0847fb376f010c9991033`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `47aea2be3755c8a8a67cb194f835776b2d8290a6146da1394e8b01509cb2ceae`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `46a8e21d9d90d71fd3c02052d177f64ed77836011162cee35e2b49b0d0dfe6ed`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `115577969bf097fd424c7f1d593aac5e400eac51d27834e62bf85078e1ea9f24`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `523a3161d2c2da7873f008ba5d9fff6769328e84de375cb3cd62e7a19429b537`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c3e8845c9b1fb06993131a62742cf50d5db27f76aefc26f716e9d5c4430fa146`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1d6492cf8998ab3e77abab32471387d4b0638acb847fce243d8834887c046bb4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e0b9a46ee2eb0bb214c61abc594566fcbabfbca10446f6d4d58d677eff464a8b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5139f66b9a35317faa2871120ccd75b6b821d62497f14d7c8964b5e93c98ecf8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1a72f41f529abd17f72877ff03c6fa2a7b949bc05425f28b88b01e3a485d4e2e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8d4c026ab86869112be8a908b806f71444bbb56aa7d32c05158ffa6e5f8b896f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `fb0bca4ca29bf46d190d49b7e5e9f354537e55141798264711ed268e88f140eb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a875c0606156f6ec48f69c5ede2213a93871e74d8721d74bc8ce6990e46d54d8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d5861ac9284f874eae6ac1f5fa843558fcfa2c5a98797ce1467cbf32b45b24b6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7b2be4c055bfa100ebf6243c994dbcba0c5f8b675ff12652d7e613c2fb965216`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `834661dc4e78e7837ce63bfc30822dda31863993c8101115ff2f237fffe7c2fd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cbbfbe3008bcd7308ac0baa0e8a95a6a68c56f26262f83850f3c47146beb6600`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5ea5fbb286af8b3af3f9cc8857e2d9a7b6d806071c65285dee5c814c4ec3e9b0`.

I checked Go 1.27.0's generic `math.RoundToEven` in `src/math/floor.go` against `roundToEvenWord` and `roundToEvenWord_spec`. Below magnitude one, the source keeps the sign and produces signed one only above the midpoint. For biased exponents 1023 through 1074, the bias is half a quantum minus one when the truncated integer is even, and half a quantum when it is odd. At exponent 1023 the low bit of the exponent encodes the odd truncated magnitude one. At larger fractional exponents the sign, exponent, and implicit leading one contribute even multiples of the quantum, leaving parity to the stored significand. The proof checks that adding the bias stays within 64 bits. For exponents 1075 and above, Go's unsigned shift counts clear both the bias and the mask, so the generic path preserves the input word.

I replayed `go run difftest/math/round-to-even/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math=-d=ssa/intrinsics/off` preceding the Go filename. Both passed 1,086 boundaries and 20,000 generated inputs each for seeds 17, 2718 and 65537. The driver compares a numeric truncation-and-parity oracle with the theorem's quotient-and-residue formula. It compares exact words for finite values and infinities and classification for NaNs. Native NaN sign and payload are outside the comparison.

I ran `go run coverage/packages/math/controls/RoundToEven/main.go` with both compiler profiles. Each passed 12 exact-word cases and two NaN classifications. A ties-away mutant failed four exact-word cases, at ±0.5 and ±2.5. A ties-toward-zero mutant failed three exact-word cases, at ±1.5 and the last half-integer below 2^52.
