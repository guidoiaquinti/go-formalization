# Independent review of `sort.StringSlice.Less`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The comparison and control check native evaluation order of bounds and the type-specific ordering, including signed integers, byte strings or NaN-first floats as applicable.

Evidence SHA-256: `539ce3449ab768d76bfa59d65a2f229b11888898d065a6a0271f40a27b8b318f`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/StringSliceLess.lean) · [Comparison](../../../difftest/sort/stringsliceless/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `97b3bbdd06fa7b7faad2ab1b82b3936a2ff42d5fb8df21155d823bc21405bba0`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bd71ac85360ca3d37fe73579519d37660c72c43f037861cc7e1bfa7c36106ddc`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0f69534ee0343204f8d73d022d1c3268b2e2d02a8829fdefb0922721b8b475cb`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8043c08b7fc4c9508013ef199485f4cd8ca44e4c6a23ed3af1eb4a9088ff72de`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2589a72a3ec82425235ea21fbf339b88420dd312d92501e83d8be0b8e2ed5b6f`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d76b03d6f64bb7513342b5278067ee41a80cf606460a6c2a4839e17f48ae200c`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `845a294cf789a6d2da88153f2955e5ad92f2fa5b9bb618c99093535858d4eb23`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d89cb776ab4aed10ed091d5e4a05d4f73eb6544d59c4f2f4e9e12483d5a68226`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `3c98f3dacb7c365028577e08bbf62f6e9e30c1782587ad76382b4879bd5de47c`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `cd5fee3e00d51a7ba4be40ef74bd1173876224edcd3a1c59b16d4ba0db7c77f4`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `2c96463efd540e00c0b1380e3a213a0fff023d322523453217bb58017714a86f`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `09f8c1a9973beb069f16b59f303bc51701f9ccef3d61390b8ea03732e2a69a24`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `5ccc2d312e2cdb65c1d715cea5652d6ee191fdf99e5a58f0865790764f4e8421`.

The first invalid index faults before the second index is evaluated. The control forced both indices invalid and rejected reversing the evaluation order. Pinned Go compares strings lexicographically on unsigned bytes. Using signed bytes failed two fixtures.

Pinned Go 1.27.0 and Lean agreed for 11 boundary cases and 60,000 samples across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f31439e9f79b1de910b027d50f7e5ab9f3e53713d7237558311b7c88b3b01c08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5113613dad578c7a6df6d85822e7d56b98231a32e9045ca6e0844e9581c575ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1944fc30b63a15ee4598cf75b28b4b1bc03b1a9a43f757b3af7eb1984f581938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53e46e39ee16965315e4a6eccc7f2d14ae20098f93e115add40fb6705db36170`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b42e6d013bbd7eeafb1e8f1981186d33b946127955f921c281f3bdebe5bd5fd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f0030ef8759ce1820cb6feb33e0dfedf206bff58301a17676752051feee7b64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a148a4b2718ca63b99a64f62192d925716a94846e29f0f3d0e45c84dbecdeb53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e8172534ebf35e57c130d91ed4e925ed2990f940107fa368afd5880271dae13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66a4e4fe225ce60523e95c9798a9e04dc7dcf8416f6c24bcc9f99bd86d5b722d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58fe8070d3acaa791c83c43578ba986344aacc4fd5b3be058816de39bb9ffa02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e071e4ac1135b2a0072e52dc6f041accd4f2811971b241ce17e69ce6deac0ef8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad03c93db91e6e9a94b1f8ae75ec37cab9dec9f97c5169d0ce32640c4b1b3872`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d6bd1f6626261accf8d8130a8529130694fa51d0ab36767d3d7541b2ae83e5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c2bda9472e3e9ec376bad15acbdffd6031d667fa3b2fc78338276e36a1e487b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9660b77bf6373008be58f4f67c6f013a4eba58c6b0f87686397981010ae4913`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `578f264a274b4d022266ded19d79c6d8442bce570a5ea4482f75e73369bc0921`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6de281cb5c3c6281ab84f1c1b651b3556527f0caeb7801db2b9498f777124ff7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d1744af06bb2b40020e31aed3ac25276db8dc602f2f8b1b99ec261592ca0384`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ca13f9648148bce54d496f50ff71ea66d54d8278d111842547fc3678645ea62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc0e6e0a553e05af965238efe01aca6ac3977dfc1104615c7b85bed5733dab5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12ce025d03eae6b1dba031e754ea69ad0fbc9aaa8ca8bdcb754f8c173929e19b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b96d7600dab70e7bcee9b2795d1693ce265a07a7d9ff6f4d0ea80dd816beb3bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ea4bf3439e86df4f2f708d58570f0c47a3b9c770e5649af3084cfc90e119510`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `516b2cdbbaca35b2734ebfcff7399d603b3efb00731e9707368eb676921bf280`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c353a6473b968b68001162d528a394e5acf6992ad40ca04a4770dcf1f449347b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d34e5b13f9403472cf57f317494f10c3faebdcdb07eee4794f03042c75963619`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d93e3c348cfef53300e32b36c03170c0d812b74219b818d186b30da2a5a45875`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13b49f40f33aea5d4d40624aea6737d86d6743dd2ce5041acc8024c0ebedc4b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bae2e3fd89d6b3284b302db6805dc59fbabb7b7cb7fa8ed5d0b83b2c36eaa93c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f1b8fe87efd728844cdcdf0927539c84f80ec07eae64d7c1d6aa705f201ce08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e59a91d210a1342f3623d5e95f334f3845a328d9a3a694e6c101448408a538dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d372b2e17169156ad8ad2c03a3cd81cd9774936c37ce2d21fa75600c15a33cb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b53dc73e058a9591b005b42efe8d124c42703ef928b52ac35ccd0772805ffb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f151d77c40d095f88e725c7eb68bc011cbf1513f52d565b24e2bdccb63feb54c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `712a0e4569452b9da38c4fb17f996a513408a2ee8e62c606c6b5062d45d43639`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `998a928f6df70763e1632e8a6b99a2c8a04980d619c231337f446c48d17901fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1304cefe3f5b2ac877d20a2fc43916abc0c613592bacd17e20c927f79c17f8fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0c5b141ec87ee84ce0cb18f414c64eaf3f95299a7094219448532b0af952e71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9f841e2902911ccde21e8ec15fe62ac6a8365e9bc7e191d8d6ae3f3557dbd8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4069a0deba292e53b39902a85f30d8199c09e772f1f0ffa92998bcd1cd02d457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e74969a54a302789e2e51e1cf90263a772dc9bdf65f7297b8595d1bd0ce08dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `596ec325042a19e0e5cf629d01562dfba8db46567d761f08af14f18a7eb13178`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2784d16dd8a7dca8cd7648ed42bb2a26d239b0b5bcf9f76ac9cbcca37a41c3e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2534a4f1ec3b17c2a0da41ff3fc18014fce67d18f91c8178ed818b6e4dacd108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e8cbe15f1b6d36a2be74bf759f62fdccf7497dfb6ec7841b98dca992575e156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `674fd9b4fa44b0bdf35a3856697368ead62afc2531900c65cf374f731eb61645`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1268bcf19fb66e573d445f1b57cb7b17bf65d5a9ccbfd5d467c645748a4af22d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `601164db0c7a2f77433c013235980ec7ae7bdb10c43f281cd8838975bc2e16d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `800e6212f27faff414faef29ad67b5fb92481faa6b40b99c7823b51361b2e675`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f4d5bedecf1bcd1072290b89412430e809aca29a9fa7a29fad73f7e0095d5ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `148cb503a7561c459552c5975275c62daaa3bf08b2d2086c0fec19961d87b5e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `037d339f0bd26ebdbd5e2537ea919e7e2be3dcee9616669f3bab8563819ea210`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf8c4bfee1a4cb471a456d785b1fcd849b579ecabb62577e2ad5e4e354054309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cced63d14ad785ff9cee307456a1a9c556970c16687b419f086a6ec15320594`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d3397714977fbd4bb73e3aca9181d1d4c70f428a40a0d73a0b7eca2e612f672`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c579a71a0024dc47e6fa67e156337b6a1c515f030f1846dc9b72a9ee70850d38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52f7fa3e6eb355935464fd91d6ba5b89adbe6b65bf52baf530370616b27b9402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37953b3e23a6b69fdc80545439b64d5fa91f4e5c90410fc34b030ea82937266e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `137be08d0764d828ed6a171154744c03f30706445f85e474e28b6071c3d4d119`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfc4494a8fd4c5e2845528ba166436617e257de30b08926243cf957ccf4e63cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1a0cfe2a1340060a273d89f3c27334e79fcffeb881d7827036745dc41145bf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `759a10ef2ce0554a6f9843347072a52f1fc3c3c67905a3079cd55e013fccca86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef84ca486f06049a55ac4632a12f152674dc46f3d6277f070ead989c64a147bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25909e963704fcb55f661c597d3caa7df6d0fa7a1ccdc586b6e1b687ab605e57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9caeaaa4321043116a8d27f59fe91376300a9207abe9cee3a1a5a786b77ee468`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6f0dd4a33a36d54ffba5abfdd02c018e5515bd6e0ae2b8bdf0b4c094a3a8661`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8529fbd6c8662af27b4509a987aff50874e3d263bbfa286140f99891fd768a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ef61de98429594b977eaaaa8d61379d47046ab63fbd2e91a3de0256cfb80113`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af9c28b8edaabe4bc42af655f8fe411c2f7801786e43da5d26f912092bcf06d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5228b6398531830cfc444238fd3fa60a7597eae2e80c7cfb9c95a50100cd7616`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d2967e87d7582576bb131ac024b3164da8b1cd603073b69c95e3a181bfe0e2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ec26dc768c5ce0c18ab2ab073301d28977779fb3a0fa12f1deb3032561756a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbaecf8f840b1f922b10e9332c65a9bd0bcbf98e9f865d9562e9314482f4ba8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bae5d1cf4ddbcf7686da4cf47676be1e1076a9817975f61ad963ff12711b69ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85ec4afc82061df658e28cd768ab751a0db7b6cd449f79ef0985565f5442702e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a157642096e4b30de278bc490f8e381dbe9b41fe5e3f1d3d6285e7d3209755b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `519164e0bbfbca3f12f2fd852c8a1a1ba3aeace991ecbc6e45f5d0999ffc392b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f03838d9db8abaf7985dd4579787959e793fdf595edf579d91b2aee70984d8a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f226c4e988f6aaae7f987e5aa003fab5da3facb14aa0b1b013812de6317880b4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27a98b239922d288adceebbf62a75f2ee8de869a847187288aacffb9c0df9157`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e598751192b59a2eecaffe8c641345e85b946bb3d0ae21a719d3d65d89617cd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79fe1a4ae2896fc423be5dcf0fb098b75967a024cd4779272af326eb1e8c5132`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f7f62c79c582d00a3738909f66cb9c40ee30a2a8f33614a63d6dc4ff8c7bf32`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2109aebb1bfb2ad8f5f70347ec2a2e2685984ff2992f3aef95b661ee9ecd59bc`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a120278d91927bafc07dd20f7b70a47f54e047b9a88c449f80daca81b7432c64`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `006c0e86e0b1577ac05fdac4becc26335de3a2bdd944b0bdbdd71db84d8c9661`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8394d43cbd3674d3ceb274e966d93ad7b172fa1544e5092f605ae2a5a75bf18`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c6a1cd636b8a610e3e2962faaf52d1d2870414ca6b6067d077187e38f7b9ada`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `29176b459258d74d9466218c7ea7b2d2cc5982b789b5ed804f0b56a8d54e36b3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eef7476cddb0c6712ec76271a99f14a2849aa5bb97e7bf4e55907e43266da887`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8e534940e8cc67c01af38d677e82e8ed9e4f9c2e7fb7845ef9fea9c19f696d2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c3fbcc429d720dd03e8fdac1c335d7e557bc2220dab66710d598b2c34244cbd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `555917dc16becab3dac61bfbaadf30262367150445bdaa91bb84a550fed37ecf`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2fbb02f6564d4062b98ce0ccf2ef80ae990b0f2af866b7f9dd61ad3c86e9315d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `076015a27032ae7734c6caa452c3d8b9359ce0b27695a1b2837894ac350bc229`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b91a81f331979fc202c153e7f96494deacfa7923fc0f87a86954f2f77d5cb454`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e07f372f70d7877ff7ff5bba5700b0af20da5ef06ed3c2f50f2e5f91e1e1b514`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e36e9d84cb747a14dabb3efb293b523ff3c104109d26fa42a1bd8ba068d37709`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a677521620f11a99e5ce64b6bcda657bc91a1e6c3865dc69f9230f6089395e3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f86f6b406b9da0aeb99dff356248c11508c95c336faf9c1227c4d2da7220e3ac`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5466aa12596f6dca74be3b1e8c07eba56b7166e8c87ee8413febf064d7a97925`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93a6e38c2c09baf4b422df4877c48ac11dbb60f42d3a8bcad8fbfef27a362e5f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4fa266319b500f90eec3c76d83360fc97bffe1a2f526899c088ee070bc5b0d5a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8b3208f307d84d159535e7cb6a2d65dedc7d207fc0b456832389cc3ccf38425`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d517ad9104e17a3dbdf34a77881b129a8908807be5d50dd93994e9447c91e97`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c85c7ee93491f7d8e579a89832e2a56886e404cdbf66e87a5a57ecb6c067caa8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19da8402296dc42d804f632758dbfa289b00205f8d5b00d60a4ed79ab0a3fb33`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa33653245403ed13406a7ebf452e6ef3a78a2ab324485d7bdb4c1de8af4b49e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c573d817c533cbddd00cb744bfb03c50b0ea3d149c5812245d87a452c97cf285`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b32232c441016d0c52d6d1221b83bd9b7574443f0aa5ab288fcf73b9607077c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25f66da76ec6fe9df17f4c432c45279605fbce0f98bb26984a77be37a074ce72`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `016c482def926e40367f0716299ba91e0bca4a9742127c9cec448288a6bab722`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff36a5e4949b0a65090190aa82f3578e474b0492878e138aa564b8d23fde8def`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66271943477ce457c92dcd4893ebfbc617ac79180ce983eafc865a41dc15e692`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `390df33a6e18cd6391e5a4b502f29ee26e5813e7d725798fdf118f1f818618de`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a17bfcc3b1f67992901c1f7b049748cf35efe4d70fd9c7d925009be6262d3e5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9bc6afcfeb7484af717f86e6e6f8c50288162121528bf63a4b84bdb58c7edd17`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9665020e331bdbd2c4ecf3560687c62ee361ba6965889a4b6b17614130054b4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ccf3a6d05410e2242835f82b3c2fd9fbc8d1b02ede5c3ff89978b6968853ed6d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b795d6ede826eb157fcae441612d1861f892f136b7f15ebc5918c1e57a7a27ee`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c69d6c8a92005000f7b0f29454545dabfd46cbf2c03a9bbd15123d5e7637960`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `552a97d84fb1f5ce650bf91183ec63c5531e3d95c43bfb905a817439750adbab`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `558a3b203d0f12929b0433a1f874cb80e6654a0a7e61475b1f81bb7bb4ce5e5d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb447fc976487742bca49af7e3a70f4e3a2b6cfe8a9c9004aaac6c39ac5bd4d1`.

Go loads the two indexed operands in order and evaluates strict bytewise string ordering. Lean checks the index bounds in that order and proves an unsigned lexicographic comparison for valid indices. The driver compares with `bytes.Compare` and checks recovered bounds panic text for negative and out-of-range indices. Its raw byte inputs include NUL and invalid UTF-8. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/sort.go#L155-L159) · [Lean model](../../../lean/GoLean/Sort/StringSliceLess.lean) · [Differential comparison](../../../difftest/sort/stringsliceless/check.go)

Go 1.27.0 and Lean agreed on 11 boundary cases and 60,000 samples on darwin/arm64, with 20,000 each from seeds 17, 2718 and 65537. Go passed five independent fixtures. Signed-byte ordering failed both comparisons of bytes 00 and FF. A nonstrict comparison failed the equal pair, and checking the second index first failed the fixture where both indices are invalid. [Reviewer control](controls/StringSlice/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/StringSlice/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 11 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/StringSliceLess.lean) · [Comparison](../../../difftest/sort/stringsliceless/check.go) · [Control](../../../coverage/packages/sort/controls/StringSlice/main.go)

Previous evidence SHA-256 `c8c37239570cf955bdcdef8dc756335ac0ef55ce5504e45605bc38d4271358ca`.

Previous evidence digest `7c6f3160372a29d65bb53a7a263151fb155faaf69889c0331bef0c55feaabfdd`.
