# Independent review of `unicode/utf8.RuneCount`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `0438ed6b0c8efaf96625a1e5d40a91af9f9604b35ce5be089830c312866996ac`


## Independent replay

Go counts the ASCII prefix one byte at a time and delegates the remainder to its string count. The Lean equation for the scan follows that split, and the registered theorem establishes equality with the modeled string count since ASCII has width one. The native control passed nine counts for both entry points. Returning byte length failed three fixtures, and counting only rune starts failed five. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L434) · [Lean model](../../../../lean/GoLean/Unicode/Utf8/RuneCount.lean)

The comparison passed 65,822 boundary cases and 60,000 cases across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed. [Comparison](../../../../difftest/unicode/utf8/rune-count/check.go) · [Reviewer control](../../../../coverage/packages/unicode/utf8/controls/RuneCount/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/RuneCount.lean) · [Comparison](../../../../difftest/unicode/utf8/rune-count/check.go)

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `6d59f3f48b4da5a3ae8bcba5a3aab65bb0f45350f673f4edfb40a25b477a2dc8`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b149ec9d540d9235348c4625516c5b92df155e941ea86e2b052d68f524091061`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c5d1e61190c162bf5c76a2288bcd29ffff30383e1f83e849618a3e0292192351`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `49a99af04520e66de2a2c59b4b46ddec0e6b589adfa0c0dec0c1f70d78fc6d26`.

## Independent review, 2026-11-28

