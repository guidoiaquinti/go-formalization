# Independent review of `slices.CompareFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/CompareFunc.lean) · [Comparison](../../../difftest/slices/compare-func/check.go)

Evidence SHA-256: `17f6be7949ef5731d18e27131c74eecae7d5f9012f18105f69e3d57e1aaabff6`

## Independent review, 2026-11-28

The Go scan forwards the exact nonzero result. The theorem and harness cover the first decisive comparison and callback effects. The controls exercise comparator magnitudes and panic propagation. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `66fb90214da265e43fa837f6dbaa45ab95ceaea2288f806a61767d11c3b1a4e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `757a7d6a1c74c44c63e663e659e7c764c538bc688315c187bf5b753e7581937b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59ebcfd9fdf4d98c03731939474a59c160e81012f18cded5f0116bf4dce34d4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfb947d10179e9b9be52fcbea4461dc5300f0026e95bc63e8f85eec345aeef99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6da5da5e235fea89e9d93b43a266042272c51207519bf25e097444c18a515724`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6f0e052a41802fe7d8ed8a93e680f94f42a992b8b880addee6fe1d03367346e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a13eb916acc6922797202906f4e90e74bbfeb1b251473c2917c986dbe2c500f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1150dc2d5e03b47fe74431b8fd379f60ea781c57b7b7f02e2ef6daa9505396a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4c491c93ce37ed28b4166afaec042e2f6dbf5284c661be84c835f19e77472be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `703753c613d79f2cc71ada5d9bd6a27da32e53e862d84fb964d758aa967a8491`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7310baf27b791564b179747bc0a1d2feaa390aa42ff2eec80e64203b33e8e688`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1c9785de94e4d3387b27cc47aa8b0d1cc0b8214b10b78dc43f50b7becbfe89b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d335aa7f0774566b23ff773b3e68e8120dcc4acb7dc273c12425bf576626d81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52895dfae9c5bf3024d83a5711ec05980b0bdb69dbaa325732b57897d4bf9679`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b8d5063ed18346dd9ab82d9499c857a0482207e2ab051bc383aad062f8c9c07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0a075f0d21b81e2deb08778ce78d9f15b950070c4267fdac2cfa1962f7eb02d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a8674fff680e2c8dd4f172d7f26b3a99cdfe2454bbbef31778912e3d3aba98c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67714a3207fb773204fbe5cf0e88315821955b6514c87391fbb5078d30c377d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b198e93989ef365f9adcb1f3a6b2746d322da9156ba480554a55d48e7af374e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f3629eff6e81ba5f2af23f10529d5c22dd71b9e302b7dbaddea30aa214273f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adc9bd07c77a69d3530603a8706cb823a900d34642c66a149367ed93eb4e4111`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e75e3960c2b1ad90c2f21f372a6cd89bdab2bc037c4db52c4854251de1e192f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `676d1d761af9aaf6dbf76c7843a1f507297d8d9ba11c680baabec125b51c22af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a8fea057961cba290969380c650e34544f74b194c39a34090f1849091a2b395`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c09a6c12e3ad23cd72dc6a7b7a0ee741297d146d912eb88f2368c0042739c080`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1ee171db663da326d10e8832a9f5d7478674c13f6d3e71f6f5006951c846f14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c70de7de3581d9e828343b3555f6cb9b05e19b666b0dfd27db0ecce81a3fcfcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45a80fd4ff752739895f7a66707f41dbd92e8d3690f18d83f50a7525f99d8c8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7ef9ed59065c302a42c785bc2d4fe8b984f5946403828a5a8eac6557180f27d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `555ea73fe90b2053721ca28b744af2cd9c6e076a6e0c3157802daa5f3625de7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83abba25400fd32fc34951435eb97853469c672e3c1437e8aa27edd853ad22e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10d85ba832c4666fc2534cb7c06b1e6e64c183eca94c199f98608712925bef2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d013fdaa70c8019544b9f4347bdf77ac4bd02a29e3e9c1199bfe4fb64665ac2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d798c9387e5a447c66ad26cf5a20d93f5177556bc2d4295aaee5afb9c12c700`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c28861298b8572c22d56ca05784d7acf9750e4ba3af566525e54e56b6ebfa17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78995c3d9743d3dfcf11427d8a1a5302452537719197084a870bb78a091276ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe1289869a17bd5a59c8419b6f9da35d455e58ad5bbe7942080b62947eafdc04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b222d66bdbdfb7182b1d2208a1111a775fd24dcbd75ee20c1c6a64e8cad4f1a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efa90bdb63eff961d9a963007d13ec14a72c337a645de3870695093012cdb0b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87162d6913e5b36063cf4286ea9b82964e49f0429c100e4c40b7cfd2a947927f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2ec4a055049b1a473b67865dc63874dc7defd488054c71f1559d8b266be545e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `141da03028a2d8ff0ea3789d8e5cf4d139c5637e6b3a2092a80841f99a156ab8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88d148a1c16b83f1b7792ac40fe9dacd1fa02f52558b513489c7655714b821fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad113074d2f8cd6af81f1c292fe2cb375e67f06852c7e56c18e3f7d09e49de13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f80d23530f8fd411d171adf8072557b5474185c6fdda03953938ecb3859c2f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f597b69da561143d12d538fd24b5c098170565cd59f7ead2e63eede624bb7eb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef8e1f4aa1493282e25919ebcdf3bdd54f5afd8cab9ccba2d015f02f310effb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3a48e1969f3815e6f1a327ed8d5ecd38f03100b9b5684a676e2986e414ada04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66a708ef0667e35aaba518c48f0676f7e7e29984f8b8ce8f96c59f3238cdeb68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a67cf341d66a276c096ce87e59e3f442a9a7919c4a38ad157c6b0da3bd05d6e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f47e5cf743e73274ade47de7b36ddc4b005041d1f4d8f0269764da632ddfd2dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69c1e1fe8e1572f5f1195a64d8133d2b531adcf99e5a6c2317481b5c4759b8e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f28dc4053169861836e3a3274563a6d4c77ee32236f8c15855c28383ac550cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fea1e6dd1c4384918bc06f8306699eed09765112a81aa7e4e2bc61cec3bc38b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4aa6a1232d88d21b33b94306ca9e77c71facd083158b6368e50524e61e6aa7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c7d60260c599a746541ebe6c4387f987e3574c122b04a5b6d75b165567b94db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b256fa8811d7398715ba24d7a911548f7f098bfb5f1b623a96633a3a6ec9bf82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41a03e3413da9d87e63b79ef6db516eaa87043d2da9fd6c70c9691cecd66fe4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02ed51c333e4bbd84d67bd959b6c7dab6b24dc4feb75066471fe57443f22dc76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05abbab9f4a83160c709205639667a18f72b0818810913b602a9253cb3a6c888`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d139c90fc9a13cac6ba46c2dd42c56cccbd26f8fc8c0f914d43a19bc7b402143`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2e1dfcde4f8a61bbf45964db177098e592143890d316463b5f0a470b97e35ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e005d3e0e8c670cac57d4959847c14262e0979e6d132036d3f6f8e4b68a25794`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cda5e55628a9b98cf5443c692c53266cb9f80f6dda416522952d03b11cbddf18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e450d8a2f44bfd0846565883a20fb353b815b724c25f315815d247aad199ffb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d62dd014ad4f175abed4f56ad209536208d266347cc183e2fa150403d0b0696`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `210e3199d76db54a72675c5ebd228a5dec510b50f9bfb1b778df37b45d2bfb59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e4175dff7ca7503c35d1b23de30433cbee67ac766169994739611e459385374`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ee98b6d1d7e3d656eee966c010d607965ce135b44eeaa963a4c2169c31f2981`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `583af11b4b3e9ac1f16570abdc5849df8583e6d299ab3cabe73a20401bf80956`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b2dba1bd85cd374c1fa1ad34c6f0adf76b144da0805a7eab5a7cdcc4b636fb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d47fe09e21107bace1b5e3c307dd25717d6ea402d9f98a28ff9b8908603f383d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55460d8d501fa7db2b5fc91a087bf73d5d0965e847a4bbfc944af0d8b3b5475e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7bb9dd868a2d35d77039ea63e4c1aae6c9f036dad4dd8d121a221738d889a63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c205baee17ff679f106c1a60edb094370114ad0a35c1f7a0014b719b8a92714`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dcbf04d0cd5a8772f8919fb1b1fe1db45f06bfdfd15c9aeaaff83185ce95e45`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15bfff0c38cffb71527f1e7dd1fb24ef570fc63351a928efedfe1b9786501ee0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4474323ffdc7dc7b031a04e738bab4e8425495848438f4e49ec6890b9d1fe75`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c00f87314b6293ae3579d4afb8b92ba792ace00092f0a02603b2c666a18ef5c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `203fa9da317ceb36cdbdac630c66dac7ff41c4a3a91b6313222f8ec7f877df9b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca91082361296fb92fe9380829d230e6e4c9d0e7ec90af18cce33c44772af819`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e20be71883d30779509189e52952e5a7d5f60d991d78f9a2ce76819c4854a8d4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ebe7e7607fbc16b3eef3217931c631aecb8c2356dc1d092d106c8b1bb7a2fc60`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8fd024460c166bc6f220aaec8c58b0622c0c13846eb4208ac86bad8a4d836dc6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e4182a055d5dba12ad25a7360568f1224994ff78fc6f0e162e0d1760cd00ac45`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `893dfaeb06adde4bf7a718fbccae9fc66efe778f0eb1dd4f408e8334693b2838`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cfed8bc9759ef3aad3285f7628c8531b48c990ccd9036619a1fcb8e010aae5cc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee08c975b4520a7838421b8fad1ccbb0df033db52f1e7c3f8850bbc8b492a38e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89102720fd7cbbcb4eb815951cf6fa17318c534f2c8fbcd79a839443e6b5b8d7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5933303fe05d5582f439ab12b2931040e183c85fdf78f7fcfaa7ed4e897a4235`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72e864c9fa90972e5396e4308bb4f69ed4beda654a31702dab5fece446111f59`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21e2041a607ef0ecfed4d21c8ded5bd2fdbe85d06f06de1d75654abcba704bf7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7cd71f5128192bc89975f120d1d5177711ffa20a67858f04f7852d04717d1c1e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37c2486ed66a5dc7eb04d8a6aeaed3b062be6ee4dc4cd2c94c473493159f4f54`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de5546345fd516fbde7eeec8e37c3f9753f4bd6465222e84330977394b1f910a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a5c296afaeeb15e3c8b803b766241cf71c8cbfe8b75424e96eb55f523880e82`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89a1a31a5317b8e72003a20108c0a02743cff11ac02a6e6fa19de33cb5609a54`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1127e7d61d9e6a86875b78d3714822f2830bcd596bd1902b7ff38c0de1097cda`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `878f56fe9719d890231b0fab767a0b42f3c7214864f8a90cdbc1e2d6d58851ae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0d1b815b51565fc859ad1853d563c56f1656db715d148aaf7dce9ae99d194c06`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `578c7a0513cc5e0bfef50d5c6256f35f062bb6202e1d138937a220daa93f9b01`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `35db994046ea6a467d3b13ad0de414d804195b647f568c340d2707c464659db6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9604df1028f7dcbc379ef74cea8255be29e7750fa408e1f7ac0382ad987590a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a57b42526570878342c15890b19946d0f7f2f553abe265a4be19f40f4ff4b689`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `076028bef8b04ec471888d6ec6a0f5182e4b8cabf1018167491fea10db883973`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dcec8ccdc10d28192cc91390f1e7a6204dd98f6393db3dec4b2e013d0f76e031`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `839af08d368ccbd2d411da2d1deb899fd6d3f84b3a121f6a0c787df48c381cda`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12305944de2690957a653831f1a640644ee91daa6142dd7b065142be8deb5e20`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b01a469049a26c3cf5ac7a3662e70992c738e28d661c82bf8a5e0e332cbef4eb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0b38381188e6ec2c8f94345ba8c17d78c6dfe5d98d2877969465a4343ae0ddc`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c42c92bd31b139507fe8ad94111c920bf80f8fda802e3aa089cb2d7fd9f2ba9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b083a8690af2f775327a9ed39489a00f6581f10edac402349dfc5c42c91ecfd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7cdfdd822bbd1b4a2b385d8cd1a57c24f7ec2bac2ce7e7c652b9fd320855446d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d927834c19234d1fe9f8ba71bcf1f8557a66d65859c55669d38f1876903f21fd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `495c803949b94d679c82353e05009fa5df55b05077f5bde2b282c9f221d0113d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `afcd4d1383252cf40b11289316287bd16ce91d0b3e7f5dfa072b0671d8977438`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9dd04e8de9956ad3b059ca1d380ae3e57174f413562107c85701583b9af74821`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91a424696317a22fd2014934467a159817cceb3fc760fa9c88f5e1b3df09f2c0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92357277d8ceba728be882e444fd6e665335144692d3b6ee249004f10df00efe`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19bfb698c7b068207dc5b67fb8dcf17b8ad42a0ee8962a39a7741d5cc97492a8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9b401cb70fe83e32faf6766435c7368efac8f0cbc9635874f64f77ab6f8296e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9ec8de017e592f604f5b269d86e7825f6d391497bce97c5423d490f7830188a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f46bda1fdabfbc4c5fda97e1834781af992639501c85e35cacde8ce34e3e03f5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e275ef68f1903424d1b146b0c9465212821619c2139ea04ed8d6695e13b157a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7b38105048ea76cfdc91025b05a0332be5f8c7d4eb1a535d469305bab075539`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `58e071804be87b8b4045926718afdfa67734ddba44cdda8953f26dadf4f29bc1`.

I checked the pinned Go 1.27.0 forward loop against `sliceCompareFunc` and its theorem. The theorem selects the first nonzero or panicking pair from the overlap and otherwise compares the lengths. The implementation returns the exact comparator result and tracks the callback count. The driver observes the actual argument order, call count, and panic payload identity. The scope uses fixed elements and excludes nil comparators.

I ran `go run difftest/slices/compare-func/check.go` on Go 1.27.0, darwin/arm64. Native Go and Lean agreed on twelve boundaries and 20,000 scripted cases per seed 17, 2718, and 65537. The shared reviewer control runs `go run coverage/packages/slices/controls/CompareEqual/main.go`. It checks the first unequal pair, length comparison after ties, and panic propagation. A mutant normalizes nonzero results to their signs and changes -17 and 42 into -1 and 1.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
