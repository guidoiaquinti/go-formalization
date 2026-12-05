# Independent review of `slices.Repeat`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Repeat.lean) · [Comparison](../../../difftest/slices/repeat/check.go)

Evidence SHA-256: `7584f21d09b34a246bba7caf53843baa057844ea7060be100dfa4d1defe0d813`

## Independent review, 2026-11-28

The source checks both words of the length product before allocating and uses doubling copies to fill the result. The model specifies the same sequence and errors, and the control rejects a nil empty result. Ten boundaries and 60,000 samples passed. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `5d1b93aadb9611b4840f0d093f8501bfb8087d5bd4a0ae054b98f12671222479`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a60e61c6aac95dc12c84a7fb5d7e320204d955c87c3b530435159a3df518e424`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91cca78248859270a59cfbaf7643c8d385f5954ba391f9c9602f15a53e8df415`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26ca45c1a34b248243ab0a13c1e35386fce5941a24acfb8e84308bfdda520023`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89c38a73135c509fb635b6a6a63eab9ed23f040f1bdf481d0d556cc293dff8a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9a0c71a1ce0bfeece46c0881d98beedfe5859ebdf4c5112d20d1b89d6d50c4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `201fc8c67867f032fb9d5ed134220ca7a138558fc2d21faa4e7f072a8848621b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d71e6ffa79f7439d0266407052083a52fdc58cc3016c77b514a385c044dc5360`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa93cc95f2b72109678c104f97f94864762089a079e3abb9045cca1ba0889d4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91cf2f4f841d64ea3b93e3899fb8211f84cd97ebf0d7a97b527dd822d9395d7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `776b0f9dfa6cb88a0357b7de89e126148c2cd26a22e0cf7a815ce6de89c8849f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9443b2e0842a83527153b2d7ba6d665ec978f1a59062a4d3230cba310936d7d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e9f3624107529b1d7347e3921f356cc2455996815bb3ddd213de37e9ca00169`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f72317c9f7e852ba5c24e453f2b550d6e025768c5182950b04cab227064be1ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `504b25052203b6dde74df1f0ab6d5d7d345a7b77f64a28245de3bd56afcad501`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3304709e72b8a45a6dbeebbd39d3d41f1c86f27f0040d5ca4654620b44ef38e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6749d40e3f8992092e328f9d432797e05b38d5db98bc3c91be27043c6f8725d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c21fd21b818af32317bb112e07c4d5e0f32635b535a22382f9757424b3ebc4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84ca85e4dcff5547a8e4f0d3146459179e9281596c345d245e5e7d6a90a58f92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6c605d3edd83c35f55978d23eb22a9ac6933e2fdcb410ed93f6a52d9ef2edd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e14020fb4f9fdd2a8ee6e1ce891075c9ba9d083b521600b2fdc6a7b697b35063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `795fc3d714733ef1ea354c56110e815e3faac7160eca265e1115a438419ecdb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `729b7406b630a5c915c693425442b9cb7f2b2806de76e7c89779948ecb7132b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b7757520d665eb1beca9eaede8349762b81144ba2da94c59252086b721a67e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd36188a4eaf3b5d902dea6a0a3e30cb93c06e9950aca57aadbc6764e27235c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00af7983ea5582d2ff65d336d985c4095dde950d1299ed285e4f540771c451fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e16d96643cab88b16a7751504a881bdde6daf9f16c209d98e3681ddab57c144a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2802b348cfc826236a46abd3c726add2f51447c3b4964e70c5d7be4104d2dc5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1851f952f3267c22713385aaef78956ac43535ca65a8f020484c67611d1627c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3f92cc1dc76cf1fd80246836e43b4f5ff2ba5080aef5ce17c6c0dac714d955b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd3704ec2e6c4628c9582355fa92ec1225be572a480680a01c096efcc28a4380`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b0a01d5e1bdf254b8f678ad7963d3946ae06ec5f4d04d5f86edcd7198054d47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60e8fd18265f8b31907945e54a7f7fd7b345119876dead88ddde372d285c8b3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b1ab74a67e832b3520814e7ea794a8a78e6b5642e6889bc969e153057d4e937`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f199b79756a7f09341aafbfdd9019ff81dbf1cf5e30364dd34dd8321892d72af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f11b7adc464167ddfee1d354f8e3e4fba145c5b43a41bfe9bfa57841a73a7c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a43914cb4fb3d8618b67db452ec5d15c28ca765b3c81df39deab36cb17726cb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75f950eda3870cc02e281e0286dbd3c7dbdfb2fa30c0371dc57c5c83cb4e626d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffe3be62c6ed9e5f57247d04eba64114bf274dea010f0e71d356b53f877571c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9883479918620ea816f60bbe513fa4012b22cf3048c8b58540ddaf15784131f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1df2eed0764fd56f5ef4eb8e30223b008448e764c7f367ef27b3dd3721074747`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ad47c27eea6b3712a18c8cc295b586497b70ee801f44734f7e3a12fc41ec92b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da969640a4a2af59ede9aef8b23447687f320e757e3a7af3491d0f75c49f3604`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c4b8ef2bbc49cee7f6cfb90984259bb48f50517c1d005ffb62c586aecf8964a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d668fc21812e429a68c3567b3470632ae77996dd3ef962c718b11a438b0527b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89567b7b012bef27b69a830049c7518cd2e675a9e1237fb77bc4134cac0f4197`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97ab4216fe0eec4f507ef963eaac1d0807bf81c99c7c8ad286732b215470060e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28bc5d47ac0d175ed0c9f0af6456a5e267965ca3279516f80d8155e1261960d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bb6841ae1154a2f7535b99c11d8092b3f5d9a5b8c2d2b8ef4ccab3e6450a9e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7585d1b2a738184254a11df9e87e4312916e6f7f3282a69d678cabd1bc7512a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61c55809fd779882c59fd713f22481e2e349b8a5a211017af5f3fb83d98b94be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fc9d7ab8ceb77c10fd365fc2b6ce59baa42328489a2f9ea2f8811172b944a33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a71ce2271c5facedf85536d77bb3e6ba443858e8d7994de146ae0e0b753e65d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `603e8221f22ce1dd7029869d66edd4cefa816209def62353e0bc2dccbe0bf57d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcca43536e4dbdb17fa00a656b4908209a45ff5bbe2eac1d19d7135448da4130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b17a3bf57783b505338898c711a964cc1bc36b8256012174f2d8f7bf68b02da7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26556230b9e1e4a320789135b6a7d5d1a1c938976d08604bf0d11c34fe241117`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8453d555e572e6ccfc3292211177f48c05913739bbed1a43165290c6ac2185fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2230ebba96a51a87a0c6475f6c38f3e0753517ae7f51ab407bfa1b7f351f1666`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07ddd4400c814963170d73fa3fd903298f72d738729e518f860fba5104f324c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b66818b6f4587affb3befa7ee973ada31e048932e12557a11524982bc23ddd70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbb2dbd3c4b01e16127afb58a0130872d1fcaf5a80d64e622dd95a5cab193113`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `749aaad73113dde8b026d770f060c534206d144f212d2b8133568666e837e6d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22114e3cdd07e613d4d664ca21fdd7a5c9ceadccb6125430f8d0666c4090b0b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7263f1509e7a988c7bdd6ebf6de148a8313bc945eff58f08972313c900dffe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4624d11b942c843b753ee72b6303494b302a3f9040fa350ed54b8089e5ab0b9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b6017ff14a877a041c998c13fd01666bd3aebe09c75fcc2f58bb87b2c59ac32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09a603863a1074ac965497316dcf3761d0f9e5de730891566dc03b15db4114d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5de2c2a75f350f56d159e28ebbd3b6022ddb64452f766e59c5eab28cd91dae2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a58e9906963bd3f888600d1a9db844aa29574ffc7dfafd78fe39f069672fab7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e506b239d80fabb03eaa9856ce0592e8d35ce2115f7bde0274459f4cca539fce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6489095c224db7356feba720e5d656446c600999719452da7fd782feb6a566a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33d59f5ee9362ee8625f6cbde3c799b6f70d289d13a5e7355fbbfec51ce42dde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5331de700ed15bd5b84536757a61bdc66bb13716b9014fc63ecb6f2afccd283`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `232e30bebc430e959a9e0c8db2579d1c52897e3b3b25749a542b0f3eeff4f639`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `760173856101d2785918bb95c8b01c1a36e47062615783648ee7c62d14ad286c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21386e052b5ff4faf2eca62214d4fa851eee4a93442589e9b5934f3b4389904b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `754477e59e5380498b053958290e6abe86fa52732caff1a8954977a9f3948acb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `20ca696ec07860af8335a073bd13417f448c7309ad056d8d75810bf5f8928b79`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1965abfe46614c555403bc135ce7a26ad1226cf66a8da7175e8c63038b97f1f4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bea18d7d9246199c02ffbfd61a37a4cb3ecb6e5b5bb58e132792d97c8fb1e0ea`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f7fa72b3583bc37a3e5b73a81d5626d88826c4bc6e45655723a70b9e3ec4a9f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c275386c30628e5e0ab244ec11c40cf097c2a9451cc266f283beedc3d61e0655`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `177f3597d74549e4766cd24657188c7ae99547deb7b121efa8b070a3d4c410e5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f5ec39b22790f62bc5384b1ee7a6006364b2faefc830d879ab361284d6443803`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `557a5bf86c119354dd6690fa568f76c5ae11c07c39079f72c7be52bd5364b620`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `efd578a52ba3b1af89f4a1289baa0ae583f8c8c8226ffd06fd8aa998c2c4206e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46f3e89d7a64022bc66ea382bf4a4fe3d32e63acf4d62fcfdf19d1ff564ffa9c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `38e4545f4a78a1b95809677772ba835846d4bd2e57a62c635bbad517ffa1d909`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3c7cdab0648b17fbd0463d7c78783d28fe3e1566a96688471c86c5f47e196ee7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66cdbceca52ddb7bcb1970ee8fe7d12bf05b23b2b8ff506b14ec36c32d6bbda4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6c1fdd549cfdd24ad827e8b75e3e36e0c0d05e0a1e0d4a71c8507861e7896a9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5004776dc56d9a267e06f0491249f7c8c514b9587839e31d9e5c42a66dfcebf3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d8e60121a0fbf12755a73d24111359bd2a1b01549727bae2f24585860a2c1a79`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `475306000d974b3d4518efc1288d98fcf783c2e88573fcb852724892ffff402c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4997e15384b0dd86bc45587d705837d1b4104dfc14d6332edacea1bb2248fecf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa1bf2a9a508142686396369b4d2023de6ddd869376b3d4922ef5c58e27050a3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d17174e9833a14f981344767b6c1792f87973c67d700b4832e65c09e3a15cf99`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be54f4a5102997dcb32edde124c53047eaef2f7a13b60e6695b2963edf18c29f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16a91e0489137f57b43e19fb4bb2af3f87ad73e6b8a55fe5f6db5304d7926051`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0cf3019d16d33ba44046e85929f99170fc12245b65981c37d408bdca10e34847`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27f5dde21e3eef5e35163c3fa5bfef7d39c08a6c04070076df98d9a6f84df675`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84d4eda1bd97805874291b833b3f872b0d909a06e3cc32e77472b578a2b24678`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91d81919d1776533bc97c4b3919e3cbcfd5f341152c04da22aa056c9ccbb3d4a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ad6c19ff9bd1a97e9a318bbb9450a36df02df02c334aee13ae94a7add902ade`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ebb9a60db6b7918671eb72acd6f53938c1e45b94d0e33e477c4c96ad2897d92e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `96ba1ad606fc341713e30d785b74d614cd22975a8f4fd765858f9f6170e06c61`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7eb4a0d2b6cf248334b061d3071305fc93f4abe61302a9f40d9c898663f0b8c6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44a75512515e107fac9788ff13ea2ffea91fec001db000bb317632b1e3e3f998`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36609a2e61ea6e3eede2619687db113748ab9d5ad166acaeed0f653a9f856721`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f18bfb2336fa19ca8c3c091fead223ebe30bea9115e1bdc0c460f863a13d11cd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6c84d285434d31dcc646a7469ab5802f34eeb62f75c18a79a16481e383e55093`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `837be0e6d55cfbeba628002bbd61ea4e70619e3f3138491df39fafa07441d7f5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87bea6d355dc37ee96eb2e69e673730c55367266be3f778826a4318dec162877`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bcb7233cafdb3ddbe0df9f7c47edb53a887e635c25fa722a4825a629bd94b1db`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69f2d83d9ded4f2505697e4e5cb131a0ddb2770462c9d114e5575c1a9f4b2d2f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d5d178fad1765e290bd9417d2a69737e2da050f481b05f05fa21c5282431da7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e0b70854445ee05703878ad003873cfa102ed54530ed9305312770384d1bfa1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d98060f567631909cdd9026a27c8e17a3da4fb86d16082e9d6a89b1d06663c7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `acabae6fd7a7712656617061bf7fb508cc6f45b3a3acb171ebec7b264eb262bd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79e01be00d91fe57fb7402176fc6b38b93b7b0e8b9d12dec302daeea7ab23a91`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e9fc52609f6768873251c1e79b866efb1b3dcf7e3c846fdebf3eefa2397f30b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e35d14ff9d78933dc334f65c5b6b0824e7fedd8ae32d4b3f580611a73357bca`.

I checked Go 1.27.0's source in `src/slices/slices.go`. It rejects negative counts before converting to uint. Its two-word product reports overflow when the high word is nonzero or the low word exceeds MaxInt, equivalent to the model's exact product bound. The source copies the input at the start of the result and then grows the initialized prefix by copying from it. This maintains the repeating pattern through any final partial copy. The theorem proves the repeated sequence and its product length, along with both error conditions. Go's nonnil result and exact capacity are checked natively.

I ran `go run difftest/slices/repeat/check.go` on Go 1.27.0, darwin/arm64. The comparison passed ten boundaries and 20,000 cases per seed 17, 2718, and 65537. I ran the shared control, `go run coverage/packages/slices/controls/SequenceChanges/main.go`. It checks a positive repetition, both exact panic messages, and the nonnil empty result at count zero. A mutant returning nil for zero count fails the nilness check.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