Go counts an initial ASCII prefix then delegates on the first non-ASCII suffix. Lean uses the same split and proves equality with its string count. The scalar oracle advances by a decoded width and checks both public operations. In the shared nine-fixture control, bytes-as-runes failed three cases and RuneStart counting failed five.

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 65,822 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `9ffec823e81941a8b86023d2f37eb5953de15e21cd6b4605b07a6a48eb4d2a94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88af8c44296e247f659e09b27da69df09f127e5faa5a943906340f4856d06df4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4777d8f0f0c5358066c49fd2532c1ce47796c9287804d18bba9d1d0505e831b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1cce9d977464b758945648b7ca3ef9d91fc9102604127542835a89719aeeb99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `266ad12d972fabb7372e049c8c50dd86bc264e1628dbb0b59aaa30abd022aacb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eb7a06a576a1f2e83367eebc175ef53bd8508b076a314e86d45f7e09087020a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b028460cbfd898f23f7a001e45936ca50514f3603349c3400fc0caf0ffd4549`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa2c656dc2bd799df2f5b467eb5e12b718868a4751e0efe3f2f7d61c39ac0bb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7562de70e7077389287587aa1421eecb1db311f1163aa1dac2760aba233ae0e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b6997085e40ad5457ecdf2635deb960c76a83c5a13bd00daadd60f7dc93bd6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e68e87edba0a168e3726872dc5f4f54b4fee424b28d5251db79bf5cde3435e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55ac6d8b89ae701ebe55b8a568a4c3ec9b4ce077ee8ca468edecdb1e9199fa26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d69e1e0c5f529151307b5bc6dcd0104e782cf4ca19b780164ce61157a20c8e51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1ded8a3558146ad6ce931a97a921e0faa9746243ad8bd733e4b6076c19ac807`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4104bd632426d5a670fd34a1ecc6c4d5113fc6ba650cac65c33f04018471830`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc0854d226e75ad7ecffa0538eac38d16669c4f955e29ae6c8c8896de1f08108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf22fe9a0a5d6dc986277b2255b397b214546c2bef6fc165eb044e093171ec94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03ac0ed568aceea945853f30da5b449f39faeff7fd640a2f8f56d2abdce9819c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0575c79997ecfd09d2065dd7a533172f74a5112c1d47c2372d232d5a1cfc6dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53e4903c421f2c9d7bd367eaac6d12717150d012566b6a7a01464964299d2029`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5e7a3a6042abbacd8abf58210932333748a44b4cbeb173dc3fd24edd0536027`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc303b89d038ea41bd5f56028110c4971f0c3d9fca2983eb52521ef2cef2eaac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9d5ba45da308384f474f965c3a4e80ec211185f65b2f5ca006ceecd5921566a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c44ad62af04ef20d4822efb34d2616418820498ba743260da5e8b7ea92a76c45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aabb5adcfa9ad02c925e10763b14f1511cd09afc06e42233b786c44d3c0a8ed2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6770a1b6c21283ae8af4818b596681187c6c9de350467c1e519612cb1b29e473`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb47257eba56f29776825c4106498f3158ee53e835bf819ae7dd3748059fb48e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de9d832bdd52eaec8f583abcfcf585171b1eb0ea567ea9db16f8d3f801b9b66e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4adb500510c451fe7d8781270d105bfe035cf47ade47c591f1031d64e2afd64e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72bc42eb3af8daf4e20b00629772dedf43ce10ec14fa8d87218b0a1913de4bba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4034ec18a88df93b05640da3ab28ae1c333671033985b0e9bd7d5156602be77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30d10bbcecf24c7da8276f0b0fd873be20ca463c0ee96621ffeaf8fc274de751`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71c859778dabfbf1ea64881f4e39a183531b97003fe156a65e5171fe5cf58dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `440a57e6ee4b72a6b83eff22723444d76dafda25f8d8e1526cfb9c2911bf317e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c355db5b6cd5ad7530729c3e44a92607e97834e121c446e87a10411fcbf8589`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c78b881a8f4ecdf34b9d9f8f122ec9fcdcaa7a9b2f823d83950860ef9b21bd40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c275a374b34c9a2c623079cde61d262431e2907cc050cf16b89196a1c9c6922`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a87a9f9eb3f22891cc4b4ccb585d7ae0964bf4c8400963e44436a44f5def1b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01662abfca43cc5541632af6c00250d34fc9a6e064d369ed3e49e91474b74641`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de08249514cfb7039c3f0346bc88c9a55eb12d212bb33c463524b90fee332323`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36624b6c49015aab52605948525bf5c218ba6f748a88114a48a8f44466ac12b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f2576c73267fa932ad5c887f3cfacbf9c86ca58e091834bad07135de7f81805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9284d5b89e50fc64de07040370ca8bda132f50a1a56e06bbf0b4b32881d4eef1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a331add28b09005c27eaecfb4f851cb5c26467878e8dbc6ce0fb7700eb13d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceb2b1585edad3e28f3da268884099d7e8e8a360414a56dde863b6ca911a0e12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e518608d7b36ee611284419c3dfd87d2e5c899e69ab3d331a88be4ec0b04324`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `455221bc5aff4bd66d08ced6acb983448a9a01104abb0f08239c3c170b200f85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46a4eaa02428b1dc3fe6bdfedeba31a3094e0e62441722a6efb9647827ae9d17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `748d85986412d3d332f533a0289440c7fbbd58dc30cd0d06df1abc1b0e04ae57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d897e8ebbd9df773015d728c6750e890345f0a6dd8ab436ca4f45c0b394c4ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e20d66ffcf591fd2db1caea9968a9f268df0360b0b75a66daa17d527a62390b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7491cedaebcc6ba5a916313d4b18e01ea446171e5b4a4ebf2eefff7386a1ffc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac98a25a049608c62d584463ef6754d72b8be6f812301a44aeb92e6364a0e87c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22f726deda89303a3a6fd4a04b2a227bfd86446a3884b6164d787069376cd113`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c927cc5ff826010b28c9116f4d688c19954d875085046c279f897183af989a50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12fd2a5ec914017e1b87f5c137b17a580c5a50192798f1c7209d0151ea23b305`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fcbe6d6fbca1119db578cda2a75a3caff7ed85590f69b780d0d57ffd63074b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8ae4b1351f233544eb0baf00b20c68d68e4cf58c58f90b6cd23d51b10dbc1b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dd1bba51faaff444c6c2c4895b3077d513285efa6cc0f8efdfa93f705bf0c5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f113ad2c8a2572fa36d759ba0c9d3b0552309ed533b77e57d4425999aa2f45d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a23110c1854ac63722d23ff705d5447e62cbb5be6486da3a2d7ec427079f40a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e80e10a75c0cce25f07bb24a8326deecb603a3a2a7fbaa8d03547588d94a30b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35421b07353301420d8035c5030baa3b2facd1403c30796816004b9a42aa2e11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a3f3106f2b4d076f2a1620de6348430a3179e771be96191d6458355c1309629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eede194637cc9e00f22b6b1eabd320a4967cdf0943f8ba937f9dcc284eb40ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29c72fb4fcc8078a1450230ae9f935c6d024afe7d95e270105f457566f179bed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89887bf9d0b5aac09464d80a24787d0badcf5e40e2111f7439ef6c8343e99341`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ed325f56501da72512e81c9ab8cc48d7fb0c722a7fcaf61a5ba6bdadd3dcfa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68097eaf2e956339e1e48d1b4849f00c5af6670ecf2117a6cc4aa6b4495e00e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e7700aade7505604c16e7335b11383f0c3b9efbd3c0f37b4110e840edb0631a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b7e216564252be67ad1323356423f8d5182f2e286bf03c42ea3707e10ed3051`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5816c9e58983e0838de5b1d0fbee0dc580cc71e86904c6fe512f6e331c3d24b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9af46cedd8d5be579fd3439b2d867e36359c5374cfa3249feaa8a935b933235`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ac04e8ab9e9a5ebb546ba3c750da5a4dd41fff3fcaa5565b3861fa2047c1863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8c146590aa286996130c127b0ebc93825516ca68625bd5d300acb8c4f4517e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fec1ede5f9eb95bc576862488660e37647a294f328c784c78b5c3a44a09a306`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e49cb381ebd5cbd10cf1370a4950f3863eee92382574230619dbbd124fbcc24f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c622fddc4fa2fa72a58c32e51a4a0d2be888d3a7cf33db864852ddfc5262287a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `383bb057b4335f00087e4d5ff981d4410426c545198eb62e059a343fc07e5f4d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `31b5311a8943111c506dc943aade1456c1ccfe012954784537cfe1fa1e3757bb`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e707b8b54e5ab730de416b54206a217fe1df407671f17f21482913e306c42662`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5bea262acc097c30007d2a8be1d8aec5f5df792b28e913278f0c9d57f432b0a4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `71c36183f92bdb5071156cd688163adacfd23a12436d02d9dbe87c24a297d05c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a30f2f327d6bf9d88266a698f323881cab3214c470cb2382c9e05775dcdac68b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fde67f9b315054ec4f32c2369809a8d46707d09c04457ae19c588e138a38e420`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bad65a1649a78fccaa2360b37fba46db39ba3bebb4a4b1849379dae89c9ea178`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `240245a7ba6e0d176cae393ce4d756578d81370cc6807039c9bb9f26b614a279`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5dc9e6d81196d1ced26f625b9e3a8eef77687eba52784784a91ffe642f4c80b`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d88aca886d1e9d48ee0502cc9bf913303b109926484cf00579f8ec081302c30`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1d6209699cf2dfba86427b6987dffaf988702fdafd53e61e1976333e48ab5cd`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `77750bd9e336f43cd44eb4e852b5708e8f85aeffb5afec5433cb1b250f6174df`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6a4265c72d0a3183858d6f085533ab04d7c3ba44d4f3574567434bec3e39382`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92c4912eb08d92ecf7ebe592a962e3602efaca1d120655f491c4ab0fe7d4ccc1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50c37272cee3bda33f0289d103aea6aea6b537383b8826e25b5a5a1e5f0ba60e`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcf5b788a5d68691cbbf88fb67e8e361cf5d3f45eda8dba1de72674507ed2b73`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a4799dbea6556394f722b67a151def4fd2a598663047772d7a6eb98b13c71c86`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc5f783a0d19bd898d2f504e08ee42ce0fb61d41b29bf0a648f90f21f4172444`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9be69f1a4716ba4b705cf74d7b6387d893677ef40b51f292c47179637a7dc792`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93f3e83392eb527426635b4adef08b57f6e5e9659cc09bae98d9d1947cbb47f7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e452fcd8deedfd5ca3a6ee5c3ef318ae336c230466c4989aed654d1959b390a1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c56f2288c33569bc005b81b6be20f3191ccfae46daa7fd2d2f9f615661847d1`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5790951c813873e17496ea59acfece5a1b6a02065a9da40d87441fdfbf3da59f`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f1ec6900314642fb5320b5a64f44aeb2c1504d5af8761bfaca89f6222921243`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90446d8ad05751f160cef69d7b8e15672b9fcd784f14f15b7c272793acb76ea9`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aecec1cadfe8bad58f5cac46883e3e34a32650177498af5f1e04fd04135528ec`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff24f238a654ae64ae51052fbfeedd322e5db8082da9e6b025ab466e2927591c`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03699a156f09b5a51cecaaca2545fb03ea6fa7a13905dfab9173657a9daf8550`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d95caec2fc7c6361aefcf5c2da0ed8ce866fe4352bc39190503b247a58c28ddc`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6d74fe584fdc012b9b5c97ac8e2e7866635736d8c80d58fa7b455f0baa40569`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d2c84d4e8f192c5025f9f26bf8e289c6c0630b9a0891c42c33956bb40c241cc5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d5d91250d5d38be5c5bc84f4da0438751507f1f963084dfa20890d26a94e6cef`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a8e59429ae507017bd7ff7ac985ce2c850c4a5e798abcb00c6bb09beafcc6b47`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0834062609feef37fac4cae0a02de91e52b761b1ec2544893d815086ba623cb1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3ef1da8677e65d526ec366fc98221bb5e219679e443fd5178ce6d3ab859ccf79`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `711da94cd00ae68e1d699ae5607006effbdd4291699660fbc3cc0298e517634e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7d09c0703714c393003579c8a33359093eac6fd64dfd49cebbaf07d512c48026`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f3b3c97ecadcb42ed631c03e464b1f6b87e022b39a6272d98211028cb1314acd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7a38b3b7aa9a576159960328c4096ec6840a4d7d2e63a589b21fef766536a817`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bf389f88e2215e1a7b0286c10bcb7ee2477f6ce81e6d4f117002fc59444098ee`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7c78ee932b81173287675ca12b3e7f79e91c1c02f4b2ccd7033b6d51d2db99d2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `45b478d5825a1d668b5439408bd9fef32218965a823fc8a878f284537df2658f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `173f717643a6eb32988897e4bb707d877f2ffd3653104593edb6ec984c7b3b06`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bd9211de41abd745549d965a8aa7cee26ececc3be715e5667c7af2b2ef68dff7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2c60f09ca22b99d5914180d0b54bf79de09d306a4cc2a65e68201bab96dc3f58`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d98e5641f68edb589886f8033929b949f35fd5fa2b250fff77742b5c4b777b17`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b6a2898acb9625c9aafa31827923d2af8287b480c656a4328d8969ce070ba497`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ae2556136b19f71e1c7827e0389adbefc145816823607f2c4e6cbc5e202faeae`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b764432beb1a2d8f7f1769ee7739907f7f651173fcddfed71bd8fb23f11fce0c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `51cde893290ec386e07d5a2ccb417a60d76e468b4ebeb2bf6c2ba17df14b0f4f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b95559fc5dc1643be3a640c743e3d819d7968e14416af515d77ed8ea7ab094d0`.

On 2026-11-26, I checked the pinned implementation's leading ASCII scan and its delegation at the first non-ASCII byte. The model performs those steps on byte lists. Its theorem proves that each ASCII byte contributes one iteration and that the complete result equals the string rune count. The width model applies the second-byte restrictions for overlong forms, surrogates and values beyond U+10FFFF. It advances one byte on malformed or incomplete input. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L432-L452) · [Runtime decoder](https://github.com/golang/go/blob/go1.27.0/src/runtime/utf8.go#L51-L100)

The shared driver directly called both Go entry points and compared both Lean results with an independent arithmetic scalar-width oracle. It passed 65,822 boundary inputs and 60,000 samples with seeds 17, 2718 and 65537 on Go 1.27.0, darwin/arm64. The reviewer program checked nine explicit expected counts with zero failures for either entry point. Returning the byte length failed three fixtures, including a valid three-byte U+FFFD. Counting only rune-start bytes failed five fixtures, including the truncated byte sequence F0 90 80, whose count is three. [Reviewer program](controls/RuneCount/main.go)

```sh
make diff TARGET=unicode/utf8
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/unicode/utf8/controls/RuneCount/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `62b6863d7c45f91e5bc9f1d99e8816cea0930044108da208a13f2e811005098e`.
