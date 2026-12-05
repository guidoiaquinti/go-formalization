# Independent review of `math/bits.Sub64`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The registered equation reconstructs the unsigned difference from the result word and borrow. The proof and comparison restrict the input flag to zero or one, as required by Go.

Evidence SHA-256: `aa6b40f64b489567bb5569ab6f929ffef23bae795aa1a5cf6eebbc283ab5e43c`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Arithmetic.lean) · [Comparison](../../../../difftest/math/bits/sub64/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `d44c8b04de53c4d669f83d0a315cc2183165dfdfee588fd32a92a956f9b74e4b`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `25eeb5883ed92699795dabbd1131c233e2d0946b9d056f75e1bff362c87940ed`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `2efaabbf26229afd7d7eb52c1c504b4a83e97e240dfc5c2194ff9b81b247be19`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1bbde7e1974073ab74f28aa2349c879a3581c84e619573b0af50acdbd895ff80`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `9cbae8a5fba620cf7c6bec8882375f94c7f6199fa5313b0cffa459a02635b375`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `cd65f58c1f0d44e0f6f89d7023815e6485153be4d98df2e251af24c7eb889646`.

## Independent review, 2026-11-28

Go uses the same top-bit borrow rule as Sub32 with 64-bit operands, and the wrapped subtraction gives the low word. Lean uses exact widened comparison against y plus the input borrow and adds a radix only on underflow. The Lean Boolean matches Go's required zero-or-one borrow. The reconstruction theorem specifies both results, which the independent big-integer oracle computes from sign and modular reduction.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 288 boundary cases and 60,000 seeded cases, with 20,000 each from seeds 17, 2718 and 65537. Go passed all eight controls. Omitting the input borrow failed four, and wrapping the subtrahend before testing borrow failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `a54472d9894015eed55fd55377b341d4fbf4f8e4b385eb3827ed8753b55fa625`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df4c272433eab3e9aea07a70051173d62fc2434b513c772cd173e21b7e6623da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d03b102ddf80530a0f6ceebcbc768c03a0c44531e6d8b5abf2a6254caf5b073`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97383c37cedf847a75012c6bbcd9b1190b22cd94a9f74ff0012b76110a73d5a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cbaa6d86bb929f7ae867333b5d2980e6fca12084be754c5547e87ec0f6b9ccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c7240808f9b605cabf6f5c5f70bb13958bcce874fa079d4fcb40f07dd0ff706`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c212c8a5e606d994b5e1e749874a287864d9fdd94a1dddf7a15316906ce8a3cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5d0cba5e24a0f92b7ffd87be8f043e661106681b0a59f14ea74a0f996fa4fd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3090aa826fea5bfdceefe5ef6cabd2295014378f48576cd383756ed74d4c11bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cce32043d4e817d03ea799a2b22843b6f93b1e676e1cdc76c4826ac044abec9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc1f334b55fdd6365c463538eb3880990b08531ad01e2cba1d99ad56f81b4c91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf3c6ce24788097348d6855d0defcf48a92786612a7183e6db9ffefab622117b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `737cfd72c49f57ed34259da50541643e4557252f14a59302c5db1ede29378df2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf86d90240ecb0414963908f1f8f3839685b78fb780f47ce29b19157ff85b5f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `741d4aa5324e244d878b99b948855e284deab907b163d272f7afd1d6929fdfb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6bc2969834260c5ffce19bef9b7c2bdf973b7e974d7f71739c8d35494bb84a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14a9dd0c568d89de618dc0e6bc843c7423cd51fe805fff3d81b36bc028928629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a629e2f67139110b0fed44702240248e20be6f0c37ab9d985ddbee81f2363589`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c23d90b35ca0b6ae38dbbb3bf29775c3d8f981876f29c60504bcd03751e730d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba51ac428a6ae1a32154a3ad99f07f4108058842048b519bb2329c5d09c8c35e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad0cda027b679e77cdfe7bba7816070d10778d8d841982c3cc83f092537ee8c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `964cd9de589f484d7707c1a3db7edb181523141d432e4254a5f2d79ae4d3af88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f493ea36190dd051cf41ce1638902ec00b3eef545f1ef25d31920f96e291db2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f86b4951c56abbc7518e78113cca37c664fb3a2bbb6728559edcbedd09e3471`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36cbd0a166ef1588dd85333d545c113df5c286248746155cfb55ea303e45cee0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e33b4c1dcb96bcf4e5328e600523210d663749ed9bd8c2e91c166be66ae6627`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f2259040c541ca93c32286d5f9ce9e0a19abe37dc6193edca077d91f8abcbd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `343d717b7036081e0c88f2c510d7c697f31676531cac56ef9068132af807a3eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5539da063f8776ab098ee98ec8a6c01da44e62857815c4316fd21f3952795e9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62aab3b03a0f324d7100bd14428150d0a3f7e4c01c65e78c647d84b7e912dbb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bad5b9afa856557ad4eb595b182ecb32f4174212da0e761c64a07d73b0009275`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `444bef8680b8bf38c154844e63b92dbaad3d0e47721ea7b814e262f02c14b39c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6b8697b1b5b3c05aade9d89eb9c9ff5bf9b67803c858eb2e545ee27e3c770e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcc45d1fa0ae8dcd379ecedd13a41b60e9a99f1355777fcaf94b0421fef39a28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47f8472b88abed1eb9e64a443f8f4b4ee7c9db5fa9c7a0681272a64e6ec29c67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73590d4f58e5cb8f45050cad402dede468a017601315fa95f1baff913d7039cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddba22d15f86a289ac9fb29306408bd241d6f48ac48a913ff948c6d800021abc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f76f6b9ea8a06be58f4f3d3cfc0ad9030af6696ecd8665ea99c07d105646394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81209037a35cc820535e2590065339fc62cd425eb23f35a41b26e8507c680756`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17a8ce5f3b32bf56e4364b56df26853f7e6554104708665c2db84f33fe37c81e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fba1473fc2489f3aa98fd1b0c1c5562b96dc865885102a89b8b50059466ff62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60ec7f7e776b6e3677177948562f1216a19741b639c4d09e0a7102c8451b3878`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26cddb057824a4cd655b4f2aaf8ba0dae2c600c402776e33853df3abd6be50f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0547b9fe63146ea0b6ad4a10cc7f69ee1a96fc733f137824b4bcb764098e48f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `575227c14040d47025da004376a432e6db464f8f62bc70ddc6974d6ddb64230d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8ec19775ac9be9a072e122ec6d6a41cef33c83b488d58650110cb6b6a5310d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbd00e90548be4adfd3d8cdc3fb7aa4e6169236363203a6caad6844d0d3f49fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b2e0035808013b74b83a107f06a7e64f892c57654ac255d249f50cb1b3c2330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a515ee601db75b754c54d195c40c4f3956f419196aedb2fc1e238843f5d3a708`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8870fc9aa81d316b2fbd7788f069941e3eda0a9b87dcb70d836f558306164bfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43ebfba1d58d6ba280a93fbc57223ba1197c9e10877621dcea0a2d87ef31db14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0dc7d6a9146675dbc1abfff01491a5dd52855d07aa127eefa4ae3056a64c6cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0598b5831c51a43416c5a5e0fc9aad6bff26649d8470ade5adcee3ea93a6f2a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1742b465112d40ba3696df73abbb34cfce77f45161e8c019759d40e0a9ba125`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1c3baa778bbd3bd6d7a67c7e0d8a0bf74aaf10208282467f277774ca3c919ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2b01599ddfaa43dde26977df81ec0d8ee4e7f57c5d3bdf293d9af729d9a8624`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eeaf0a9549b543ee1038b13b7457757792939bf6ffeadc98b139da4f992ce4c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01f4bafa578e72ee9470a39f6ba48d4f575e570abecc83bbe46cda174d48000f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d3e4b280853e433ab19cfbbb7ce9ffe845dae5ba2b670cbba4713ebcef646d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0f6b4bd77bb3817920fb3f5e26013a83334fd996f350a8731496aa9729bfca6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02357ee7b46bd8c52b6b4c12b18a29339eb6082b53ecfa054e2f7517ca293a9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b268a4ec67a6307af2bf3f7bfaf845b4b96655ed2e4733e2a392002fb6689357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0e7967616deb2f19bcd023ccf8169ea2fe9a99a2b2ddd35b8ebc232f9dd735d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `055558d82fb7b08f28619fa7ce0ed395759d2d4152ad97384ad2d578f233dc9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4d227a3c8a22089492c584b84a92539cb2a02821dd673c2a4fa44c79392e762`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a69dd46ed5107dcf6443f0d8fe123115fe5a3c1ed5c2e678a659f86f7a9cf998`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a52683d48ff8fe7a1faab526f9f334a8b44a4070105ac5acdcb4041e0b724382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c82ea62ac14e7a4ecb4b71bfa93bb1b4bafeb550ba1d88403786dd0e6b1584bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ff620dd613abd8d62477e0d322888bfd6aaed77e44d339d65a94bdd68178a95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6aba6b63ed021d28f2181444124a545ba36fb9cad09ac523ba88431950eb0cee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eab113234f8badb2d68feb97657677018e4dc01a013fa0dd7cc50585384b45b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `867e8e317224ac8da1da1cc9c8e87270d0dcb8d1430a41cfe0fbd041cd47a842`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9dcc524dc01b8f064d49463bb44a7a8a245cc0150ad0d1d13e364305f98d094`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e1b119ed20bdf122eded8e7c74469e452701484181b14536b89473d5c29ca6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e8fb8a3724b5fc5b227c24e5c361d09818a1f5a8bf5ae8246ddd2726cf47eb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd96241493c45bbd511585f10be0f96cb8ff28ce241054ec34fe29a6ae25e099`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9775c529c951a67572638dd711a0cf166aa39362608162e7d323f2c707743f0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8b8e7a812a16ade7eb4758ec141e804bc8649353b3b9b164aad22ba0418af83`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa1751a2eebcabd10df9c3c9b68b249c65698e2095e328113e32d015fa5930da`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `938dd67e5a87cefb500e023a4a80515665a983072a04e7136350aff6cecb6beb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b7aecf0745b5610cba0ea2f8c76a9611c040b4c3c06cd3cc25889c8a5e5a2e5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9aa5ffcbfee6f07b604bee2becf3d73b371365d8475b845501d291306a3668e2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f35b3e7cf6d0f0bbd9fc1df14e3dc9e462e1766785a3bee817d1281ff1d1e07a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0dde6f4640cc743f1891791ee37be7c18a0f0818e01ecfd3697121833ad0e4b1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46971bdac53a9a3e031e5775bbd553136e337294ef888682ada8d32edb611a7e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e87d6ee84c248c1527addd563e7b748b73d087d6b2bd0dad03ea2f3d8c4d1569`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d5d94944fdf4ef948c46c591b99183c5e7a3018cfad72f9ac3bf6da1035a73a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `408025b15b3bc1228c16a64463e4fc78b63e04663481f00c4dbc47d3d4727bed`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dfc6000fc5ba9c25d35b673686152e21542dc1b62ceb92be1b2f10c0af92ae11`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad613241a50ba8625b6b2aed27652d009374d95603128115c77150ca7706d81e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8732726623ed75ac2190b7b003965d4d545006acfe6af605ca01781bd6c4bbae`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e92cd892b99912882dc3c39aa9a60c52dc27611a26ae79cdc71daa8f52fe9338`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7aa84e55db25080034859f772142cc5beb2f50344f8aec28f20618dcc71a6ac`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e5b2e9b311934cb74e5603d4a5a3b4923092a4afae572f04ba29fc33d6d6a6d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `530ba72384169c6b628c4bbec1770cbb5475e7f41f0baf0c0d806d7922d2b771`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92fcfc9c38c1380c42d2107496710d985852e314e7e6ad342c10ead9819a58b0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a205790432cff24328699d3acd60111f0b863f8120ba8f9781d43efb99660424`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a8b3aa6560073e49d19e13ecd7a2aba97251ef4bf04cdb8b11de8b8c4b6e06c0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63c523d97cbdfe3e79ed40dba8d0b1c895194a14919f259753a9a9b9d15108ba`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9dd6e79621337097469e46fd45e2404b7e651eb7ea296b04187030e3d3834dd4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ecd7bbece8ca109bca565f5b996377c041e2b9143012f43d585b952a46f3bfa4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf5539846066eea03221e78b76efa3a4128cd99a8a7607811730e3b0617fce1a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9c2d13a1680c62f465c7c6ab82a2a72c7ed02507a0afc224f50f0f6299a26db`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe011c9c1b9610e4f22bf22b17a8e57235d40ea25cffc746457c287b2af28714`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3cfb5d3bda40abc40fadb5d777518ef8279fd5edb68457f5418406c266f2c221`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `65f47d01ee902d333ae9c870d291b0ef3350ddf2fcf8ae66c08da25ad3e2d835`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1bd76e80f5b46a10572dfd3d375d36b39fa9b58c6eb2c358cea892afd60d14dd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c4d04ffd0f43f2d8c8002b26d32615cc819e8831b3d9745ca4c6ef2a57cb60d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e836fd95b04244330ee263c352ff8b4858035703fcecf90f50f5ad6837cf263d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `aa0bb29e6909f9160e63f3d334e2a6151ab697cead72a0ad04639008a8146e3d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6ddc69c2d21605cd809f4afdd0684cab54f478b72ab96dadf25df2946f6e28c5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `68a5ee5a251d5ea3bd9f199ab41c793fdc25bfa3e4832cc448e19e63e69c9d3e`.

Go computes the low word in uint64 and derives borrow from the operand and result bits. Lean proves that the low word minus the radix multiplied by the output borrow equals the exact difference, including the input borrow. The low word lies below the radix and the output flag is Boolean, so the equation determines both outputs. The input borrow is restricted to 0 or 1 by Go's contract. Timing is outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L426-L436) · [Lean model](../../../../lean/GoLean/Math/Bits/Arithmetic.lean)

Go 1.27.0 and Lean agreed in both the default and intrinsic-disabled profiles on darwin/arm64. Each profile covered 288 boundary tuples and 60,000 samples using seeds 17, 2718, and 65537. The independent Go arbitrary-precision oracle computed the exact arithmetic result and checked both returned values. [Differential comparison](../../../../difftest/math/bits/sub64/check.go)

Go passed eight independent fixtures per profile. Dropping borrow-in failed four fixtures per profile. Wrapping the subtrahend before testing borrow failed two. [Reviewer control](controls/AddSub/main.go)

```sh
make verify TARGET=math/bits
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/bits/controls/AddSub/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off coverage/packages/math/bits/controls/AddSub/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
