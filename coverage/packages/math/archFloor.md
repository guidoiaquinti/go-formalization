# Independent review of `math.archFloor`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/ArchFloor.lean) · [Comparison](../../../difftest/math/arch-floor/check.go)

Evidence SHA-256: `8e793f497dc033c01af76e2970b3be6193d4f54b0bf0c50e814b24f6a6201e82`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6a46f011933d873d6ca4786bf17e6fba86eac1479afb79f4c2ee6ca9ba078785`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `23cc9246c436ad509d180f0182aed13e5c736041d0d248ab795b96b755a8577b`.

I independently replayed 94 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `efb1b94049a5762c8b8deef346b668ccf0420e4cd718f3247a6d71e8188b62cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f92b1a42026ed141cf4605e71371fb1574c612754167e4a86803b38774d00a20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93f2881e61da236ae55e1d150b891ca85d567849a466427fee325175067594a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `108c8475b63bf2e10ce8e936ecef9e49e4f96fa1687eef2c40ad7f3c07913770`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df39d6a9ce1bd37767d8dd627aa35b42e75663ef12182ff36e20ec26497ae764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c7df92e71a0fbec90018bfe32e69f6e4c98ecbea29755d773596fa92915c4c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22f6fc5ea5ad311f4182226d2a2dd389fb45d5832a742035820b576bc31206c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4472bd01adcf4c71b81f981d027ea2ef2916430c2baa59486bdb088cbaa8371c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4df6113e3d8f12edb31277b4e1bca17e88bfc30b25efc0e629e985b7151d3bad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b4dffa74a83cefbf95e783d01ab57c765b520297e1819b5dea6dea91c682583`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72b506478650a4342f4ec13cde1d891654edbafa772cb8b611d7499fd2ff465b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93224174241770de84d7cd1569a1655d3e7755f404266fa146dda7213d7b68f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc2be13862bc01299b487918f1b5371c1030326b204f53cc5d9e346742e0d225`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c55d8cf21ef99bd7f85f53172bff68a46d4f79c8e326844312ab6303f1a0fd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aec8d58fbfe6d14568c1cdf12df22acd53f53a2fe851195eb3375ba788d444a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7dd0313ff1838fbefe945a012ac44fb574fad2565d2b33b1a4ed045ff834518`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d416f8e1f75c20d4c249f825c1831fbf6007b19370e78ef8496205aa376e9982`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70b785ad6091c11ece04ea8aef4f2cce49f56f59152efe14c4f107d17865a9a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c49d9395ba590374ee849458c2a083ee0c2908fdd8814fa624bc1128cc743686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c6f59c82b21ef078bff6fa450bc0c37fccd008559660c36fd3c1f806e3acb41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a97504b327b291369ca4f3d94b0c0edcafd645c3b7a600083feb5a1bb88abd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4ac0f669284a88fc34c560ae518275e779a104aeb1f58e6e10770a5203ad0ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c536c8ce3f464ee5effeb6fbc00435537543f5f5388a0c829b5d791ea3c1b10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8dd608c89ead85fb0a5b6b58063eecc121258f22a4557153253388a627df12a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34f8e72895c43104f8fa1b04180430378433a92317ce07ebe93ec85a955232d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1884d73d711597a12a2eae8773c8402c333a665a5b11b82bec8cd464e2ec0de2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9856e51047b67abcb8ad71fe054b96bfdd4ad38bdbc3c4e74beec3f6a5a07cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f450862bd83a37aa68ccf8d3b5c50e2609941a0714904b6ebdab2fc232709be7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3017d0f23274eb8d4a135a5779877c2dd793853fa5aaf685b74f3f1bb5dbf67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dad94d09b1073e2c8a4293c847c79453f4cd11c7332ac6325e0ebebde70a29ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c3e4fe9d0b722201fd0ba662dcf4c744ae23121c0ff53fe54c78db207bcb0e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a34a943391ef40a51dfbc39cdee137b039e6946c33c37d45e2e592daf018c4c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98b7bee3c06d66d572921987c175015044d097b4acbcaa2e221886d75d41c7e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe00b3a74300ab6e5f477e46fda2cbc4e0d863971ea6f5e1459216578b8010f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db4701e4fd90be57562cbf56ab38ce9e9155bf9697a4e881aab77846a1f2554a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c6daa49346089a1b8e5bfb56347f5f6975d84e6de20c4c0ed80b0c521b11f92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f44fbff7ca490ad797ae6c1903b1d37d23efd6ccf0581bf4485c84f8cd1bec3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a405a0a4fde720994a8ed3a007f470fa6466254fab99d9ef0ada81ed12bd7fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6be12cba36618a744c9f49b8df872125036e4b2e14c00eec46e47abe4f16ee5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `622d46f63b6b44677c64dd4459de6d483636e0c9951dfd2278fc06ca50430ff4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3354f4a433455d323e23e548315e42ed16ca1a754050df7d5d1164c290eaf03e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ece650fa945fdebd7ce7de1b11f9b6815bec3025ded32cbe60987527c03f671a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a00a17c1c9d5332611a3247636e00b0a5b280f5d7883bb8398c1759bd3c13077`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ee37a2ffbe44997790a724a569fad654f7ba2a6bfb7ac3a9c2fd9744fe64662`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9ce7082b2e563e2fe7aededd83ebb5a337a79b47c97f34b3fb1f7ce38afb823`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31f984dfb0ecded40969df8bdd9b14417893df16d4bc1375d4bd8797d5c8b050`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82e8e335bc5104041f86c9c0cc153caeed8fa0afeea5947163be25b6b607bfcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbd3a1924553c97e975f40fe987516868bd5bd06df23155ae46c5c40fc5133b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95100b416c04507899d7bc2a7c79186a4bc98b2a5a7b254c3f74fb0faf2411b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7874c32fe3e5da1e67027f06e9f8d63c365846619f8a0eb25945f1f433dcb22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a6c7b4dc0cd8a3e86e6cb5edf22aee0b5751b9e3bc423556b81b13e9c9b5a3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ba8e58091a202a2ce099519552738e7afa89b2387e99f3e5d4b2417c15da513`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dedd4a9bdfee6f49b03ab7f4074bc77b072bd7867ecf0a2f73ae9e7d7bf55f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdde2303993ef325451c7882233226eabb23a4f965e6d3a7ef2a898e4fa9391f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bcef7126dede9998638f634299570c1e33a0303cdd0228aad79dc5daa5123ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f1d5e29be5a73c33eb9bd6a749e160c06302494ee61c8ae1e55240fabd09fd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb6d0c7b5613171ea0fb00f78865226694d69705f3289b6f65cbee0def100255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c128f6b8aa6a3b7ac1bd068c34cb46608974977352029d8226ba99ec4dad8c2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d5341f76279658aaac6ae68c348ea1a29614224664539654aae79e39bcb0515`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44b7b56e2b0c4d4f3cec2afab2d83e6feeaa22125fa41b40343901c00c385c0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51338309bd11992cb25617f6dd151ecbf643a31c632344ffef0720402ee58921`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `119ea70b392bc412f78e80427a0af29cd710eb53771abb5c3e8eb08e9f40c6cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e26239652bd7806f7f65c6be3edf6dbd9e49fac5871ace5ce296e13bc2acf66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3ff4eac6ecbd30d58971eaa926d457eb9e058d98692eb3503ecee59c04718f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2226f44eff9999787a1ce3fa1583cc791dd377b89a7a00eda336055df65957a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7247c1516449f59882166b02487e6d9a2744b1dbb39e3c8db0ae955f257beb04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8257253ba1ec29245b4f492a4010426b2f0ed96a1576d44830692fc3c17e1b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `826f2e2965c8eaad7392bb532256595cbeb0b94d0b7421cfe96a4f0b963f8c2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f1febc14cd916c670a1b45c54662c3523ddb6962599066144fbea2813f85447`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17505d6a9688fe6fae3c20c2ff48e766225845d7c836322d8b17f575f06bb189`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5704a7ec4671574bc33d5dbee51cfb67ea76a6554cd080b88cd15f73534fd424`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef4b9cd064df76c69f65d705bf438320e24aa6d0afeca0b62f6e0627fc3fb9fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bf6ccaaf9e162a9a85abcb96e18a91c8f40109d02fa40b43d2a4aec380bfdfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d350408a51b5e8f82db48e6f737947ab75a73037899ec19d895a75b72c38260a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5263b0e4ea591a439fd1de6ee00c57bbdb34a47a9dc389ac3a26c8f5a99fa806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56c65e03a70340b1c555c4dca0934cf9d1b47304e64c5a4b4aed5b34e0465b0f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09eccdff7e733a188aed93d08448f59b7d28b4a732c8a084ae3d81c2b96afa79`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9fbb2ee7592db961d218599875f8762789ed15fccc2cf775e57ba360ba4d86e2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4790810c2b4914ed47d6abb9428245d66412fc4d10f8a9f4f27be58a9c30a8b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d2f2ba0def1c979a653c918f55ef4ca70b339dfcd37f317ed19daddc96caf03`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dbf8bebafff05eccedaa51be1b31258a9add7cbba6e72d682fa32668fbcf74fc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f3bda49807d289962a210e558990e08e067a074c098b3c37d62e60f435617eaa`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a3bc6a01469870678a4b869ec7c92fd6910dba20a7a8adb2e80c11dd395bcdeb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8a7d0784d1672f7bf16d35433b540fa60a44baeb0f61ece6809dfa21f34ffcc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9eef9d08f1338e5cc65994517e7c715451546bb675f1baeac916cde115c95b6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c97f180792024095291876bf257e1c192603facebdf7237a3290258429bdc9d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c50b79ebc35adf2d7d91bf2d28e24a4e1841097b9e9c672847c6fdaa025e55da`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1dabfd38f1fb23350b19a708cc0c1d3a870710797327976fd9f3801bc3eca2d6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `423980af20161f0e3b7a30aecebdce3c680683742363064a09aca81059bd10c6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `968c32a1fe616de9fb9c1f8f56ddf08a847d747bdde2aef3ff67dcd93525b9fa`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45a913f389cb970c524621020b0d1141660c5f1d88a23afc928c42b543d24411`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b2ce63ba33202317175e2d2f0345ec11421eec75c9327573b153ec9794b3601`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7fbaa92b3fb12ab86087159d66d5e1c056520e396b43f7d18996c602a429c613`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc52452361b7a20df633084392142ceb7ac0b9c544ca8935189411f295176418`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9e97c5bf0c93e15b1d241925f6ce3d462bb618292d0ea3e8b56f9e35347da0d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b314c2c99c683cb513f456f442925aa166ce70b8dbb241f3d7c12f2fba3759c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd39f4458be4ea897fa4bbe2a91ff0f7efdd97dbfa302ea6581c0ef277f2fdd0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6772635896d72f813ca194560be6f5a8d7167f6d56f6c5e25fa844056d9b5c1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ce97756809eaf741ecb1471859cd323fc7abc77117fb0600bc4d2b84d2162df`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ceaa2351c5f373f42cadaedcdbf27c76b1ca5f992b3e0cd56a795a6c5caa3bd`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48ff44b50e6a5aab0edb7c25d528bb31c9ece1a20f358e85affa808a517314c0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06b7ea57cdc0174b40c4ba7fa55bbcb01406de69538d5859dbb4118996d1540e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b89592cb1ec6c088c155ae82057d1bd2efa270b6fd2f6d1330a2e303ed8ee9d0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da4484383ad529ba9df0fb4df756f14701d8ad16c2ce9b6365980c40ba90edfc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87d9628afd28606ba6c5b958926bb7b723f3fbdbcd08983232b2571d8fcd21e4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `293abe7f5f829ea11785d94b4fd3a85b482aff1f1bfc5508a6f51cdd0839ae53`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0fa68c407ae176a8454a38bda88218611058df98e7e536b5e28755388e34614`.

On arm64, Go 1.27.0 uses FRINTMD to round toward negative infinity. On amd64, the unsigned guard compares the absolute word minus one with the word for 2^52 minus one. Unsigned wrap makes zero take the unchanged path. The guard also returns unchanged magnitudes at least 2^52, including infinities and NaNs. The remaining magnitudes convert exactly to a truncated int64 and back to binary64. The assembly subtracts one when the original value is less than that truncation. The proved exponent and discarded-bit formula represents this result and preserves signed zero. The review observes the NaN class and abstracts payloads and exception flags. It covers the arm64 and amd64 implementations in the registered scope.

I ran `go run difftest/math/arch-floor/check.go` on Go 1.27.0, darwin/arm64. The overlay calls the assembly symbol through a test-only bridge in the math package. Go and Lean agreed with the exact rational oracle on 94 boundary inputs and 60,000 sampled words using seeds 17, 2718, and 65537. The native run exercised arm64. The amd64 assembly was inspected and its Lean profile ran the independent boundary fixtures.

I ran `go run difftest/math/arch-floor/review/main.go`. Native Go and both Lean profiles matched all 16 fixtures. A truncation mutant failed four cases, including -3.25, where the result must be -4. Lowering the amd64 guard by one binary64 word failed both signed predecessors of 2^52 because each still has a fractional part.
