# Independent review of `sort.Find`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The kernel covers the first nonpositive comparison and the found flag under the stated partition predicate. The additional Go-only probe passed 48 native-extrema profiles with callback bounds enforced.

Evidence SHA-256: `52b60a75536a83f431da1ca6259b4d7e0491e23654713ebb595bd588a36877ce`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Find.lean) · [Comparison](../../../difftest/sort/find/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `917ada9bcb537eaa41a0a137d1a56b7b44cd3c20a7aa4c43c627f9f7bcd38a2b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a1c2c05ef035756a776ae136bc511787ea2f4933481f5ba42026df762a30fd5d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8a54a2d578dd9024d6555d50decc3c35fb0185aacb84db7786c632f723db6e3e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8a8beddf860b6eda3440a110a15ff89ca275ed099f1b60dddcf11f4db3a032b2`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `939f7dd6b2a8225f0fe1129d47947c89354fad2b2676904423ead1627abae13c`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `915aaf9fb2cacc855a4a808ae98cf6bfe8e0102753cc358418dbe3b8ba8459ff`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f68c746ef8067f4e5a2e6b6baa89ba80c4c93eca038906a64c2150d1c3947628`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7672f3bec71e79fc04edafd5d0e605857ad6e78d468143721f6352f6c83ab6f8`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `f63640be9b6ee327554662def168a4ce2dae01e35c323c87a9103b716a14cc03`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `f0d6d9ec73e624412c5d56d4745806dcd710cf8c63afc5e03e53e59e6dc561cd`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `002863f47ca34cbc01efc077c091434625ee8937620d3b24df8eb16804fc665f`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `0ac95a8e4d41d9a0a03de449342eb2fc6e0acb647658d520c429f3a67e33b9f2`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `53f9869f37880404f6ef3b805c7762e93cae60c59ec227302000342e79d8d75f`.

The positive-prefix search stops at the first nonpositive comparison. Go rechecks for equality only if the index is in range. The control rejects omitting equality and comparing the end position.

Pinned Go 1.27.0 and Lean matched the independent oracle on 10 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed six cases for this declaration.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff8b5d573a52a12abaf04872f00b66f94d18ca0a892b09d1ab673b806b1e6766`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d410a134bad1e02a197e49598d63562ad827a383011c4255b0c322582895cfec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07940173fdd56ab90156e83be0db3588d36273145d6d53962dbc95defbde49e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38ef53b12767ee8c40f6396be9e430b00b4fd569a2068960fcbb9d6a1721ccbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f79cf3222aec9861df8175fd10cc530c3cbc900263634f3bbda1896cfb887af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4b69df75d69f4ec34771b4dca5219403c08b7988ceb00eed6e4663acfcf2da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f2c117d1ec93422bfb0ab7e3857e16b4b12fd47176f6419475f510817531770`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98c3f93da59c474633cd2e91844ab9a3cdcbf8c7abc05c58810c73082ee4ca45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3f2143846b8fb792a7089b37cbefc179f8344ff8eff9ea66bf52ad0d52cb0b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7150541ff807c2a22a2e9f68c09eb53d6cf2c9a0060a6eb038438cc00ffb1fd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `260f2cb90e5e48a1f550f53f9884b3d2201d26e8d6a8c7cf789a7d3b18ae55aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4891adfeada4f397105e9db170b95ea7a5f3e1895fa494f6e0160afbb4711b23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a270bb48fb667905611f39714b6e5aca3dd602fcdb0f8d5a52680bfa12b28900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4fa1bd7c90019f491273f69c4307f8b48aa5f11ebadfc92a68001a82ab01978`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e31e589c64ca122f67d81e1140621a3d5d38f83fdaeca8abcc94c6bca3aa0c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71ef6bba4dbc3b84fd370ddfd83f13daa21ecf926cc590b9ff589c9720780c66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `323d5d5e2a18c0ad2d627b5b4dd7d0501daad46e320e0f79f6d628b448c1e2b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7f92850233ae0c9e1989dbcbdbebd212de2b74f97c270202f78e294cd16b2d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c7a5f092f9bcf746741316ddf92ff72354c04ca1a55a97426dd5ecb6b809f82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9e2e85f1ad02e165efa9c7666115dfc30f3748c163f42d77a12a5cf94667d0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24fcf0e294bdc488e801aaa813d1982880f7c0fa1d09f2c266bb82ae7d81baae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `928c395a438bcab4a1de6290974d10f6f887ffc0914a98d366b6735dfce43e3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7da7c1c8d220bc3081b9c832096f09a967240f6f3150e7310e0b4589ab046346`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd5f7f110aaa111c1fb94a483f6b238c91c8fa48a80a07c6b87d787427f92486`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39ae6f619530b558685fc4864ca3403d6995e767b9fa748ce4aebc14c04d329b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `778b4c4edd6a5c250cdd94c104dc7bfc8baadb25b9aa0b8091e48dca8aed5d53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `077ec5e9ffa11e47a8d29e6c19f8a8c89f563ca4d9282f13fbbcaf61ebdf40fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `842e25c44139d1eae643dabe24d7e13fd7eb8bb4ba3ac77703476d73bc324915`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50956d2b7e083e31436ce68374725dcb71caa9fdb10386a7c4fc0bcdcabe2e99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f31a9be08de9dd967e4a59b8b8968080d223660688668b0b743da808e962813`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7336ab8a8b693a3c6a28fce3be259f8caeea9b91ea73c4e0e11b6e446d372435`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b05cd0948cdc56ac3cbe0e156c9f0777e42880dce7b979d7cb4f21f157c12864`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43864268dd3ac48f8ecbe42df7aec363319bf29d7e6d6b9b3e7c5da117e17809`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dda0fe97df371c8572911c1c8fe9cae4777996ea8c2660cc31987850a33d7bcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de0c4cefdbb1d2da8303da3fdc050faa2c4de838503fb2ea83c9739f8ecf8268`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9730f5e6cf6809d6607ebcf064cddb10f977d0633e2decc600d21cb6bb3d4e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2c7984fdbe4450ca4f422c0421fc1ac41498ced983ed697dd76b0a5c8b5c01e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20f76af3c420cacea0a86d0f273a3ee9e7180a9f9044db0914317c0fa1ab0f2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26f65f1b0b3d76797987eca26dca01e13be834f5dee70f2e1444afb07d041a85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30bafdf4adb2d28ea4c86e46ae7a804faea4a0e25899fd8c903eb51459aeaba2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d35046f493a0d9cc325a61c21905d996305af678c2b204953ace8b4b8d3550de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19446a15e50d86210923621ce514b4ae6e85b3c55f53cca9065f5024a8a4f01f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `882c69e570f245de873918937224a499e8ec8a1e3b591aa36541182228d43302`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d37eedecff220bc0158d42017693f6bba376dc5b28e5e1f1e8b9b61b0ce37ee3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f79f5f8490052e39745d35a4080a9dda81b720b5d239a8c33dbfcda33f3b2db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a335c788a637188be31bcd20f3d87d58f7ee779bd513fb2496d14f0ec4514238`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `711f6eda3e9c20b66679f02cc25b63694e0a069202e2390ba3eec8c35391f159`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5d2365f384d4c71101b0cc2f16c32f5229b0a62c379a0c62a75b4347e9328df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0add4c94a352432e3a100079e49b196fff3590bd7fe1f89874d18f03a86314c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3c5954645c7e4a5d2ef189e371e81016bfaa5d4605e1a84eab061d59cd3af36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f52dffcaac1ba315e0fb82479aecc078d22f3f97fdf77560570a107df5786c57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94a38b53bb581fe9f2eb281f92ed8bcd6bebdc4db0c2162bff9e44925ccf4431`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4d9ca8119842e7b738123a5b1b7877df13f8214c87f537a2be2da041b176035`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `207b8c19ef75bc3dcf2e6ac21c4037eef41d11b83873599ddae160bed553084f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3451b9719f306e31e8a7b67de020dd75a1d5b56b8124241c68d4cdcba517fe8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `222102f32645acc1074eca53e96d375c4c91be6c8a04895b0742bb93adf7e7b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e12d15e3e7bce782e62b7a1f6ac609f3d03230ffc1aa369781f440e7c96823b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b84bfc642228618f2e204e6d2de63c10b6293b5eee3e507c2845d7baedf177f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8062c5fedc66c853b5d0847529e09d62b70da1bbd8ae4430806be1fbae85a665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c047964ead12f3ead5cb973e701af4bd483c2ba76fe852f9473a21066980f67b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dcac2099cd9dc77a7e97d3f12271ccf435e7a13f87b367bdb365321025341e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `088ee69ad55d42d86207ccb592e20ce4d9b1161fe81d43ed19907f41276e6244`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a9766180c96bb8ae35436b4a185aa83af7aae4f14c5d3bf7238d3771316cd78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc10f8df020e13c87b8ecb100fb7335427d9732e6a839aff29b1f0c094567a83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `193fa2bf9ee4f010eb1b4a9d781df44429f6bcbf412943d830eb9fb6b4b998c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a4b7e189f1cfc8c09fb0c29636fc42bb5130346669284446420309eb893037e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6df40242fea8b3719a723db346713fbe1a314f0a1ef9cdd759c05eb8fec17cbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2914186276972378edec534fd841335a00d52e8d67d2894dc647c8b29a23e89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f11336731de39d158a29b8fdb10db831aa12ed0c7971dd3b9a9c2314b4602ac0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70fd840b1f51a15d4f64aa309373ec5f8e68b037c316da4931925c5cfef0704b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f97f035f043e01ee9439167c1906ac1122645c58ed8988471cf6b488415dbd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `888aee2bd04c2baa26ce1e359a0fcda87e43e485e28b31dc60de7cd4727dbdfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd2d8c6db177bebb6601c77962671c2320b203518b9ba0cd619fb5fabe695678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `187e02e28656af362b23b1983a60be3cb9c3f9cea351f3e5be55bbf74e018470`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d62abd31538868cabe531b14e66c8e65e5cdaf34e4ea743e608b1bf9d9fedde`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a349042c48825e365cd71a7936132562f9d90682227c0d9e251a7dc1228781e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb45d96f6bc0a13dcfa076d09e19d8643955ef936f9163cdbada4ab8aa89ab5b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5f6db465699259f53a91d8f3e0a13319c5a5091f25fd63e8d8c9c8d2fa0512e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9c18bac0cf9918a09ea6bc7cbec9e605494ead8f191deb7fc8cd967d3651335`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b3c88a36590a7ac3884491b107567c6e36c9de1397086eea813471c0d070fc7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eba5c5b50ebe441fb1a1548a8d137f9878cccca5d737b3aab6502d3f1c2e5eb7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7cc48ac3a2a070f9d94cc6a59b05cfc926d0875e218fe14802ebc7e8eafe50e3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3226c2317cc897ffbd0396bba3cb16352b56c187520d01b7ec56320b320e8079`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `634ec89cb905f93fc23cee6b163b7dd634d8bb718f27fe22b1c121d62e16a099`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52814a6f45f73b9fec709ac1f7b3a5ddf04036f3dc3f4a18557f556a99331a1f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `354eab0b4de194a989a235777c08e2c78f664f9b0e098cdb07e904406c9251df`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4344f893482b23c58a1672192f17983f609274817b1f083b98eb59eca2b5b4c7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `660fdf8c05ef34bbed66f00f621da8b6559ed2332f8b7cc209c6fb64a8dcb63a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd211a5d2e227b45cc48118e2f56e91b6fedceeced30f992b0faa40eaedc9a91`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55d084dcf84642fbc7d7d6734e978fdf9cecf397789a40d9c4535ad650287489`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fbed532301e1ea2d89e9c1085a7b08cf69bbdda0bb4a0b1a92e78bef28c03886`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00ca22461eceea7e01ee16c036fefd434807d5fd03b0448b292f3ffa9d5c91b0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc77b481a3978aadb462d307ed7efe9632ab9e8b5339b371bb248e77d3cfe28c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5972433d002195496dc13c6fba2eb49bc0bc4b0a200693520fe53ec6f5a99ce`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2697e2514808780704dc12853a02be0c4d687e991d6f565e985e1ca55e1d76b9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a048a333cd1f3fcfe18f6eddfc0d5f2264580ff749f2f97b46cc7bacc2b77e92`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6cc4babe3579f9d1a67137524e4d7fcd69565b66889b867f4c4f78538061f093`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a171838f492b39bd82e239828ab9939b573192fd55d2cdc93b4eea4ac5c5533e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ea26d1e296e34ddcc20c0479a8c054456f374745992a7febad4f9ae6c2c6837`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de551fe47b50269302df8a00edce7cfec6eb6ca1eb0f73634c8fbbc9e07bf46c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f1d319142ff97430739e60a16c3b32198c55c8935394c791d21f674c9ea2567`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `031d45048a973c7c0f07e4e0fecbb2fd1381c47b39918b43c10cdd4e09ed58ec`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0080221b43ec621cc6f48552be098254abb82519794662c043a67bccf6861fe0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7122c66a5e54eacd75506936a20a3ec390af6340e608266d00a12f75169539a3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59d35f66310cf0aa8a7f28df922b0751b1e2d6f9d10bcd26f6386fe268f647be`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e757aa157e5403e0d8424d1857a099a750a26d72dda34ec9b60d80d36dbc1435`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b0fc034596db968ee649485ff483c64fee3ad0a10d65488076cfb2faf2fdf28`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `adf7f961a919be61fe0361e8f381c2663686168dc61627162f09a72f26933c9e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `31cccb527c6b0eba1c29f3c99489ec370d14d4d078a505c3ebcde502a3cd4836`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97ef4a4543a9ed711470efb736a78118e70d975142c5fd34b74263863a39f406`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8669e14706b46caf0cb03b03b16b066e481bd5232548fe64ddcf44d0881f7a99`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `40ffadf255871bd8d007e36d7ea1af2f0033d7820eb6fc4f0f2516339841517a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a539e35647866eaae44a65423893120be69fee5adce74170ab17c243baff4d08`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c115db2dc8690b56ea6bbeda25f6eeeb612f3aba18bbd0cc8e9400a03a4a6c2d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd97ecdbfc1d36dd2026f8a56578b6e11fa2408bccd6c9ae3ae57a5a2193ba34`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a3cc488520370f91bfb2ee0b2669afb1f6aa6cfa49fbf94086568ac8768e7d5f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55048eed40a1a89dfb1dffd2efb3e596930c075518fe835d37d3a0d0ad509061`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1787f510b7a01843b59b35f2d57b933b14a1e49c694ebe1c38e625ea1cfd1388`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3c2489436fe4260b7d07aef8785114d8e04a5e437b48c05e7b4b55866310d43d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4e66bcc21ad0566be45d4cb5426abc2c366736879a861006289bec643bf78f66`.

The source finds the first index where the comparator is nonpositive. When that index is in range, it calls the comparator there again and reports a match only for zero. The short-circuit check also prevents calls for nonpositive lengths or an insertion point at the end. Lean uses the same interval update and proves the returned index and flag for normally returning comparators with a partitioned sign predicate. Go's uint midpoint represents the exact sum of two valid nonnegative int bounds before halving. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/search.go#L99-L115) · [Lean model](../../../lean/GoLean/Sort/Find.lean)

Go 1.27.0 and Lean agreed on ten boundaries and 60,000 sampled sign partitions on darwin/arm64, using seeds 17, 2718 and 65537. The Go driver checks callback bounds and both outputs, including native int extrema. It does not compare exact callback traces, panic propagation or callback state effects. [Differential comparison](../../../difftest/sort/find/check.go)

All six independent fixtures passed. The control checks the exact callback traces for these fixtures. For a five-element search with zeros at indices 1 through 3, Go calls indices 2, 1, 0 and 1, demonstrating the final recheck. Omitting it failed three fixtures. Unconditionally calling the comparator at the returned index also failed three fixtures, including zero and negative lengths. [Reviewer control](controls/SearchFind/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/SearchFind/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 10 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/Find.lean) · [Comparison](../../../difftest/sort/find/check.go) · [Control](../../../coverage/packages/sort/controls/SearchFind/main.go)

The control caught dropping the final equality recheck on three of six cases. The theorem concerns the returned index and flag for a partitioned sign predicate.

Previous evidence SHA-256 `f5e498b0a8b450ecff85d622da28c3e0f488bcd8ddcecf96458d124e344ed551`.

Previous evidence digest `4930623461c0420397aaeb739bd61c8fb36b08d26aca826a0eee8f8d2cc532c3`.
