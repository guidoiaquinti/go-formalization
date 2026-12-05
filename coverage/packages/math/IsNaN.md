# Independent review of `math.IsNaN`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/IsNaN.lean) · [Comparison](../../../difftest/math/isnan/check.go)

Evidence SHA-256: `0fb4563e8a79a87dab36aa46bc123a96fc14a753839a0def69c44895d055d678`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `994d3bc5804b9c13f3acf79c85167814412ab747e76195f54df9400421159587`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6fa4ba8b257d1b6229b5abbf5105e6df2e9714b7214926ca8bbf7d1317a48990`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e87ba6a4305ee6f9b68026fe650b20f270e84fa4e5a65a7c39ce847cbd0a84f0`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `87607e7c79848b2d0cebffb75e825eb1af737769b920ccc4029879ea7c344cb7`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d164630a74c54a38a90f720cbb33aa2056279a1355861deaba209bc2ffad7206`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `529cc909e65f72ab0528ee7f6717a4c134fe6969572b7d88e7fb141abbab74f5`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d320800d1c348b36429f2744bc025bd2f2b83f9db11fdd18af42569839b9becd`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `fade8ae376ff2e1f197b8dcb83ffb0e7c6e19a4f7798451a2ac8c421a32b2ac3`.

I independently replayed 276 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the source files match the integrated evidence. Previous digest `ee2bc82abc868aa58e6d72821ddf75233af6e6548632b9f69759ced42eff5051`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `295fdc68d0fa14767846b055e235b9200ce0d2af6a0afe7aee7105191a658084`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92ab2ca0779d771e87ebc271b3ff46d4b3199708b2aa511a39dfae642283acf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee97d041c7aa70d575bb53de82557f2a35fc4a1143b726f2ea41e44c1923baf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dd6eace1ef9c6d5e544753c5d160d88a7628c5c5919968f2a96e712edc7e99c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `027173efec8f97f49fb3bfe419c63a31333e7846b8959905d3299ab87a29f2f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55a2791ff5e0d0196b1aa909cdf8ea4ae2171805d0e245cd35ba0b896afec779`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a90c24b2387604b9f999dbc84f85a73a079185db1bafe07e1ec9db1e2d5f91f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb2451999bd9a5281debdb49c9a08974910b6d7128917d62262fe4dd930576bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81a274879eca9e4e79ab0107916f7e47454691558a21a803f16b545eb5d002fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d8fcb56bab9e31a83a5b1fd84ce2d03ed87268f599816227e5aa8c5545f2294`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fbe7031ff825521b5063941e72496a7b5e91d099a704df3894d4b538376b822`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18e8f374a9bb0cc7c28d1445607d106d8a7c3d1f01f7eca40652af88c6f25898`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc6104dc3b84c6834fd9c4f977970a2ec1878a0d43cc4453974c97f6b766d4e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42982c8e1ea70653483d2f82c438f46437a928c5a9bc20a4a095d7178ffd2a79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a9664b82e34a27a99972cbe1d8204f07e315d8477dbbe629784b443a211e52a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8819f6fd6a4715dcac4c95be7f61f09d6b6f397effeeaf5004d3133b54aaa32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9abf36d1ba5d89a647250f65c44513195a738a21ba90b323b7659ac1303df9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a53f9eb29738163dafaa5f3f6c14c7f3bd74715f5e95ff33fe82f99c7413b7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e878ef90b45b4935884ed4c9379dbb847363689547ce07d28be3a1bd5cf48fa1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27510fd772b172adf1c613e4e802d0985a35b7eb8acea9806bb23678e6cea3b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f104038a3b2a101c5841f151f3601bb46e73b51443de4894961ddab966f06d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d3f1009e08c8182a3224ea75f0f39bd793dfd4d394a6c9fae096c3ecfaf41ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61b6f726e58e6fd9d2d85fe00df89bb0e2f85d49598c69268b9dd4f91dd1dd97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69ab78331c5fd2e74e3717f0d18b72881134a72b2cfe9160df2fdc442ee870f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37e681e560d7c971fc0a95c8d0fcf852c0103e800e2114a7bb66309cc1dc65d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c634a0856d4f39ccd9d78811db604ad5adc9b7407d6f49e7ff88034f01fe672`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a241d6fcb1c29e37050f20e78bee99180a83dd61dd9861d9f3295d0e94cc0295`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e8ada8188a441b051c35bbbfffa01fa3f90c3f617c2117c74b8e34415cd3969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a2ae55e2078f99eeee4999a3562b426ab2d3ad8ed2be1bc5d3a2e519377ea62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2c7bb4fd4b20ee7040823654ad8d16511e530c06bb13fd33ccfab0d08f4f46b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `730d457bbb4519640784477be2f1e31cbdaf36d76c6fad5d319125f42e54c3b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24be2bb5d302e951fb200e003fc454ceb9d482100b8850b6a06b7aa527fdcabb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5214d5c6ad1143bebfb5f5978ad6dd651ae506a82e18a27aa92642e211df924c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4c8dbc8018ba351c676606c0e92a80ce9f490049a69e58ffbd6461328dc5511`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dc689bbf32bd501ebd54270ccc0e5abcc2f97259e3299e9ee8fad311d536e39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5e7fa1779af3f5c789dd8f6c9e287cedb02dce3975e63026c1055fb4460ea71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `326757cec934f854980702cccc2b2fd499ac8901c086ded2b07d06da02be59f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd90f1a07cae250c9555b391203ed2086e734596916c070f78e3bed476351cf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3340fc409646d43bf63eb8c6dcd124ea09f872a4cfa08c4dd1cf439ca2780e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce47574c8f39bde38e14b7fa47fbf99029c28806195fafd276adff3e3323c2ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `163edc79dd0ff3a05900f73fcb4c508c53ec1009c3e19a0ebed14de5e6c139bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64115ce0bed13e673e5c79a419e9fbbafd3a58b60b14672ad69f53c6c4707b27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e9930594b54a545b1b37a659810c47a161559392fe78e2d383956df9a9ef208`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `898a9b7e2b13fa7368787ff135968b2cf8c40e467c8ea62f232ecf52fe08149b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `882ea41cf230bcbb2b52018544d5585f3cd1c371ae1b79128ea811cbcba17637`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a2dec45cae369e09d5e7b4a27902acfaab126afaf5ae77b305f2645980af6b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `806f11839213a76ad038cd319ba4f54313a4aaae83d47a71a19e0b9c9d39e506`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `469da6a3d540c816e14e08ff74693f25aca59a44705a2b8569dbb6319304fd13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `668ffc48ecabe29a8d4461140c047d849f01ebb01418669646ddae9a23863e4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba90e209de417b587f619a3c9403d8c3e0c27d4df85b134f468abd51c96f757c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `368a0c0b35af963012713a8c1e9255dadcb84f9e39e456a6c476d20c7146c607`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89d8a09984f5d1799263aadfbf5fa1943e0c2cabeeb720c1061caed4cd965cde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb8175e78687cdd05ccea5668908e9595016609a1678151e67843166bed75327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41b1ef1e521f52c607affbb43e49320d92449cda3a3b7a7fc02dcc510129222b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f255bc0eb4230e1a0e4b80048d354744ba82951dc8b7908d2e37a5af5080bbda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dfcd0c8f0d0b7d9afc86e309173a241c032f908a57bdc55447704ed6e485a5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce627b750692add0b885a042733afb74cc8ff34800691b4767caddf54ff18892`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `297bed1763605612dc55cc8a56930fa62faa26081e11f8bf9959f662a820c5c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd4667942e27dfaf7648ef22ee4967c198d9c78066af8cc9d5b5142b258b9a77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bb9a3176aa27863f3a1d0657db055cf3bf349ef34a522c566106f3b317fbdd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ddea1f7b0c511916cc7136759138afef2baeb53423ba9177b1545ea03f07596`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5a655447533f1504c02f4a66fdc8e613a74db0faa358ca25d15ef78a0c38eeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ea80debf3e5dd089b6fd7d46c71b1d2be8bbfbc48ecd6581592d2774eb0222b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aef32730d24d77d95079c83af66ab560f6cd50ca99ca4330634f93a202145a2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42f7cb5b3170743d2a09e8839dd3d916141d5adfa9f323635c5c03a8e03a308f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e659250f8bd4a726fe21ceb36cbbdf0aff5eb23aa3be0c32cb19729523dfc3dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c16c42a6f379f181a8fc8b826d4ab7f34f71ac28a6857bc483c10452a5e558f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `434a91dfc7297c50c21b6d88201b3638aed909a7d8415fa215e96ddad40142aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb382fc0c9e44b53268ecd427b604b2e537e7a6358b9f7e2779d11c1395a28a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57818ee4924f8222bdaf357be193651901659ff0ff37ffac7c3e18c5273c9e1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa5ab19fc48d9aa574fd08d5dd915c1cfb115062508105507e3103a85dd71018`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbea24bcec3c3499f9072f93cfaee3a2a2e5a3db14e83bf8cf4117391118e553`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57b91a3f7bb8b6dc018febc76ed3d692435c3735fb59b3658bac9e33244ea390`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fae8f8db42601e7bc4f4ecf70e94a5654c65f2763bbbcfb9d52faeec2cfbcedd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `507cbab1ab6ce80a029d9a424fd578fd27da2e486dfdfa478047e6ef11a1c76d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `549aa76e1b27486f44182c208cd2d049b53bafd38c43c50f1b8e15056e1b0c2a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52eac123f7cdbfb04116158e413c23af99cec82c524ecf6df440fb2585303c06`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd6d67a4366186007cd83fd9eac7bc511d88a726df013bf1328182cd696b97c0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `05ba5f1849514e267d5c323d1c3d8379d77a11b002a003965100e0a912eaab05`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9308f1c2264c70daefd60ef11e2174e2f6332cb079e9f64d733e7e9b0c66f3dd`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84e90697ccc901488e8f0c0e0e362af3914aa94a1a20846ee563b98e3c98005e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc8a501dd08b8ecc682684b71119ab6950d70c03d6d407ef4589529d43edf1a6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa794c7558a7e15e7786a7ada9dd35bd1536357879d0518edb3be4c283d44129`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de3e2b3dd0c5332692bb57b0b73679c110ec5ced233375ec35c831064e495039`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d78efd1a110d17b77f97845cabe07b9feda7f00eebf59638067e90526250cb06`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa61e6710ee6e44635af29078ffd9efbefa76c66899813547d99efbabc1442ad`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `150312525487527490ea166bebf9dc62bbfb1f36ad8f17bfa9a9bd2a7eafbda5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8be05f9ed48d484808b483abb71190dae4d4026dc55039e00ff4c800444a5294`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6fdaa274a719a04cf547977db9f286e2f51f7c7dfb9d43e8f2afea4c944d025e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f71c3a699c05e1ae40b1df5b33f704507d8c15dc6737f322fd3056ce03810c9c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6033a22e51ecb05d79ae3528697c38f7858f5ec52df55bb667b9e405a99dbdf8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db75692673311a15f6d2bcda99994b83b4b23aed9a317eeb7632af671f6891de`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d8b5ec2988cd7733105c557e796042d34fd1dfd983b09b85598092e20a943e06`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62368cb7af7f296c68a5092790e41df6bd24cfcf83d6bd66661dc26fc5211e83`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7a66a74c78518e635616aeceb688b09f486935f31d747e8ffdc8ef0b5d04ac04`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b0173a2466e21d2010c5a91e5717eb06c5bc311b4aba96b4204d57978788db1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57b92c4711bc130cdc13cd26a458674d9370f0854c4ac4749db6cb4816bbce75`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39a75099fa7aeccef5cfeb3486f0b3a2914274a85d9fe4dbec98e4e52f5ba542`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36a8a7922c360c8eebd685277e2d69b337c86d9f55c430a504caf377174cb769`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ee1f41add5ca4e2e22f293d4e99880e189d6e03ac261e473dd68653020a2ec2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83ba251af1fa8ea14a110353a92fec5004e11fb591821324556e74082526b50f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2226c837058cf05b7c44ce208e5fabc8cb7f796889b6e1e9629f8d645716b758`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f5ad02d76af7b52a1b31981823a911437b4ba9ac57065b7cfe723034082c3f9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a1be618427d98c17d44410a878075a792b500612a156e3fa69c3714226a50a92`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6c4521c6f71b7c0ce0c16baf8e5afa4eb0ce294f010a42c36947da8decda4d2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5aeb15f34fe2d4dc887788e8f44fafe7602dc91031fd96c5b65ecf64fb7a2c4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d871a954fd416fc897a9bdc819aa77bb8ae93c2c0c776a19fc4afe288f16c95c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d5e478039626e4834ff183b5df8960a720f01ad66606318194316095fc32535c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0984ca51967db48ce3b7b2e92f10d1782ae3834d9f6218c77592dc6028499395`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3070d774ba9659d6d4b49b18dbca102cf681847239edc6724e15f737cd79d1ec`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7a5ff51ad51f9d203202a169e62181a78b623acc26e224bd866f17e147c9f505`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d51e41ef633ee178ca7f3ad7753282b15f8e0e9d920a3240bda4dd1b6982732c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `40851276ff28590adda323fc5b97a386312ad6e7e7ce3175f3ed5cbc2db14eb8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `297e16562a9972628d92bf5db6efe793800cf6812d7bd5c1d2324276557c82eb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5071c91a8389b45cccaa30d430711ba7e00536afdcc6217faf43821ff5af299b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `202baf71901d023bb235194cc66f156d29205eeeae202a4568d965904c87dd18`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5e3f9ca39a1b1a4a9133c2da47c3c18dde89666198f97fcb6b97b8289280e72a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `91f3b8c177d6ed55b94aacae1bebf13638805c6a46c475608fca0c075ed83481`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `dc62533800a44a674b5e3b8c76e82534969b683eae65f93216b66343d057f12c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ea66035b267d54c1e8ee157c2c3e3da43e99fcf62118eb42266e1708b75f71da`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e27442cd87d7086e0400827f38fa640d58ff1bf0f5fd756e5b59627ce1ccd4f3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `49db29f39e25d4d73d52281c2fcc4b04e8f7a349265af476cfceaaf042263292`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1cbfbecca81cc0223afd7465eb57d44d28160fbd7990e6097217c8ddcefbaccb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cc501c97741085c07db98660f29b0f2019974336f7833acea3e17c14f9fc4789`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `20edb85d43554bf8a81f17f97124f3319135fcc7acfa9b141f086a472a4369f2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cdc55f1f39d994cf55c7bd596d2a4c1e1692c313b5497fa5bd598c05481c65a6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8e85ecc794917e175631e11707f584d8e99c9274a01603c1984b4cc768f19d09`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9922bb94cd799fc93ed89dbf83c68f032bc061e44fcea2d1937a6e58583ed89`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0b345e2f274e174a3d1ad82bbe8120a251a70afe450f5b0b0c900805bb529e8`.

I independently checked pinned source correspondence and replayed normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `78f85e5929883ca533cb1b5e1489d051b6edee1b558db50bdfd5c05c663301a4`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `0f1482e38bdb92af8cac020dd7560397cb0ee3f7caec827dc7ddd7b6c3059e02`.

I independently checked the pinned correspondence and reproduced the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `cd908184da0909178879f245758dac9746718fe0e1d8c0ae83c2aaa07e9ee741`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `6b152a6921e75ef32178f7ec7bffc7f2216ebcb99933569429b34044d4643a0e`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `222191fd9122f4346f593d81ac7f76a0831baa2634b23959ab0ef207d67b2fb2`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `ab42536adcae2936ef66772f3cf14c399fa89fcb55c1ad77ef936e59879b85d6`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `81fba87802a9ac707f9ba03289e5069ac5ae48491ac2d188e91d6c35cc2a08bb`.

I independently checked the pinned correspondence and replayed the normalized `math` comparison and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `3f569178ef5fae242e0938914a648d16bbfc14d7b9a35c2560b57fc843cf77a6`.

On 2026-11-26, a separate Codex reviewer checked that pinned Go tests floating-point self-inequality. The model implements binary64 equality on raw words and applies it to the same operand twice. The theorem identifies exactly the two signed NaN encoding ranges. Machine comparison behavior is exercised by the Go driver. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/math/bits.go#L33-L40)

The differential called Go directly and matched the two intervals against the compiled Lean model on 60,276 cases on Go 1.27.0, darwin/arm64. It included 276 boundaries and sampled words with seeds 17, 2718 and 65537. The independent control checked the exponent and fraction fields on 12 words, with zero Go failures. The exponent-only mutant wrongly accepted both infinities. The quiet-only mutant wrongly rejected two signaling NaNs. [Reviewer program](controls/IsNaN/main.go)

```sh
make proof
make diff TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/math/controls/IsNaN/main.go
```
