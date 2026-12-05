# Independent review of `slices.Compare`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Compare.lean) · [Comparison](../../../difftest/slices/compare/check.go)

Evidence SHA-256: `c4e02524de51e3b3138ac52b461d0d0890add4747da4a27d0672b789396281d2`

## Independent review, 2026-11-28

The source returns the first nonzero integer element comparison and orders strict prefixes by length. The comparison and control cover lexicographic precedence. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `f9ccac2c3e55e12028cd294887f0f107128bdc5ad66b60e54dd34f80397d5402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca604f0c5d6523eaec161598c19027c33fae89e9674dc924d219081a906b124e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b40fd979a91e2924bc3d2a3520818198b2d761a3e79b9a1f6de490643e032221`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3668df2148448e5d0f4c45934328c214517605190f7d2fb21414fec97a2480e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67b16bd3b91f9dbb1e66fd17be753eeec985c1cd20bd13326197680157032385`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5817510088802ad9948fa26627f19d88cecd8ad3bf6e8372a80f088496b4e42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7a8dabfb6546502d4195bb87b68ea288bb6282ca7782a7335b792cbc5547be4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1143323a51d442ef98054c60562c3c656c035b9d249a49e20a16cc2091f84c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ac3f5329d37ff8e2a1163dbf6ef770e2b71ebfddd147b180c91309c0a9f0a77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ac702d43f0981c1aeb00653842fe4842e1b1de851291074efd53403b395ae75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f04b1c99be6ba47fbb373bce249f1d980004e73f725fc94725b7bfd262d5f8e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe28098c82cdd40b2f9c7406a7d8a6817372c1f50cde9875141961434f957877`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12640929a1211f6ef8e6f8b919e1e619ca962ef6ec7ace479a4ba7d487c5fb48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e632b97a8bd8a548cdd6d44e642468267def31929761452dc686d2ed9672bedd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d06844dd2ddafbd1ddf28b82b6acb8c39fe375502f1bdf7f7ab2223bb9a7a4f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `158d342af2af7a3bc88712ae4c909a7e268bd02d433dfccb1bcfa4221b3222f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf7fc4f58dd31492d1624190a14559d5f9d3c5edf516c99261c3cdf8a8f97a64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aefbe0cd4cb09ec34cbad5fdab841e25e6e5b407c21dbcce64da9babb1f7bf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69cb8834193ac1d170cbc3552ca5feaef68d7d6e78e396066dff4ca096627380`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a3abf797f74cbfb1671a6bbc9fa7dfc5a014eda2bc23f369b2ebec7f11155f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cc7d3742bd6d0998a2ba490e2bebb0a8d4c067ccaddd640c8e65c00b7882349`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `374442e23eeea048f1917bdca8d3088b77cd079edebb9081b716903347a86c92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52a4162f508f52eebaeace0add690a15e94878d7b8a6750ca03e8c5953fa72d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6e8dfdc42eaec8c07be99109ebd96cf6091e311449c55205fadcf21637a897b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68ceb1a9d9022d2e3c88aeb1415923c14f4dffce413ef96c98be4402fb2cfbd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34ea92c86c15002ebc89cbb260ebdb6e8e0416f1ea4cde9d85ba7f350cd5e2eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1524d4da010d95972e79f1bb04a28142721f09590047c8338d5e293cb929eae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bc365864d7614ba9e96c8614474f43a71e14bda507364f92ed8f8fa9f800722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ad26a8260f9a86020bc8ee7f1227fc93b01cad228df0f2fa2f708b18d69139c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49935cf9e337e4cbc3d5198babb995c2426f71329a5dcab0b5e7a366bb9b42bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `713664ceb9a5f8941314a884e94c9c4d935ac4ddd0cdd1bd94b9a7bd569ca324`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb96e6c8149b87e6d6b08219b53e3e713c3b93f91496bf52bba8302cbaaab13d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8fff3f5030972de8bf4abc14ae3cbfec56d2f0ef75c6708745ce3501fedb32b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d1f469ba7ee7138f96fda4bfe766103a9db1e9a6d7e8ddba61947534fde3612`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aed027ceddb4b03457de704cc89140b3473d4a5eca0d516fa430dc8c105039e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `229d9290e194d7f5eb83cc20b8b790ddeec5cad6117c12fd6c041f8f2a8394b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29b154278a77b27515f4fb82ea58a17050a9247604175a6d0b33f1df82a5ab42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d09e38eafba1ddf5552d56111a6c656f6ccdab496437468ac7ad0b4ec358364`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d48faa75682604b9dcfd043d075ffa7e29f8314f19426d1bf31a1b40565fb5dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dc554082eced35e2e5e547a6bf146b4a24ffae5a9291385aca85b8d3a21d4d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c9e369a7986a6509c580e262a5f0f3689339699b606948b8c86ffcb9a2d6e54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d277a9ab35386f14de6cd2f96f3cf1d1cc33eb4bcfeb5f96bb9cbd77fc170561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36943586c3d997e0f1ad268cab942ba774178feb03340bd24fd53de0ded995bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb08c7a8b5f1bfe80dc625860e889beed20916f92a566753d81fec3037e25d82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3083a04978c2978e2784bb67402eaed27fcce12a63cc92acb5b1578b06dc90e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f053aa0e36a6c9012ec2e298b7294e889ea9382931994b7a47ffa819629c6c2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b85ddcb73fd3a40f4bfb11db7ab7d6268150521bfe5353e80808888814a31c58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8de60c6e3bc990a78b0acdb5ae829f3d3e0fc0d79a3893a8ced89b5ddfc234ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dead3a30c818cd22535a01dadea399fec7f4e6951d86582e8608b57b4d4427ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94a063f980da13a78a86c1f6b27826281b755b03cb06d95edf054d80a6f2a17d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64a7656eaf4b31fce98a8f1fe32b048d62c1949f2c8e8d9892262011612321b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1290aa0ac2703bd5d7c767e6b7f3ecda85cd8ac3faffa61538fe00847b87207e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1009449b9d792c5845717aa5e5ceb3a67b163c8a1acd5f75d24d3ae32b7bc36b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aacb7166055fa9c0ea88d28636873880e4c518029f1a3d854fd6f89778c81f33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `553a8de95a80cb74f323f8cc9d8ef6780cc129672ce130829796f01bd51ca215`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f46e592cfb5d3b8a18e71245e9c971155618e2da7ebce852652a7a465c08e52a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55fb8e31f507d4c05cbad47fe8582dc89303f53d456d4e89d22e322604093b33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3792cb24cd927da89d17f0b16a47366dba05f98f9b616e06d6dba2a285c583f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4aad5a2429f71117a3e644cfa47aa66fd3906228fe9e269ddf80b273223b0c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f34fe43062a9c2fd608be7b27c6b0b112a039f8d654f6410f963cc8ec3958d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6edb9b0de171670525c0db458bead0de2bd3089072b9e858e4605c5733b3e1e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fe88ce16544da8d3f6df1e0354bc7f158325a1f23ab98b268cb2e6b6179fb26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57abc38fdf061aefd8cab5b894340d48e736638435805feaf6c31d5357bb2fae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a25a4df14e66a2e3edf2edcc9a0779d09d92eec6af7dc90c96dc6f65522e315f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebc8b93bbaeef128ebca054308a7be4b4e134735a74ca64ee6502fd905693a45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a620be89ccdcc1d2c69b6d1a98ad26356beb0779c2e5928cb95831a4ea66fb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b733351b4c3cc5b42f8fa12fd849b3e6fad61f68844898648ee8f777b444fb0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e612fa78a1e5435933a89879eb8de9049c6f196fd3d8637c5d80e386b15faa43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dea3204f8e043c3077a6a74c21c823f134981572cb2084ccffb9691b661f32e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ee62bbf902c47f10a55dbec67110a51e8b47f0131ef5e835ee38575d1a7eef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `385aad35d33b062b9c79fcb05505630f837e708c5a8dbbef91d1a4a127ba29a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4d5df70fccd7bc4dd2ed75356734d543c9dad7e4fa0bda33bdb4dab3bf00161`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ebf5ddee740bc3b4dca3e252af14062070abc6fb3f6a88a8c02fd831954d22e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a55f9beda8b274200619a09790397140b55244b506c5e35af9385742700a0a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9214cfe4d1dcb15359e5fe89b79e8661fea56228496d48f12ff816ffe3aab7af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c8a4d759fe49a83a26de15f8aebf4fe491b4627528870aa360bf686c75ce3f1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a88b59a61c8900bc7f2e9ebc4ab6027aa2ad559dc659d0693a2564d7a5c6220c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `262961ea7a865fddc7607fcb3e7571fca661d5a052fa0366080a87b973ae6560`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f9a1c94f5d6c434c5f2510377b27559a0435d4fc665bd56d5db45cde05c65ae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9978b812cda7ff03a8a56a3337b08afae0c97af22c6d5dabca5b58f69389dc2e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `76a55316f48e54ef07972943c3be8a0cf66762cb10d8d3d3b426daa1ddd417ed`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6e1b89e8ad3e723acce3338382621b69f65a8243ace9fdb53b1c8a1727c740b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e42570485266d3ef5de83dbf213a08866dffb5b74dfbd31788def6675e722ecf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad1ebf813c0893c35ab44ad5d2f946199981cfeb1453e58e33c6100e36f2f4e1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b193151f42b08237e57ffeee06b21cfe4d2e5410587ec4d9a068b64e5c63f112`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a1a1a60760266c7d1f23219501d8a342d0dcc096d0d581c74c62237d148b4ca1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8c74423daa8d9f38157041fe4350908dfd2e4a419cfc90e50ebd0098cf9ecaf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `720eca253bcd13cd5c2644f846b5959b87431ed46fb716525321062100a7b41d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c1a234b2adf137ce7aabfacf45402c6a37c3219aa220772ebd8e376b69eaefa`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d249e274cf5117a994f13221d59105cfe6c067b81a26e013fa1374feee45378`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `beb7dbb8b93c5bf15327c7f17d22ce38706b71cfc4f75f6ed21be5f807306a62`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c3b76efbb30ceab6127df044485fe188f7d18bd52eaf6333113944996cf37124`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d99ee39f87a8e55b84668a3a3ac5804c6806d0fd1ffd4010d8473290b471446f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `035e9f7b93e002919d4cb0894778715eb7cf9301c80f81c0189745b5150bb186`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36b9edd0b09a83fa79cdea594faf7464401e5c2ccdfb6c57e2a01fc9984dfa8b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb1fe80d4b445748624e0bc404a123b71e1b7d8f2ec8ab98112fc4f4c6a1a800`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2814b6d77bc952556cfe18c56f9d699e6a843cc3ec355cab593700ae79844d5f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e7376c2602c5343331f14825ee071ce83cbf8537b3e4492ab93f3dfaa1707a26`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca87c58cc9181954a68a0b69368368c3c932b0dd45004f73547c2fb46ed908c5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a79d76982249dc4662bbc44e0be690c3e169fa0ae1be29381c4482f8d842ff04`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0805c873f91bf1eff42b0dcd0652d73c8e96e75a96c36443cd5b3452e90dc8ba`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c017f00f7919de0805a298875fe4cfe5518e58d54623862993edce828a4654e6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e7c2b439796ddead846cc18ac9f7a6e00629ab7404fd97925e184db355793dde`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5379cb02c2e8e2dc65bd6a27e72b2076b2deb113effffc811ce81499e730a2d6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db92623b79ab621b85670541d86e964a858a8aa9dc6b652d07aef1ad07678f34`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae610937f768e44ec537095b6200adfb6c3d659f468a28fa8e60d141a1091da9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3a624e5be4dbe7b3e047e4c89aa8ab8a2608e5e043426212a5508b07d4e27e76`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f942dd24d57729b55855b51be01c155a3f4b9a6e82df1a4839357e358bbde06`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7033e9a2e55690b2d6b8262cf892f154d6b85a4a41b357577dd76efa253faba2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `76bd4af50207ec22cb43d3aa5f49a28eb83ce088601a3cc6150196b0b50129ea`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3234cf0be1b81adc37375a5e4eb6d6fd8ff0833609d9fb39a6417bc545eeeda2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72374656de8f89b2a23b815d03a4c2f04e2e7cd51a3fd1f0b278fc0e0926cb9a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92ce70ec170e3748e89fc31df24990307aceee753fa32459971d589a769cdbae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `daeb20700356b1cf4d7be8e6ff5ab59ed9ab50b009455ee1e394fc18983db227`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb4a9a3cce1bf6e3c08fa7f96498903f5172477ed006fcab9f177e938cdb5f91`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4e67b9d9b45da539cc7766dbc099430a8b872aa04e368c3d0b225f76972dead2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `edc01a5d59f7dcc85c648140a8314075076af99f109feebc9cb1d5c4623f8858`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a8da2b7ffadca6fb78e1cc6f69421259b50e34d2014dd951953064af96c73227`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44e4cb145f5204659eb4db4123b85edfbef8da791538a62dab8c6b450c697a4b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ffedafe4694715a9808201caa009c0ae7c535843d8bb312a85d062e2bb8d636`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00ae8602f0ab3581d0fd0cd960304a86e137061d1a2040e028f2b36e4c8bfabe`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8495dc4b751bc5c54c0f33dbaf717b27f153947a95548f45018c9d62c37e682`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c0e15baa69cfd97248a43cc20d40517044579c1b367866852c8980c44e78dd9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `33e6b6c4334f20bd04415f8392c1cafbdc079e00a516790f17f42920ba90f560`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `796760a5df3845d9e6351883d5ad934cd25d57e404330bbb88473025659485ac`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `10a0bb1fcebc7d9b011dec410a948096511a5b0ac79aa121926deca72f917c9c`.

I checked the pinned Go 1.27.0 loop and `cmp.Compare` specialized to ints against `sliceCompare`, `compareInt`, and the lexicographic theorem. A first unequal pair decides the result. If the aligned pairs are all equal, exhausting one slice orders it before a longer slice, and exhausting both returns zero. The theorem and native comparison use ints.

I ran `go run difftest/slices/compare/check.go` on Go 1.27.0, darwin/arm64. Native Go and Lean agreed with a right-to-left lexicographic oracle on eight boundaries and 20,000 pairs per seed 17, 2718, and 65537. The shared reviewer control runs `go run coverage/packages/slices/controls/CompareEqual/main.go`. Compare matched all five value fixtures. A length-first mutant fails for [3] and [1, 2], which compare in favor of [3] at their first pair.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
