# Independent review of `math.Signbit`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Signbit.lean) · [Comparison](../../../difftest/math/signbit/check.go)

Evidence SHA-256: `ad1fa00aa4e4e4f2e88d0fb0b3a246f8bdc6594463eb83a068233ba2a86a71cc`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cf8341681afcfd206e0ad8a0fb984cc8a98f1edc8907c6c0d4bf2bae44ac0e86`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e4fb9c0666f8c81606eefb189aa73bf3494533dfb88fd4d015d1d0b4085448d4`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8f48b95bd3539842d783e7727444305a5d3e959a40f43b4de3e61ce0daa650d7`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `01c9b8b8090303301eac59d0a26b35ff187f1d1bd21f15444c69069a4e29ee84`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3e454ce607ac2003ddd4029ce5b85331926cbee6f0930057fd355afdb2b48d26`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ac9a7f785d4e7425267ac97dc8a54146332d09a8bac1a825b7ef3ae233f0a1a8`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0a6e7622f5eed59104cacd3bfac4aa9db9e7278332ba160e069526af8335638e`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3743205f003a10dd02c8b9fb121eda48f0b934ee71ff2371648e9b41c4f2614c`.

I independently replayed 258 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The compiler-intrinsics-disabled comparison also passed. The registered reviewer control passed, and the source files match the integrated evidence. Previous digest `116ef7f097afaadf52cff12180630d4b433b95ad8cecc5036fb94f8825990bd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a69cf985c53568626b966c24f2f1a067b5e07969e8671dc3e7ac5d16887cc0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5673a26de0e0423f6efafe8efab5a4d6d29d2e462c5b018849246e6d8be050a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `291329a6a5ed4f07f8c7c8d0746acd81817d5bc2124181d9379613eeb693d55e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d20853a3d058f531e4814e8a1709b677d956555c2d867b37c7508bf9c1f6258`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d88df09124c08deecd3cd52d45efba260afb11c54e8c2fe13246141ce664ca42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa294759490c4a057cd618b518b8c3c675918abf2e97005df1ff09f2bd7c2af6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3935878abd2f281950590f9223d0371304d2307ed66004c26e60441c9659153`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d610f6e30e20c91487cd079880bf0c0a95e2e341deca7e7b9199a4ee0ca673d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `174cf8507603118e3d36d69eafd5524c19500b8b8b522a99f9d8d7b6a7fb8e03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9037373952959c5c915874fefa1b9b6767ffd7f8cad5417839e648f59d9d491`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74b5436f1fc37c98e39f8205d9495e0b53ab3708d293997a76ef8877b3806b54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `266c111e1202935df8f7136ce178696865f8613d1cb88f7038794e08baebcda7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbd3401eb78eafcccb5823782fc861a0ab3d0e58e3383b11dfa6aee28ab57ccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `974b363634823f9d22ef0443c0247996b80f3ada287e4ada01bb99c11a8bcc3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f79c95bd821d389390ff92d2b5acc7fb89e32a15cd6b626804dc874822f58ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6dfb1b905a295846226b80cb3990264d62c6886c8dfc92e679d7f054a1c37e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c71f607b47656527d4a8d1c6ad400417a957a4cfdbe0da6e6592b1bd73fb333`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6156f322c54f0a8fa4810b36b2082b2eacff3d1e9b7f3a6ecea3012023020bfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bce88dadbb9942adf3c8b6e9574d7f99189083adc4988ec86a8349bd864526d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f49793804a0682048caf7ab5ae653ed3caf9fce6324cb671092bba2e7d00bbc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4956a85626576a0fc3440847f87bca30c051b3991cd300c58a583c2865d2579`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f8d9423335e4cf2376059d9f426a4601e3b17dfd100c888c04f5103ba2230cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0617d30085aa21c709292c8f1f97063c3a511ca65409df00e843057761cd08b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c46b09961be80b178a7e088a07a10414918d13763cbe7278cae6ae991dccb1c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d97570cff3ce20eeb4337a6b2d0bc5aca3dc5a2e8ed42cddc0f75ad3f9a0f24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8704ba0ab32ed7a5a9d5166ff50d52f03dd88cf1b382106671cf5d783acf2ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d74bf8f96d73757bfa2477fe591ac4845af9392a9e2c2b74dc5e081ae8d18da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28948ce6989e766ea5be2bfa54b74617f94ceea889962fc17b8dae3339b595ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f72f4cc902d27101119edc091502b0a53675d3baa7af352547e0968075bbcd8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00dc85872a581040bcd33b3610086a2b55485368e3abed682ceea5ad13e31831`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b96ddb35978c753dfd2e7cc21f4871e2b60df04e202b11561ac5cc252b16c3bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11178285dbe806d7d76d910a36da7b53ec4c7e76f573ee6dbf5b9396be0dee9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bebc0d2525f8b53e80c6c055a805056ba1e1bbe2d7cccd358355c720a32a1c78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa8986bcc02a4b979e1247a756890988c0fd6cbe8064b0fed4c72ad9b5923440`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86dce811d750124cbebd87f3ed19b2ab04ebe53ebafd1ba9bb7cd145edbe4a21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `890b696c03a41968e77425752b8fb3a680ab4c5375cf75f512ebe2d5c030a11e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0734a64a3c59458c19a364c7f2507dc150677f2fc0f60b9637646b849d08a1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3f83ebfe8fbc49d94b25ce0f99beafc631e3671c36627e2287fa27aa71b47ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `792410603fdaa1555a7487f01531482b0c16d305f31654f8d655408bfe035015`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be07cf40f10f12d3cb9e5125b257e79216aa2ad64c9bbe6adc2d308692cf8a3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82d0a11e98617c3700a46dd943c7aeabe2f3e4a452c97bbdbb8c0f10fc40eb5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3013d1c668b8fa8fd193e87be083c9c45407b9776f3dfbdf99e36fcae536b8c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63902e66d0ad05c2874a1646c5bfe6f35b4704513501b7eba43aaab4d9cbc0e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `661d9563ea231d79284765d5cc41f2a2da4f1db36c755835bcc1c8856cb7e0ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c66156e0de2328e6141d41e579a42d1fae88ec1c38a313791b12a3dffcd7dcd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84f33fb0a3808a0af5e2941190d462be82f81dcf2021a22d4b3d3d8381c98f6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3629c4b58ad4b0eb8f30249fd0ba3e70128cec5f6f6883cc91c2abd12bfc0200`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85581e63e396cb38e01e8e579b2ee6e3ac055fd000bdcc93e5d5e6aeae736b1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ff0413aab6f212f102b4ff59a29328761fec3e9872b1b4d63354bba92a70f8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14ebec8c2e4a7bf10d887087ef77d79fdfd0d69efd219679fbddb010a950c755`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69589cd4d65c3bd560f4547996799bd227571a91f9b8ad04b1f099882d22928e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `582e5a55afeec1de98919b3c874918ee0918482e06b92f04736fe87be20efb06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `951b44f623486d019107958762762d650f56251c27545f902405d6de1411b68c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c77c1dcae381714b38304b6eacb063312afae6b0058e480c7d70a066602937a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ac0b8bb8beedb880eb32f37191ab978523159b1de58c1b2429bca298313b2f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd57f820c0c0d4ffd1e260928809db3175af6016caa3b65323c21c6cc192e1c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `416db5aa0bb670441ff2152a4eed4e77aea4905f1f6a98d29004717f468d9445`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16b8cd0fc1237df853fd1d97f4f0602d1bd28111b05ac9a4144b183d61f06b86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `382f53c4009ae9646748c9f83875ffa63081d68fbaf1dea0c8409e48d2a4af1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6b87c9ff04aa3e5f59e570b549b64d1546fc856c5db4a1a82ed1bfd9030e19a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40c99477f56b7f1e765229fd9fb1af57a85ba579201eccbc529ee98da94a5767`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f28c38b0dd2da6eaf486415d31d524e59e2e753d063b6ac91caae1e00c11b942`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77e3ebb8e9abb14a47b50e90d3b35601073e2a8468f2b0c8a0d32998cf48214d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4505447db702cf7cc5723b8c734f0722bcb36fd60738dc6990df14c71f4f533`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0af0ae91f9ee980aca51eb5277a8bdd1cb182a1031a1b83c69e4ee8d8da7e44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38e4ba53999d93ef68de6c544f54421b5da8e2b02027f4169417443a54a00bb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70697cd8ed5f9c41387b3a30d27c5efe3d55193a8caa7a3cac1ac02dedda245d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eef83d72e49fa94369215e0b135cd1788bcfa43730f3820b6451f244d4c82ff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a54c612d2739a39b9edaf0d2fba0f0c57ec7ecaaff6b1371e10682de91da501b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d76eb1427618d8e91d19eae4a33f02eb53caa8dcb747339b86ad5dff8a2e9f5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db8f6af1d52ca48975aac5b2fd58c5e95bcba053fdddf164054dab27731a38c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d567bd3b8a039394d850f473a2a5c87c989bef912520013b4223bd776768c68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2970241910e3cb39bb44c2c484daee37428a8f8c8f8bda9a2c919aa854bfe55c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cba26fa0cf6b13ac444ac05157674bcf8699cb417d8b42afe22fbf1f8c8216ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb58cd3bb022ce45e144ac5f9e7fa416b18355be3011ac7362c9d1a1fcbf55d4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `227274e0b5f849ec2a588fe2f2c7d8bbf1f33e8767fbd91db21baec13a9dfaef`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e731b82f1000e130c162b44eae60e0408dbbf23917886b82d5f85049468a665e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a22be0eb25c11a83dba9e9712bb871ef8f01a56b07d7775297078607506c91eb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c28f8aafaa14d9bf166e5cbbfc2193652f79b3bce3874dfe8a754022ae05a12`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff1aea33999ee776f4f8f8d79ea457d9e41afd22080267359de4af91d73b998b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `920007704f9af1f666022855b9fb46cf88654916bd4ab50f57fa61e325cba185`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21a9b0a26c84f30886c9bd61d238b3d827c51ee61efde0af0b9dc0579d6143e8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1ec6abcd48fc827a4299bbd613720591e804702b5f94378679243abbe7fd700a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f789c11100456e5aa648e2e70a827dd6478740099bef54c20107cff768fb0844`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1442ea2d9d07e2bdabbeba3a0761fdca96f4c7f0ed69bf7a037e9544e6bb204f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d39f91537328651f97f97727b01baab49c1e2bf6664d22ffdb59f2a1bbca1412`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f74a55d7d03a9ff0d9f9cea5ceb351a8940c4c1a12c64a51a2a75882cab5f1f2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e872cd6e31137083d803f363879cdbe994f113a198008b1ab0615093cfda072b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b48bcb1e2f7e0326766698f7e1cf931911d2e7d65006011ffa0f22ddd58d8f9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ce034a61094993f295bc79b414c08d35f568562de999b423b572183a67e4b1e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ca91fcd4a4170235f835624e5dd0133b8e6c80db98f1d35ff3a90abc94ad855`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6dd21dc2cc3c9d4b695068ec216b056026a0c1c96d98b13ce4d4219856f4dfd5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7cacb77781baf9b6ccb0b0776ee6f19af225501c32132cae2e3e8b5667f4b52f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6410521b6bbf331df3d1790e0963e6f91798a17705fb453be937bd4322bf8684`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e60ff5a655b103351a2f00ce2a47be421344f0817bdc193eb873d3aef610304c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1526d0988cedd97f124ea773cc7394b451e91bb8ae8f1101c9ca9611c8b04197`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60e6a9609d71679d502b4abd529dd38bb02ab19b1180e3d8ae55aed7448e1e64`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `74f70170fa697905702d69ef6ad6eda6a067083096de32336ff36f337addbe34`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16ffe5f5596a053b4b15cd14668c22f12d4f49291f7b9231d28c49db94ee33aa`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e01f1a1fa3287ea377d47259f3cfd603fefc99cf5f78fb6c8b45bcea7b9d8c2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06db63bab704386b41b24b14e59567950ee32bede8db69bcf13958f6a1294d7e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15530b6aea4bdede28ad853d61ada910be7bfe8e5a8ca6a4fff3faca91bbb1ff`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea95a28bca6a35657d4ee9fa84c008170ad01afb25c293a711a7b5d13fabcfe6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `151beed6922f500b84026aa7ce8e12d901be73ef62d04f5ac4049b2937d6adb8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `847089e2be247fc7532831cf1e4a78367947e2428547b572eff8e00178488ed1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5915f3c71960af5b579cdb169e696ac368bf26c73eb3f734d05a818d5f0bb36a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d7ec074dff23cc30901e5d7e2c45162a281591c8a2f0d7d3fd46e4619be291b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25457ede5ebcf97319362d1d45dbdb1a616c1a1a5e3312f277ca63a046dc91cf`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2957586bf0d8124920f933aead3f6e4ac5e71b9098eb52790a76f522a931afba`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9fa94c90f95a9778ffabf050a13821c652d03cf0dbeed59a08f35244bddf7004`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f2f8b1ac9f456b720e163afcc07ce2bfab88c3f688f59e2c006308bee2ba8f9b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f1fdd22fdaac8e641462697e6b7adb3f0eec28a7aea72c7e6b61df5708ebbdac`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b14f3c5443ced1a60e977d2f2e957e6f65e23e56abc5672e4627bafccac20566`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `faba19685c4bcd28b0e95aa7728012cc067347f05f7cdd6fa133d49c364ad8c7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `30a7ea1f51a93ec9a8e29e095cd39a8cfc0ada59177a7bce5d031aaca6fd41ce`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `da19178540fb62fca4b2550c4521f84db48cd92cfd6456b4af9c89414443356b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `897c961fa2c681f870854f80e4ac9f6a0f97aab82c61ae7a0e14350977b48d21`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9b77ad54bc85fb4e12b4d2684fc7c429ac63c27ade0106916efeb004699d5d71`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6fd6214cdd3cfe8cf42e7bebe228a4271db6ceef6b387531df9757b628d4677b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7a9f993c0b9abf90eda3c0903b5f57adaa9d1477e976b73b7db368c641cccfb3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2883183bac7063de409764a84e0b6a5fbf6ea9dae2e3ccde4c9eb27267ad2b2f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e7e06141cf935db7b3ede4bd2f5eb948b9e3439f248a564859de2881a50fdd99`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `99d1fcb8224da1346b6c2945131c80c883b44febf6294fd5b70ecede3fb82efb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3c57fcb29416ece706dc1a5929ef8c8b2031617d275acc8c03c3dfe199927432`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `620e1a934bd09d77fe98124bbe261e7bc1af49922ecf7eb3b9dcad7b94a73600`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `521fd8e259a9d6609e6966267daedaade13ad8da242f1fef61a9f8dde6bfd948`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1d490c749e4bb233fd80ea3e9c3c3982bc64cbb9e60cc0aa32ee3598dedc9188`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5b48468b5259396bad8f3a6f137565093e661ade3c568a8fb96264e048de35b`.

The pinned source reinterprets the binary64 word as a signed 64-bit integer and compares it with zero. The Lean model uses the same signed interpretation. Its theorem equates the comparison with bit 63 for every word, including signed zeros and NaNs. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/math/signbit.go#L7-L10)

On Go 1.27.0 darwin/arm64, the normal and intrinsics-disabled comparisons each passed 258 boundary cases and 20,000 inputs per seed for 17, 2718, and 65537. The Go driver compares the native result and the Lean result with an unsigned high-bit shift.

The independent control, `go run coverage/packages/math/controls/Signbit/main.go`, passed all ten cases. Replacing the sign test with `x < 0` failed on negative zero and a negative NaN. The fixtures also cover both signs of subnormal values, unit values, and infinity. [Reviewer program](controls/Signbit/main.go)
