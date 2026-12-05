# Independent review of `slices.Clip`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Clip.lean) · [Comparison](../../../difftest/slices/clip/check.go)

Evidence SHA-256: `1f64673beb2e6d0c43d9e3b0f54ea33eafee219efbfe58560a18553d255a65b9`

## Independent review, 2026-11-28

The pinned three-index reslice changes capacity to length while preserving the existing view and its nilness. The native comparison observes backing identity for nonempty slices. Five boundaries and 60,000 samples passed. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `9a29c3cad960fc6e1f3aa6f2ce9af565113ce03983460559b40e1299a8c9f3c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4760a1459f0b2fc6495d6ea714e173fbe3ebc881f84398cda3cc7ce2ae7ffed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20bde5df757887ba2cf778780591613d7cf2035f67cf2ae0caa30136403a3bb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dffdfbe74a28837147fb480c90d00ee8eaeacaf2da475a3b85c07932fde2a8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33288bbbe3bb743648bcb57b1af79284837594ceafaffb4c093e9dba21cb9a1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb693b0f4b0db44098861ac9516794ba1592c53d6287a7a869a1c862716a8295`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16ecf96e05c5f163fcf1c5ada55c47ecc0433efcdd035d8974c4e03e4b6fc434`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a68bd0695ef8e11153ee0a618214f8fc445d94908a19935418a696c581b1c8ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9740623dee81b5381ef59c6f5943c9655c6ec508e21c43f44da8825c45210f57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1b90611df0e6d5ac83e17e8b43fc08c45a02e50c09d150e918abb275019037d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `975c8a704e1102d6f6637cb3e4d9e26c634dab0572ce88b3dc631dc605d51ae6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `447bce615fefb0ea12fbffb05784e395094ef50856d6287b1c86329899553fa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f20d8582b2254289d64099a7cf1c112f4bbd73a10a057430d59f751d9bf1979`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55433bfd89df83969f577066073ef9a283457c816ef8b01e6d5dcdab6148131e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b48927c0dca336940548ffe59e34140b2e5e2913299bbd534885d4a61c7503e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b97f67f4c5c0e96131e54d986487fa313d9135dac365996fc1c46616a2395e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f1d86d4f090c584e4e7f4a447f37f647bbbffeb6f52fc79de4a6e635fadcfdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e8143543c087dea4fbca3e403bd4315ed88ec9fab59447664d8865121a6605f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3eaee0ad7ce76c8ea6ef04f540da4d4aa8c3ef67aa469c05c101da9c56dfdaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c58141c11d8690214ecff768e357d16a7f62492132bc09a1c9127d8a93fb4c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `745d1ab9c2546a512fd4a18f40abd07a76414ff81dd2c384d896271ede0bd160`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4a209873c4515f974b67bf11cbb834024a79f0dc7148e1a6169ca996cbc9c82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87753a4750318cc14be9e17fa094bd3d087cbca72494c5a8f632b69c411c4704`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df3fac606d6a0dab35534b27872737caa4a7832004e95c1818295148a52b00af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e7247a500c8d9232f1c358ad27e66f9add4c6df5d52b05d41b9dcd5850aa6e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8af86c9a07db15555f3a94de5ce7f95b630c26656b8aa0373ac084e2fa57655`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6725541e6cd592e1c973f375fec6aaa477777647fbc5b0e5f47eee05ae76f53d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4691cfc0f8b6be473538c3f81db823a2376355b5409a87403587675a1cacb48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9a77cc4ed91b4fa051e3b0b68a51105792c6f88201064ff13149137171b364b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69f9bb5f0003215f02ad125d0a699da1b41d767b49dd61424bb52be827500394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec6b9206703a2f731537d5f0203352ef29e4dfb92cd48ed8fe5d3e59f88d346d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23abfba114134a2bbf3445e400e5efe334626dfcc5504667eaba8bcb491afefc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bd3500953872f02ab3538306350fa4362bbef03de5cb52c8e3c82c945195ca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f45abdc45036da5105509b228297bd93335b3a1673638804cae65df4064c6538`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be2a2db241870be6ac433d2b20bfc08a35d6035cc92b7bf1992bd82b68af64f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82d32aa62279a568254ae3f9b4ef0cf7d6b5c5114e5cb5b43362626eb1266653`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20bceba0852f2dbfce1a9bc4b0b0856ce1e2b36726c323e61fb84c9f4110577b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68f76f2148ee2253f365d5b78afb7d005873abdb35f7d2e89a215ffe1b4d318f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d4ae75f90d28a7a8d65be2a05f195635924e2402939f5fc56b0da262137423b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a66ae1789a30bc2a14463f6a272b213503689dd3405d0de86a37f5aba351f337`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3189687d3c2bbb08d5528a2e311bb18b22de78c2a6f1b61dcf3fa76786619859`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3348430124accd01c2560364c423c22c153a6aacfa9f913f1e5f31fc6e26637a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8826e9b0adbc6dfd5c53fb47407833567589a73a465029b76743bbcb0a929e28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f209d7cf4b1f7bb4738cc978979d2067ac0f148d7add1c6104d9c2ead7250f5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2c49f91c844f6c644e59065c7b9f6d3c4dd787a0d56ad408c801898e95e7d6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc27ae3755f3795106066fd5a5d8eec2e5c4264e7222bbeca6e3dd851d71b508`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5081dcca6215f6530ca9dc72daab6f43cb81c92c66da556f36eedee4c0aec979`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b392cad2a3c414b0db12dc3079719ce8c38b4643a5b89695c7c14d9e3df70d90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddec245c2d135c6866c7757bb28e2b12987169fc0c64eb7d79fcec25a1ba0967`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08ec7be81f1bba119ae853d29c7a6b3b8b2ef526a0e10012c9426554c719f0a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2a481061f55616d933a983f021e871f8796499bd7c5119e52ce301421ab7cc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0f9b4ccba679dafbdd5cc80bfc442201691a18b84ba345b6d82ff82901f6b20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `547149154acd2f8111c277870ad02dd611b15a9fff17f259a2ca2a28da0756f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1842504346c7bb6ee0b8a5114fe12d03713d8084c4f9edba20ab805db24738f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eeed5e9bda9ed88cfd39f71fd95257e437d44f6f7cc39191f4ad54095871090`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d317cc53dbbe751dd0c04e3d4bacd1c40e793e28943a320c7f4f72d54c3b2398`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4009c849c979b5708e6eb1d5d205786a2db1b29d2160c8174bc5366c1f1dd50d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09e808b4e5730a2d21c047b643942769c1e6f4359ead68dfa0a81ea457843227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cdcabcf97ae1ae0db00b15dbf1968bfa5415e28525298dd2d7fcdbf62ad405c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b133297c6aa04bd4e519e34f0e29df219318c84bcabb17492848b645a63037d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57a66931fc467a0c3dd234c6ec25d76b7ed4c44953b8445d2fdf467eabf4e08b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca1ebb9e0a870ab7beb7ffd741f692dac12c39fd83abc3f1595738a9686fad7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b56661de92f327bbc310f374ea2965d7e18c25087888e2ceb5b32f2325b4dbca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae8056f28d2ba82b4aa52f964f07a53107c748e6be28f16c564e00796a78dd80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c85aa383fa321f941f22ed003d670f1907adca1a2ac23386a8d2388bd2b9de66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e3b4340e83cf8e8782f3cc6e9f0ea781ba721ab3c79597f52446f09c240a156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `119bf07e0e7c9dd287f173f0ec30cfb52f17a35f6d61284943e54f45bae14e41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5055375a5e1a906b452557746317beddd04df0cce13059e9770cc2543e42f81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdcf6f4710e7e0403a0121f189ce3eae64892778a7300907d5f385a4c5858f09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e757f13e59fe079da25b7047d2cbb1231dafaf0a6928eb39d11dfc982a7450f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a9878d2bd2e1461527117ba2b2d10ed17df5491b01153a1ecedb3e6ee16b2c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5292b0b41e8ced3ad1eaa1c85ec82bca07894e5265d15d9556bd8dafbfb1a2d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17ba7a5491f69059e006926640ac82c7c9362cc9a1df382025bf4dd3b63648a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6fab4fed94973d0a90cf1dc038dc6f19a0a4e7dc83e550cc400c06e277d8374`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67a2c5d2474f52e737b90964273af03917a5c3d169a7b57a012b43a0fb916322`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1629205609868600cc2bf4a7c393f46e6fd0d931ef0ff2645a2893b772426ce`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `501d1e043bb613f1fe901b1cc2d1f1f88163245955f3814ea8785f59c23027af`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e36c9435c6311bf8d4690c3080273772551760b48683055f9514378f3329c02`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `395bf3091227f7fe1d251b30732758ceef0f3f6014351b758e7892c70dfdf197`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb1598ae92d6889ac32586f5a1fbe2a740a1b95118d2c62142b8c243e98cfc71`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e09748727ae19a03023dd3a4eb0f9b6b94339b3cb827b8e09b2f148105ca0116`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa3c509a55cd9c8ed17096105f1a7df8aad4308b535209fd352e44dc4a72199f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `86054fc3b8b3b8712787988d70600d0958ae97c4ddfd206dde0e200e05bfe87d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `161b5cb84738e67af76a15241578ee4ab30dc0c2a8a740253f772717c032c051`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ecee3289d5eb82264c03c8001acd7e01bf111c4f8d4d9d0b7988ff90856165ab`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `01f43978263058e0e68d674b2621e5dfb1b76137b7435a438b4a6ba5d725291b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `430f9a2f569cd331f6ebcc3460afa29dde38c1a3efd16011e65c06299648ec71`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5f60e6c397073df2dbc8392f52eecb11e0259e6b8d08958b01fbb8ee659424ed`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f9b991a12e0c3b677b98013b736b0f62505ad66416a9a0f9a7ae26b74d235c1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62d591eebbef9f2c2dc052774acfa23056c5d7583af0427cca5c6c69a293c890`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bbd1508775969cb280aa3de46dc8af5dbb32caf298bdc804eefe94626ab4bfc6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e735a27fe7955f8a074861b08762bdbfdcc4f50e4d09a65bc7e855e30922cde4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f23eef8fe23edfaacf24f503fdf9682ff6698f59652983b7ec5071de41c2014c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce6055704fb7c10ae7f588dca2ab60e2560b70171ba87b3bd244e919d6acbeca`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53a6e8ff1e02d3434a9472f86e0f16d2958b8dc68234d32383c20632fdd85f22`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f15a0d5623d7c5797e1d025b58513845caeab00c5b294d23e1a26e8d32adbcb6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1513f8bc34b1ce78ecf7e965c8a9ecf9d8d83d4003b05ca04f597f7ed9029ccb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `735b4f077563c5c908556a042ca03528d7f787e42154cf926959026b367fcd3d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3982be64b5529696a518a53ac42a54bf1a0c49261f152d94caf1f3fab6c57f1a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f77e6eaed64aef10febd3ef6bb7ffe708869102320fc198b4922be8e6bfd8e4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a26a3bc48471c69e68801ed1ec4ef8fa162931acbdda844bbae7541a8f88d583`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96fc676a57d32177ed82b42f38b6ea3407f24ca279ab92e04de6c65bdc7cbe9e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `61ba4c84c6043d6a95448c0f6e2f9029d4bce574772173820352a1f029f72935`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f6d237ad6aa09cbe2fe6091efe7e686a327a079f565404eb58f3774436ca294`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e742794058c51a88f583a53eedc6fcf91d94db44d91ba9b7c314b838e2fef2b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cb0964218c718a43aca8fe8b40a1cc724ab0819925ebea31b9b884cc5244a02d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27f566970d3889e53517724db71f61746927719ebd42933e9dd87d0a9103b3d5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d99ea21074e31602c200a4db88ea1f5832de59bc8961052c071bf858b18fce0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d3de31296a1cbb88ec288f50c453f87b898422063187379c548f7d5dae9feeef`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `75f82d0ccbf397d194be2265d6c3addea4533eb81817d8b0275d8c35cc50b028`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d92fab561499239df5755464bc7dd2aac6a77eed2e20b79f3d79a99086c19394`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `575fa4b838ef05871b552a7928f58ba72d78306e949143a899e79ee0980bca1a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c47112ee2f28acee28f031b4d155f576b907ac3b8e7e5907e3be8eddccd9c7b7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f681cac9ec072c8ba3abb90e74c9718202d5f2bc4874d6a101a7a07ff2a3f0e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de4febcba511e071329ceec96657ca717448194871f4a3c62ced98d32423f970`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f53d0392523ebcadfa78642f0b56be3b416d6c2035e00eb519f7b228ec2c315c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b1fde6de6f20102e643199b33bd4090efbad4cdd99f78691bf88928a733be2a5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f03024f8bd6092581f100792c2bd382ad94a5ae033b485de4a325ef698e76ef`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c7bffeeb1051f71bebb9b74869496f326e3e29ce741934435bd37f7e8c3484e0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52b7b5f40608589c80ca8ccc4b77e23dad13fbfb040bc0f685c43a8c07d6fc56`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a0d9153861259fd3e5c82c0b852b281d4ef063eceac6f78dcb1e39bc9748bbd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0f21bbaca6cdba5eae0764aa7cde4ea8b74f5cf99178fa688d1edc45ca4f3f5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c82b10d89e23f942068c4623d7291f4b9549f04ebf68ce4ec56a53a53721cae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0926974936dab247df6d263913d58b5417e8913566aef02a2f88f8a64d02a04e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `501362fa196b1816e33bb744658e8f3c789c5e0f6509434c7fa8d88b344b10ca`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e80aa0d99857b15612155c1840e3ef7bd487fe96e2d609500c044acbec1ef43`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a002d7d1a239501b3089017a0a7243ddcf80c366c4e09c9f8e21f80c681f9c9b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d72dace7b6d0488b4ab9a980961cf215a79c9d6df744ec8215dfa4aeb397e0fb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `slices` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c2169debe343afc51e17614db65190e8c1d956de42153de5b246c8e1be35e5ae`.

Go uses a full slice expression with an implicit zero start and both bounds set to the input length. It preserves the visible elements and nilness, sets capacity to length, and keeps the backing storage. The Lean theorem proves the element, capacity and nilness results on its slice-view representation. The Go comparison also checks the first-element address of every nonempty result, including offset views. The proof abstracts backing storage. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/slices/slices.go#L432-L437) · [Lean model](../../../lean/GoLean/Slices/Clip.lean) · [Differential comparison](../../../difftest/slices/clip/check.go)

Go 1.27.0 and Lean agreed on five boundaries and 60,000 sampled named integer slice cases on darwin/arm64. Seeds 17, 2718 and 65537 each contributed 20,000 samples. Go passed all five independent review fixtures. Returning the original view without clipping failed two fixtures with spare capacity. Copying before clipping failed two nonempty fixtures. Returning nil for every empty input failed two nonnil empty fixtures. [Reviewer control](controls/Clip/main.go)

```sh
make verify TARGET=slices
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/slices/controls/Clip/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
