# Independent review of `sort.IntsAreSorted`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The adjacent-order theorem was checked against an all-pairs native reference, including empty inputs and the type-specific ordering cases.

Evidence SHA-256: `12ab09cca4f9a1dce2d4b1451999c0a065c5b574f20af8520da69cd9d0455738`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/IntsAreSorted.lean) · [Comparison](../../../difftest/sort/ints-are-sorted/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8f1086dce34a5a578e4456a53d3d7d4c23d4cf40dac24bb6eb5e0ca517350538`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a27733f57d1f13ad8d093aebe764412d8186d7207b66bf1755aff1fd3212fec4`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `66e0e6647966abbfa81f1f4167cfd91e0f627670bd9421b61fa7b94d34b7056e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8a740fdebb236fbb547d929b775a757f4baa50228438221041db44e02fdb14de`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2c61510b45fde0cabd1b26b81728e21dbefdbc9aa662521c375b2147d9ba8348`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6791d88edf8936d49d9cdc39bc784b04526c6789381f9a5c7766edb329744b28`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8d0b16b4a5ef67a47be1155d18bbb23005ee6617b6cbd9b9be52c5c93e369608`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9d38b610633418f497544f06c2f607a7ba5cde88309b751113328100d03b7ed5`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `1657d9fb1bc142b18b7fafb0cfd3667a50ef2b8e844a9f345f60a70ac65896ea`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `2a2627c21b3ee4fbee18733b9fe8b422010f6d224121a09079b17d1b8f266f60`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `0cd0b63062ceb690decd69e2617f82edbc7bad5f76d223f061991c66ac8bbbb0`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `2e8d4ab8a56e9b5963cd0cfaa37c6e90df70cfafda6f41c08fc6ea001e4a6f98`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `7ee0334ee8f5c51a90d82c5997dfb21e5cd445f393373009a7a928c472f1df88`.

The pinned wrapper delegates to slices.IsSorted, which scans for an adjacent inversion. The independent all-pairs oracle checks the same result for the modeled order. Equal elements are allowed, and a strict-order mutant was rejected.

Pinned Go 1.27.0 and Lean agreed for 9 boundary cases and 60,000 samples across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7b55c724b0977b1e4cc128c9ec6d40d271a997ef5028f38d162112401a80e70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `768d792633964004a461b29035895e66ed1b9255577392015654c6bcdf9dd4e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7e8996f6c629fc4ce7000432cbbdd51376c19fb32f6e1d8e2e94991f5b59e97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c70f938b4b21fea0f15dd01bd9aca796d6570da1cbe69f018c6511e1b704554`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96fe9ea2f1698bd6a017c992500a0d0673f270bb4b2e9cf51df0973fedb739cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee1ed294a8048de2b8bdde65d89749357774e7bb52755ba8bff6f7a3e7d43e1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a32f012989b5f4ba439e8ad610aa4746bf1869c747bfeae50ba80ab4a32b4b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e6a14ebae23c5b1d1c53fea7acd6360f1e87a90be4fcea3b6bd5f8b7823719b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76730df7345e5a84c9f805b7e5f8580aa4723d37c0d5d7c1e35a0d4bdf600256`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bdce8de36a44f9aa8d56182b8936e576f42cf57012ebe60a36677643b2b16cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd87df059b4f466d2d9ee06c73a69383339aa741bfd25be7a83682df2b4b6c00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ecc65460b1bfd4cd4dd9276222d7d0166d1c2ac5672fcf922e2a5d7fb03fbec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2a177d5df88c86d1e6f01335d6c8d008d9b69b88a419836865a4ef34ee83017`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc00ca962d6670a66b51d66ba64cc3b87738d0249bc27d4b76adae3dd6e8e1dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6facb36e29b8674c3218974b40a4eaca2b4224a02c6cfa3a7f1fed1ebc1c91e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `273655f67aeec40756e319a9935ea37aa536db3d9b7a6bb1f541da8440780fbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54b16cbb84bfd4948418b3bfda6092cbf6869eb2fc39ab34a2e69341f5a4d38f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaaf07f80a60ef8d2c716282bc6e2bc67300ddd0182dc4ff6b1ef62be9970f39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adf961fc86f3f3efb4ca7c2e239b9aa1b49d2f932135d13b3f47fe11c445f805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c051f74a4ce0f67a360b29d637797913cce508572f56515ab0a679e133047dad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb35cc1d15a2a244a5adb17a655218871ca28b516acff0f2697d13ec299a415a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8775861adc2f83ecfa651fae797bfed73e76d2ddcbc4382ab473aa17bca91145`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4445d46b85bdb05d4ecbf34f33828aab07589791dad5244f1f3d21e1ad7de33e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c89c4b6fa0bda8ba5a04ddcc351437ffad311ce452bb14f48d3f75765cd59160`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4c8ea85356fa97acce4903f9bfbd93bfccb99e79a032a581006262d9a00572e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89607a1ab2462142f9f93756d7becb6737fd74cdeb088ab1e74231dd4500a50c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `516c722f5710c8ce8073201e9b0a0eca3b09651bfb2c56a9dbf68d7dad93c492`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fd8dc5f6dfedecceab7e06ca68c8e08afd605b9bb5a38bd09fcab93d51100de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0044569ff954235eb976137963359fa2e6eb8f16b0a9f5a99ab58d35e96dceea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14a2649778baaaa1bc55e16248c09db3d9bf02f3b10686c238582b3dd01c3455`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daa67f0abaf51ba6d71929c3b07ff927a30964327ee524c05b48dc3a6f0f5c87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45b716ae1c9a403ae0cc127f753470c00272f1626a77c597761bf4de9c8a5764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da48cc85a17db4217e8326c163dd1229e4569fd04ca105d77a3b4b8d7584b66a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5943f2d3e54aa773ec809e0cb3eaa80c704db1600b251a73e7d4a67437381895`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e79991872ad446a3abf3827e0cd3620405931c65dc39e661a6e059cacb54687`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c351b743b6367374dae3fb04cb247ce7c47000ad75ec780826039b316a34968`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d42066f223aad883fdeca4387d158e8cbafdf78b977e97ffed38489877f7f3bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3afee6f25743bab941ba3c37bd0f74c085874132385166f14942c055aca24621`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dead0be382fb986dbd1ed0cb0ed0ec1c47a9c5c4dbdd3039a3fc4b8fb7e08c5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c9bfa7e50e3471eb18aac9cedff3c335c639846272292c4b2985047934d2f0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c208e849ab2b0681b5d1f739267775269ec61df705a2e7ac952c5bd34d8626aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f93fb821a6043370ea242a4cc04a0d825f84ba9cd3c3f3166844318355eb8e60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48df611a779bd7b8c1a6b951e8a4d6f63b8d055c9768036189628c08ab98d465`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a0b256351f99329b85d948e90bbf3565ef8126ef96d16c98d80b3c852ae0f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44e8d7773ca223689a669675c3f8000904f1fc5c65af1112927be97db51c6cf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `423551fab0e89c83e442bcb4bddc0578e8caeef951de5115739310e3d5dd6e9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fe40a57c752aae897095937c8ba1871e5768a74d95fc1a67ccb35c8cedb2671`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b9e4651ec756128e360450e657b38680402a7d2b38b939778c86170950f2bdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c4e45f0f3589cd57bd466c6fb7751aca38fb64d21d304063c3e3a9e785216a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d679a4487e45bb939577bd2946ca6785f691bd75b245214d0ee383d03a47d90f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3375dd3c7bf93eb52be1b6939efe6703e483a669da726caf6af01ce28a409b27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75f26acc77c32f7481e8e5e69f1db59b4b59c43963a598ae20340c8c5b6472c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3097bbd61a87ba52879628c8c04290a42a0381ca15ddd889695c41ceba1433a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f2a8afcfc66081019f428c983635c2d8bd0aa8614fcad6ec44a5cb8b275614c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a51e11c01181c29db6c96636b408322064a0714fdda072269f0180307014808b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07d2e06356caa40ea79346f9375195238695399f69b0376e83539f0d4c5e0c2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d67af7038218d08874589531a052f0f8f44ca2c731f8329bb6eba3702de16379`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd4a1a73a631b2104ecf48caa497ec41e3e1e1644ecee8f8bb089149ba51ece8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8778a1547ced69fa954a4fa28985cbd20e34f0034b6fa9814fecb33149549cda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15091e4d0c03ffb0a2107cdddc003924c19183e6746171e87d1e18ff160f295c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d86fa8411bbd71b3ef9d2176991094c9e2ec3fdd51249b77afafac31f39c5bf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24d897235b1d90dadccb0c6a20ca68e6fa4b3459ff517cd2c3fec75046014b55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c174506a43dea48a665cad1624c3bc8f10631b52b574581d665df470322caaa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3438cb0e2b4ada07bdc34f66376dde2ac81f7e0cc57bdbe8d6d803f63fa96b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccfb2b69bb30693663b2d433212f1bd8921c1bdaab4bb0a700afb5752fc88b93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3a960a7a9bf27e363320fec7fe57773ece2592f951913f1ff7d29f3b5d4c163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0a56ac77b10f6f6dac2bad014cff6678c89a04c917dfebb6289b0beb25f8444`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9849d8923a1b2fec920672f1b32c595cb006f3f316202db78037680e7164e90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a076dc6f4fa6de38e828c54bb6b79b98fa0801d9ace70ca813d65b9475e7683`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c79e4615d0ffb1b1fdf667181cfaca8c953a9b352a14e16ac2f8ef0963cabc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14bbeed8a5238070b0e1071c605849895bbd1bdbd407560ea44374f9eab11bb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e181e39356055705edd92639656b04217e5b1bc4afc6c05bc70076610cbd5c32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6d6ebd133443eb9990107a0a1c6a885a4bad4460525669acb6f527b10bb5535`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e520fa1dc37f2aafa85749201b3f315248eb8eadf58c7c648254f8103890f71b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `121d5a2db741c4e3c7f64dbf6de192937ac4f7fdd94fd65bf65e6588459da72f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f0179c28b2086bf2d94924125412e13d92d1438e656faffd00d1532fbef5da5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68995dbb9bec765500647f169ebe61975f85d3fee0f4d80b8fe2afca91cb8c37`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b75f609256469c0fe6b28bf5a3871d79b1ada45a32e1e57acf3d7fbe2905b42`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb64fe45f36db8bf1f1e7197746b0a8f1cd41e3bf807f8d362b41e374ac7416b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `13d3faacd32f6da24803f9091bee0a93c27471f8820341bd82299d7a49b68d8b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2f044f3cde9e8bec65b28e533e3b2bba322bc5fbfd74a20e6c1e14a3649d939`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `61b4a91f20ca38e9c01a925214fe13b9cc1d8b4decc669b094794a45083cf93e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24149c0f1662c38a702182ef685bc7cf4b9b09a8fc39838b5624990fe8cba426`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b2d5744f2fe9d2cb182ced38a6edb0238dc9689e3f33f07c7c6ac5d0bf9c401`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `04e0da5cfc0047029614558c41e8e14ce35156680cfdc9b922c2c6e5621986db`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1199eb3164083482408539726e9c82809d3d57e86479c7db0399026f80249e0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6735e1842d40ca765acae7a719c1b3fdf06fa336a2ace1df57525dc74ec2616`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `837befcafe6c1c5468f6da3c6b463f8525a33b65cfd4ffe9395c0e85f72eb00a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `123b15b1bc1b4098844d1af4ab6951a84a1024e55689cfdf28a0e141bfb14472`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8565578d16486dcb04b21961c575506e353d13b898bfcccbb6e0d84c32555150`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc0e3424a00e775813720a5918e8543abca97c80d0952252b08192db64d40f40`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `31a3535e2a406850a767583a753dfd03f0bca812a1e16823b376a57a823fa7be`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89beec1bea2ae2e923349f37288fe711f0a4889f368671b619b7e373fb555766`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70bb15ef957ed769b37445aa11394c0dacab8e27053e0952714693b9b479f8ef`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc32529b77512eb547f04b3ceefc9cca4a18024bac432d7a28d865c332959d8e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5fabe426a4ca5d7d1f65c4e08e82621fefcf757f152e4c0d9a35242b354ba754`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c33a675f85f507ee06940a057a0f9a81aed76e8855196acfd5212f4374f75a9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88c9510b113d2817d1fb4287efc781990ae1a486d3740194654d547add1a2f81`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3baf6842e83ac0cde0f5854de6990580203a9269ff5f2e6c68788fc4daecdb5a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c9abe0ac64ee89ad51873f636a4bf12d38643a91aa45722d6364566c3bbdd1a4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fbf659a89ffff2628f64863e3a23fa40e846e84a58d8628253d6686435575bc2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `787711658709fbb681e3c40e74a97d3853eadf84146890c443f38020e154f2be`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd6555420a3fc60683ee2925d692778749776adb43de20ad903f397877bd098a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ced35f91e46b3bde3cc20f29f24dcd90df67ee043b047fc3f4d8f51193361420`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63cfc965dc76aad30a29a09a6ce2794532a914acb3bb8d2ea14c8bf3e69b01d0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `65fcae3735360a26448782f3b107d2a27aeb82f940388d2c6f41ea0f031cd2e1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17be87fe6c9d243521f5164a623e921938d3e22b221cc0ba32373b693398a9d2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8aec12e840bf92f9dab93ba5ff5016c7ffb466e5e9f7ac28294002e718d3fddd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc7014b0a0b7a0a7daec2731f098199ad4b728275445d428e7db873001d975f7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46599b1777f6210739e1248bc4abba487105501f04d2f2c3638df87cd06a8fda`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be0644a3002aa82f2b7df2838cad57896b06ceab038ba6b890cf259a8cd20ee0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cc5cb5b546b38a9bf118bd89bf12f6bc89a5b335beb7cbee9416225dffcf51a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9c26024f8d051f3b43ccfccb64b1b85a80b33fec539ff66e3c256e397249d4a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `daadf664779a8b3378dd76a9b6fa384a81733464b182d229b08480065ef32e5a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c61886ac6f01d58201fa7005a224ae48c96b792e0c76ce6174066d6b2cfbf250`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5cf75e3b94b4b3dfe641272c383a9ad516d27c09b1f617a195aeb295069d5cac`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b25e46de67d4dad9b7182d50f644b1d33e434628ff5078d647ca3393ce1c541`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2313e9fc6362406d4f3ea67b41823f852744dc1808971580fca8f2eff6441589`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1fa4bac646b90aec1ec05702bcbf95c60ec5945c2f78d137bb3b76c8126291ae`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `adf571ae2779a6ae62c51cb2b0bbf684644fd460eb8115d3e80ba9dfc0e5282f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e43bb5532969457ddba9ba518e465c7e86ad2e70cc0bca99ddcf7df0a42e333d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6956faecd745927c6dc4dcf8494362e1e93d246675924f3a5e939ca80e279459`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `767c3b524d325e60270dcdb653470bb4489f2e4d49cee0619bea094324fe8fbc`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `58c580f6b6aeece42cc459a16c6b0f9199536511534b1f07d15c310b7c928827`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8bc2226fd06e0f1dd769d516e817a74d790b4b33de11c95cc5a2334679b891d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4e43fb45e3de9f43addcc3acd2dce45a7e914eb259113127660bbb6e6a40659f`.

Go delegates to `slices.IsSorted`, which scans adjacent pairs from the end and rejects a strict decrease. The Lean model follows the same scan with signed comparison. Its theorem characterizes nondecreasing adjacency, which is equivalent to the independent differential oracle's all-pairs ordering by transitivity. Both nil and empty lists satisfy the property. [Pinned Go wrapper](https://github.com/golang/go/blob/go1.27.0/src/sort/sort.go#L183-L186) · [Pinned scan](https://github.com/golang/go/blob/go1.27.0/src/slices/sort.go#L41-L49) · [Lean model](../../../lean/GoLean/Sort/IntsAreSorted.lean) · [Differential comparison](../../../difftest/sort/ints-are-sorted/check.go)

Go 1.27.0 and Lean agreed on nine boundary cases and 60,000 samples on darwin/arm64, with 20,000 samples each from seeds 17, 2718 and 65537. Go passed seven independent review fixtures. Requiring strict increase failed two fixtures with duplicate values. Checking only the endpoints missed the internal inversion in [0, 2, 1, 3]. [Reviewer control](controls/IntSlice/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/IntSlice/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 9 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/IntsAreSorted.lean) · [Comparison](../../../difftest/sort/ints-are-sorted/check.go) · [Control](../../../coverage/packages/sort/controls/IntSlice/main.go)

Previous evidence SHA-256 `5fb0e8a408083a56c08f6d1fae82495d92a587f52be8d44fc11b494dc03f6522`.

Previous evidence digest `6d6b138f5a1123209bbfab8e9eb6dc60f72e20de0ea9da9e8edc547902cca8be`.
