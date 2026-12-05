# Independent review of `slices.ContainsFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/ContainsFunc.lean) · [Comparison](../../../difftest/slices/contains-func/check.go)

Evidence SHA-256: `ae029501bc333abbdd4c48d320e702db198dd8e690c7f6888cf90bf4610e2810`

## Independent review, 2026-11-28

The source maps the IndexFunc result to a Boolean without changing callback order or the panic path. The theorem and trace comparison cover the result and callback count. Five callback fixtures reject eager evaluation twice. The differential checks eight boundaries and 60,000 sampled scripts across seeds 17, 2718 and 65537. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `fd3a0597dcd15017b0e7fe26fbc1cb23de1a66c5576a0b776f64de17ae646d51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03e81ebf5b83e5f6d8536f0e1811a4622c09aadce1680ded5485e3732b366790`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9043cfc5c48543a900f9ff79f053a9089f15f8353843238dec2b73a93c85f8a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d92c003ac2d9581e3859837a8c574b5e06cda0075320564891d5ba7a5f48512b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c890645af912720d14bedd31784d3921ff3f188007ac9993f8e37793de058b5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58772261e7746744ddf22d779d86b0fa60be75911dd8ccb8bcbbe77a1fbb0da2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fb9a5f3753c4a02de9d611f56f5cf59655bad6c6a5419ef371b503384e92a31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `072fb1a2c51bcef71e636e8e0134072a252405af4e9c1eeb1f93564a301efa41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c108825ef1deda994990203507160be37993ea7178256838d4d086c211775861`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `549ff50abac803b89301265fab7fdebdf7535d5c33997416637675c239a3d45a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf4f62e937e91b53b915d772df9f67060fc5fc629e817a1063cafe48f6777230`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8ec553400e54eeeb067c795ea20209453410aac464d6edefa35bb9329ea644c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48bde6fb2c7236002ca8419e46d9973ca100e13d07adaa267265beb97ff3dc97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63b4a6bc918cb5594a7f12a67ffec26efe2e88829272020a2c833b04e80ad348`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6933e2995237469b99b9809deed97d6178205ad3432a6fc0fc2c9fde8580bf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9aa6c8acb7a6cc1a458330a96f4720d9a6b1bdea1219086155d59e1c76010ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fc5762609f52045d4a65e129a1763d34e135cd906cbb5b1862b2b9a8bad0e2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75a1e3d80c21c04e845fa4f86e5cfd170d9dfb37b92e74325a2b0dc1e9cfcde1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ea275e43d0fe0b4263ea4f0e43f712227a4e52b4294aeb64a8e420bd5eed9ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b2908563b9765b5c9b824733be9a2c4749adc29ad320abc34dbe8bd827c247c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5d43b2afc861bc02fb3b180e75e5ccbaf5d10e54f1657e1a0e618ef7d5c8813`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e94f4be6bf3ee6861baf5da270a64d9e8d53b799d2f58b91fa2404b2e8a45080`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a299bb8c355604c2432303f7a9b7b87f05f2805c8a9b49baf1aa6ae355acca6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ded0034bd53c1a806b15dd30d664570cf483a555eee33de1e74fcaadc488d924`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43fee93d66da083c2ff7abbc42e9b38106d163f68ba0395aa67b15173b0d88b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47bdc43abac6e806d1eee7dc96818f28d6249017856effd6eb7e571fd0293046`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9850d1609e872b60a59067d17c1ed98032cb45ae2db01677431622aea042fb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f894b1b0ed6ac4ec523fc141d1ba99776821b9aa0798e4597ae612a37759e11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f786d6eab6a452d317ccb3d107582c886d1c6c38a236de0561831e27c851b86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce4cc1e11b7a58fe200ebbb7b580d2ae576a22f8c07f77f842297e2408512ea9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3a4fe72b9b764deaeafe6da279f758fc18d47881799c05c259ce45c57ed0f9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f5921dded5eafd6358837925e7e43803ae1a1a9521632eb145c4aaf4115a1fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56d5572f826eb0d27c22d36fe11487d6b4c148ab23a714562c9514cd0cd53d20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc682ab304df60c8108c5de980702dc377caeb86fcdecbd8c6359dfbbc6a681d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `850f45fd93e0430e98da2e56da79f7b7a42ddcc4b6df5336a03cf1936fca1757`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcafe764c26c7e150febc5751d46c75a54f491a1873ab4eb36505ee0f06b44c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01676532c151453f904d64fc2a52676111270d44834c1680371955993cb212d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f5d0c1ac7e277c002b1f5f52220242754d85ed3118505a3dbc33707f2f3beb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ffc8fe00a619be97be3f9c10e29c8a4c511ddc19ef42c2ff095846364a6bd58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d626dcf3441c1672e85d6568395bc876c84a7b30b3d8087e40a6ec83ff367f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4715eb2e240c681e1afdd591d6bc6a799e6a1291b39d6f7efff817af487bd45c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36f415f89190834ee11ed02ff0ab3772ea0ba7de1a3d198d24d5cccbde1125b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a77df24b730b9ba3c3e9070768bdcc86c0d6665d4496eb5d59413c8e65b76e95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41d78482cf11f69c78f3b52d86be5e71a74de474654b79f29005764f218fc902`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b486a6ac4fc06e29a6a95b58ff0c7101992169739b3316f84dc5bd2929a0d2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1bbc6c31ef0b0d61d2f6495e6a0b699597cac26a8a6e4c606b86a35f1b6d7b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9e289235d2550d0b13856c1e064588fc98aac340c6fc4e80160eface1eee2df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7319e18b8e09d5713f5bbe19ca2d913b6a10ee436103e952750373c44cb98470`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bcb4e4e8f9b2343339b88b880eb1c1de87331fff76b8a6bff3d9b9f7e34611e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `161cd1413d0da221b97c236e796b6d8c08ea0b08cddf00cb00e500f662445815`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2fde08959a6e7618b859a5d61babbd288d946e97c4aef958f2296b21683ef95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31803fb4136262477b4bfeef148723051f0b41d4eb4cebc6b538378d37827076`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d957bf4adc47c4fc3d935ea027b4ef9420cf6522fa28219d2c2aabafb3b19c1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5655c8ae7cab43ba05c8e7e09aca1429c67b4352660937338092098680376e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5661190bf6ff03a8b22465cfcd1dade0c02a84ee39ff18d5e782d9bcbd0c60c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51cf01e1371ff13d93c3a752af60eff6a9e2d1e60f91d8e4caaeb03891396020`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cfdfef62e70b40a51f0475e11130f7a04130e00d16a41452d9efa2c09ad1e0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfc08d03a8c0c580dd34afa52d968b586c7ae7c88027e8d5677d882ba8910a77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35a2f0ad1455174c3c9dc0405f4d68d046420d24caef0117a8154f594d130449`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99a8a1aa5943b508f939415e4808790ab9c51a4e894643aa3ca4ed4189c79212`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `073d5088bdd87ddd07f39ce08553a5834312f9d7423b05a165c640d691ac51c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fa3df9e4d272370785281ef328063bcb8c9ded380e4cbd0f39920efb9f941b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdd3c6e373129db5f6884cf5744a92a996c7a66aee1ee5541f15db70faf492e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e59ed93db5c1164b4fc1c41445585741b01c137f326a58a8667494ae4b1f5ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb75376ae56cb1b665ba3080cd1d98c7c29026710a79b82c00d6391e3681cfab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35df2b8f2b9676eaafa3f7433fbdab97cf486578f2bb669d400eae325893eb20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0794cf24dcf26d4fc9d055285ea888df9864b32822de7aaeb16247dc7a887f55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a82fc5cf75de72ff7135b4711116adc134c16ec5e3c4d1faa20750dda04595b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5c1bdeaf9ed53759996af9a93364a90242228e2a2263991d3452eb645b38734`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96f3e5d63453716a1346f5c7194212eec785f409004cce8531d9d47dc254d951`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9eac7794fbcd1755107f5f54afe8f235dad808af43b3000d2d9a4281b30fae9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31602948126e75ecb3f340bd09afb8998df53108bc1747ccd49813b32731e4db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96916fe2a5e01235afd457ba7482dc1b0d472685b91d97d8af7458055add1551`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72e07ad879d7738c37a31c7901e766a2d5bd75979a917ecc3c2ecbddff741b9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82fa4594706483fb806aa65741d780711485613af8480731e262dbf47cc3c9d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9c4c9a2f94cc5149c264f81bfbe1f8c6e12f6258a8213f1e95e0651857554d0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2a8aa81dff21d762066555a76230b5b53bdf98c9660d2a23e08bfa884b89a9b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e355c8d76ff9121bfdfcf6f8a484e3a3af336135d46f18942f75f990f1891e3c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66da2b8b417f547617c3c609ce136ff75a51156f9f2909409cbf466f30c20330`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8fb10a7be27352090e06709106c0e15ce85c36cdce8a78055cc7227c04f94fe`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8eb07b43e6edc1ee2853358fcdf5f1b0fecae2f8eed98cae7fbd0aaed8168e53`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `436bb101d3be32b9e4f9bb9726476f80c9acdc814d6c55105071ee5827d43b46`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c9a93697ae1ceb9775c0fc68533e0f5a4585c4f59b456dd564199729d7197e6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `586b4d4509b667080206d030cd9112dbc1242ee17d414501899d2748b3bdfe18`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4fbe647ada3e63273f4347507d6509042f165c6d26f46274c2bb44949420ccf0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49066fdbcee24094ebc442706204ba69f14e98344c69911ff8389609d90cd394`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c582c8ecb80cdc1fe537e4119e3fff0b4cb1eaea3d54f074238e3c743a71a1c7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c2d7da94955bd1f5f5a65096bb7b3e3b6d6a71f9b9cd903bb532a7d51ed7904d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b970f1944dd95aa35c1f12675e673b07b2920694129e06b6faa7c85d179dd0c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e42e22507da711ba33c9117924b95248d9ad5f42433afdeffc9f331be944a41`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6848bce5063c42e18a268330d29367c6033ec9b852658e7421230c73e616f72`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `025cf84614a2dea5a116b94884f01048ba7d61cc7f55e20ae9974a70d655d3dd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe46a0f43388562f789cb0b26da20195a6e4dd6184e1754436ae168105454e5e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4e5f3ce61d0ce29669eaf44189c1ae4d6791da837210b857c4e2980145555f32`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c650f99ec0666121f1947b56219df8dd2d5d90a4de7fd8eb26fb68675a36ac6c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e536c22c4b5c09d3c37c445eb1a7cdda53f887fb141ac041aa770136e4df94c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6da3964ed5bdd47f82da7f2652b5151a522244e453df6b264839e134f248cf7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e2861c034a1c731ebc73e0ee22aefae62a8b81b2423247af65fbcda6737db7b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d89d1a78dd5778d7f44de063bd9901cd547a6d37fb6f15f81555d4ff138042f6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cdb37618032dd5daf0e8734e4d3aee67c832a6225afbab9f1c54bd93e86b9993`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d21f92832708a12d14c49a25c698825e8db9f613f1f662714a6e72fcce359a8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9985278a9196419e42754ff69746f91cae0a7a41c274b9dfcfcae6d6bb6ceca0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `121ddb65fb501f33c12919177b16a4444040769ed6d9258a5989ca0489229737`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9131fa69f88c5d05d64412993784e9eb714aba1269a29580e21efe72c4d728c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `abaafcf28bf80557c642bdf44298c6f6f4cb98e0516a4c56934fb745b4d9ab00`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `22f516deb790ad615e51688afb4652f131d7beef2c0a9ffe385f5a3f57aac47c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cbe5b4ff7fbbe0a1607e98e11e01992d93b86739c5639de8456600d10cc239dd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4fe164f6ea9cd88ffd796020fd9ebffc9990c58d5301f2c84c57bc84781fcf3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b09fcdad16cac65d153e6aa7bf5320fbb183e3b20eee1a95099d751a137f7d0a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ccb9da50f0a8e1c05852a05efa3ac4284121e291d23c93e0154717974a88e285`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f072dfc8e5c2bc793d1317465361b5a37f776cc0ecc768d314edbfb3f949b77e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42e819085330f504a4bf9033b21dcb6d83a5ad26096722c87efdb9c2d16b1ea8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `015ba2ca61c7089ea0f442b0504bd73b65ef2026839cffd7f93d834c961940d7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `621d1d15bd906e1fdaa82ed237f9b221459db58222912713298bbc76fd0131c8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5047427215344ec7455219190f7d7b9e7e21fd650c4187fd21d2fa8bffb4d2ac`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3556c2d93378a5b883b0e82bb7acc82a318f089cae4c33b957e5ce928689b33c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e54bf00efe159a67fafaa134199fd8eabcc4a8daa71d9e538eb3687c3ecb847c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e34b9eec26aacf3d5dad6dd7ebb068dab1ee35b9e291905c32d7df74d90a491`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `33f265a81ec8a67544afaf21aca4c4d9d5d72aa209b3a484adc1ee56c87d8cb9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30fdc37bed2ec830a8243268f24757a2d67a4eb40d13abdb7734d4c3210ce166`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `359cdbab9fb3451c926c48a0fd44db81e39ff4a733d68ee4823e2e81a16fca31`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `38614288b9503d8bee3a3182004eacd87803fb93083fe27c6abad7c7efe03821`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a0a38a1895f07ea61b1e39cebeb83b0d95035db957d3499bec825d0aea46e43`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5dbff9d9f922255494bd7c7e4343fd9e2407fe68a3dbbbca83fdf4659ab2cfaf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8a98d101026d44224453b5f7faef23642e76487f402e71e5ece9c7ceb603568`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0d5e9db1d4897e83179000495cd461bece1bd683dc35c5f62419af38bdc936cc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `559e27f19532a1eeea45edab23e57cc1c70ba34ce8e7c5b95a54b139edc559fd`.

I checked Go 1.27.0's `ContainsFunc` in `src/slices/slices.go` against the Lean wrapper. Both use IndexFunc's first-result behavior, converting a successful index into true and an absent index into false. The Lean model preserves the panic category and delegates the call count unchanged. The pure theorem states the existential match and the call-count theorem counts through the first true result or panic. The model uses fixed elements and the native comparison also checks panic payload identity and call order. Nil predicates and mutation of elements are outside scope.

I ran `go run difftest/slices/contains-func/check.go` on Go 1.27.0, darwin/arm64. Native Go and Lean agreed with the independent script oracle on eight boundaries and 20,000 cases per seed 17, 2718, and 65537.

I ran `go run coverage/packages/slices/controls/Search/main.go`. ContainsFunc matched all five callback fixtures. An eager-search mutant that continues after a match fails on two. On true, false, true it calls the predicate three times where Go calls it once.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
