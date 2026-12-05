# Independent review of `slices.IsSorted`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/IsSorted.lean) · [Comparison](../../../difftest/slices/is-sorted/check.go)

Evidence SHA-256: `e8e0f7240d13e9d7f1137bda649cf102083b30e4bac868310330a0b43714ce18`

## Independent review, 2026-11-28

The pinned backward adjacent scan rejects inversions. The control rejects treating an adjacent tie as an inversion. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `bf534097f4907dd12d5c7ee1f23ae72a8bf0127d1e23e4478c45f002ad1fc1d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6bbcbf9c2044ba910a6a984e72bf156909c8ed99150dd4a797af0cf9c4c423c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c8b1bd781e8b41fb2fd634edfe55d3c2f4a67c858df75e80682cfb752fee457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a023e5f5ec9ef50b739826459bc22bf34215cf1ffebf1865b4919c573aee434`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b0db87ea2d418fd85113e5a3f86353fcd3f02d581070850beb07cdb6b1cef2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb2eebbabe7db54df2144d7494534899b20c48e578136a280c903af4c62b0071`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcdbb694630c7aae3268c299719ccc5fae8881e72ba7a77c8aa2b844b8cecf8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73978c1a4883a8dbf03b027ec6d16b749acee340ab77fe338fc895f97278a104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `571ce1a85feefa9edfd36e5ac0005cf37a0d4db2a6f733af408eea1b9d487a18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5cfc4bc6d4521a4ae7adcb2bb079e07124bcab4c0335c061b79ab8c082f8dcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd745ab0257588756af514d01da9e2b3af444886e9920b107f40c75585b97849`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `930d0b1a2ec1ed3028639e51cc8349f11cf2a4bb927e87e1c1cda7e1e4e89d1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f789bf9f85f6dc22190f797c06e0c9b29bdfeb32cb8cd143d415dea9aacbcda0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e61232fef94df5957d7a6046cfe379e6019d713e1334e08e5b32cedc40a94043`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aedacde4652c6ce59ea68b525de4d04b99302157f2625f195d6dbe7bf25e2f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bff768128d8e67034f483eb3471d15d751c066f48481aecb10b6e08f14fa10e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d99ba4e53dd451028551f8886e9ce4ac66bb53dd9d48ad1bb3337df4fd3b92f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d26b1d73b9e4f2040a9b7bfe943ff7499181c73cfccb7f6c96e581b82eed8e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08655c51e21ef23500a724a4c068d821e9fb7aab949b161dfe4a03e06be83a11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4110af36c6e8041d1b2e9330793587d74955f13fef9d5664ed484486c0e143fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `532df653a92fc13c48a3d99ca6f75b71da86eed7f83ca2b5cb5a84121cb46cd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efa43b8a16c13066ae586ad5bb58361a1e8e533f2716f6c78544d28dbd2d0b59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42192449e14459575f6957d1500da3338275f044c7cee651833218626af97ec2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9c88734c5f433590b8757a04d0fff95969c24f582b98ca0f0a3dc59777cc235`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4c4c95864429fae2104433f8aa4fde8d4dfe59ab8298f29d1d690eda1c579be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbd4aa364f4e6a13191d61c78b2f2c8e9f0bea34cff354316de620b6daca7a31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7513490660e63716f94a37a2b83b2611525f6bfec0aedd857eb353e4effaa7aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51c08c61cd79af0ce2bac5f3949f4c3038b19cc05ba7ee6ecabb3efefd0f4576`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e0fa3b3438fd46939e8b9bf42071e930da5535d8682bd190c2b9280951876f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44e96a92137727e5d5a8e4e2925d407e6fea330161da7fe46a6c0e327a2f070e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cbefe587b911cc0be2fc251d48d34611f2fc4c5565efccfd5f726f30b4bc6e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4e56145832a62803d4b41f5cde2f7461bf2d66407d69b1680d08494d954debd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32c1b3be36f42469b4cc90ed0c150d5cdd96df95326b489ce1bb72cd8ca50878`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `295432e4fdac4fc6bdf4649b823cd0ef0b479d1c5dd7b87573fb685fa78e0b16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79ac2e6e05d27770ed223031b26bd174832eccb73475a5b7ab2049cb06e07db9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e8c9d9e48bc7b33cf8db9ec22fc12dd4c8337cc5c50f22a4811e089e3d5891d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3044791d4b8a14e7f4ed9484efa7d4bcdc5f7a6818fe833f9292e7724c2fbbe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adc9ff1c35feb7586f26f88095f049bb1b17f892adc83ac117bb1f69f62ba5ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef406040b2f7370ce71b6270e8ec298ae830836ce5a3615ad9652b14b211a301`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d0e9d27daa8ae27ee18817202e4ee9a26dccce317d4c505dbcc2d5231c29820`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca96ba546f1ab4b42c2b910fd19ccc2a25e127c477ef52032acad2a0c1173235`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6239ca2355118607a8f3eda1595130b8aad6730475fbf28b20e7214cfd41457f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2092e7444cf53955d09a121e2c4bc9991c8e1031da005f617c1e635e3363e05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5541d94f3bf01a04566dbb30b0c45002f5defb42b1e345b64981ba642c22a950`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaf8b052b7707d5d199a97f6e30bcde818c1bcea740128c28bb31d44c0242bdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74c6627c617ce83b9f4e66efe1914c8cbc3077f626ff3797b811472f191269e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44934a5e688c627bbdd7f344cf771bf5a4b91788d37e11286a5cb736a69b1829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c6a547a8e121c00f7e2dd531e06333b76458dcddf49b5a4d7e7519fc6519aab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60bee236c6c12f3eef39bb0a14404e4dc1127165a5b7995e74b92dde847d3a96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cdd1ce98ef34eb9bacd5a80daa2178c510e1b1e668ca51972b198a725ed0527`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23c9cf72681d36b06bdb86283f3dccd2b240be46f95628f22629b3f82ac2dbd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7c7a920e6806a2d8f485850a1da76e4487d8f477689d13ef89bbc5e5090b811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5add1208ba6b53b4333cdb58ec7b2b22cd6fa6bfed50ba25b25bd1472522b6af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed7d3285aa72bc72c4c831c95c037804a66f4d4b049300169c80730d1ebc0bea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dbbb97f789f424090317f67033bbc74e15138250e3fa046bbc2304d0f6b9ef1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c3711cf31ed267af4774f4d3415147e14603be7008f9ba0d32d03e77823a072`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7da842406a9957d0140c9344fd0f2d0f9b7e4fd790278dfde4faf2213a9d7ad2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78cdea75d35ab63a1763ac18e328e71334d9eabed805c83cda027db15f1439ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa3bad05a982656178e49bd84288bbea8fbac3de3b924fad6556ae7967e7520d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7e3dc22dabf36d4a54a2654bb82c537d0c5a38d7a441470ba6831fe7349079d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d461ce89568bdfabcea79d7b79c2aae969ac7f6a6cefe333a1a5b779f7b8354e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da1138f1f9f768e741265bf63a57d79fc59dbfc273f66619d19f242ff3602509`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbf92c6b64481bc0695d82690f9350d7ac4329f43c5b439d0d8f37efb2e0fd0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef1b85f7abbbc3c7573784669536dfcaf6d86829af2c264af6c2edf0d62c6b71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c6b724ff654ea1f743da0c2a41fc794f0dca02f1ecd3c3b688960cb2c71b8f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2f4c2e032d41d487ad54aec8a03af17b63902c3ab0492fe489737baa6a9dbe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9acd49a43e307ce3c55d5259f8bf4bb1cb58e7322e194c4d68d3cc7406692f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `421f6b97e249f18b41c292823333201b988d9dfd01d4eea98fc12df49b191324`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d57955824e88c2b341b4c0a25fb9fc454b64a62431dd1f819cf4361b93d892b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `549fe76b3cd6faf4c883d95328929294f2d28b278eaa226d6b2fb9465ddad19c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38783df9af65d8c1d97ac26a6def7de40d9d675ea0606f82633ec3e54524fda2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f57efc76e00e19151d6f6484945b1744ed6db94954ebbc0886dabfb1f22155f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17f1d5216294613aa38092484f5201b74c5e34fb18ec2ecf3ccb51def7d45829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `452232f3ba8625137cbd6b953505ff70ab7c438958c94920d617647caa615b56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b62612b896278729fcb9ec7bd60b84e1543e7dd719dbbe5835091bd3c09bdbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae3801e8f5c8f94ce380ba206f3a3b090212612b5edce99acb0db0cd7e08c7c7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f04757295d8cdb5d31218e3b56e1e3acd76bf6e7911bd04b0ac7be6c1725d17`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a4dbf031cce5b41532f361a626a9118c93abf1162d044910c20c1b27952893ed`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d22eb0a1f30c55f6859d9185a2e7ed9bc80b2aa46d0eb507922c73b480723c3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf1830986ff0ce78a9d764c6cd81def132195d5d2be506561572715f17b9f91b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8bbf53b41348033ca20b6c613f31d6d86979fd5b0162a52c8be33bc839908680`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69daf33a6faa0ad909c633ee851968144a09977ebb2199b77a5ded21fdf21908`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `163dd4c244eae719dd51b0b87f6692016255e611252b9f5bde334185cf59aec8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fbadf1db9c765a3c8bbced050bde1699f8d32f58a77f6bcacd68d37d58bd3ce0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac29e1d5f2759b9a2b3ba576a7882ecfa9045c88a2442729a1477b362973a76d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a22984960b0b82b9a89f62671277e8621f7d1775116f5de622b0778dd46af95a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07a6dbd5cdc7106ad225b957a6bc49810ed892f7422a7b9d6eb9538d4980dbfe`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc047921390611abcf4e22e5523d213a6da13a797ee8ed41ed12471188dacd3d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d750c7547f25e747c4700b27d35d3fdd1b795a050cc3a2d8ab5e123ca39a6744`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c7906fc29d1dcb62c4d18eb375c859ef521d7f8be96c7f4dfc1bbc934fcd785b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88cffeabf216bc4e5636f25379f3c2019655e5ec2d7e3a834848d36073fee49a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0eb7409d40648a101e4c21ea33ac20ee557b2f462b63feec96ca1c6fdd51866`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f0d11e0204cc9a368f9de15fbedabe9bbfee70b492f8c5c428be0c5442b826e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d3e20a9a9281a3867bdd19474febc39253f435b6c42e0b85282719d72c7c834a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6eb004ca8e33eedff1d12d8d1d96044bb45bad4ebeaf721890b5b82eb2c4b988`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d4db4c108deb8e435b5bd2cb37f977c11f4afee6fbb3dc11135f8a24a75ad6f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c8c72f85a06a78704a7f56ab71dcb979733f2cd3b0d9aa08d04df5fc7fee88d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `52c54a8a76dd9d154cc6fbcba574735551c4f08f00792b28b62d5b8754ae6225`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87496bddbcf3dd4e7f691e5d598dfc861946e647b23f2a1ae648bd06177fc0bb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9b2be3458e5f85bd1d405f1ef9240840e2ac0d069400310e959773b6f89c072`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d88b1b843bb519551d8619da2d8e9e643ff6d9c11a657954addb0c02b47af557`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f354d23f7167763159598ef7786decf87c43fd20e33073094963da42c76ba255`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a083e493777c10f5743218cade8c2e5409312632865b8d4ccfce5f182122c86a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8b2dbc0ab9fea0ea36abb3ef3267f447f5c80202ec13e9f45fd0db6edfce84f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4aa0de1e77e20a8e893dc1776d633f95cead026e99927b6f3da8ffbc30835f6d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93886a24fc4d52624e47489878b748b7c772861d46a9fc0d968f753fdba85bf8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b39b1f8000495796cea9ed7ad2c2221879f27f7b3ff5e6ea773a27b19d98054a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70702664a1fb7fd7a38a1973eda7b95235d63fc7e17302e5fb443e4c2c7b2290`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37d1ac0d04e82093300d96832ce12e9cbade25396d43418f127ec97fc306f581`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46975ddeb7ec9b01135c914e49df07cb03d0a21a5695c5cb8f9c96eee47360ac`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7493e1dca746c1a55950de66f967b681f44f826521c1cc92f38b291995cdb51e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4cd4a4fec39f9c9dfbb9df57a55f95c3b89fc58ce1e3d290449a70260d7c52ee`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c216e20592f4ec05b05f328adace332906fa20bb5ad5c4965b53666050b7aaec`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f4f0fafc3931e709036a239d7f7c6c119c93432e6afe67be062e01b5bb305111`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ca5d691c9fe73c6af09f8cabf72957b0f08deeec117320773cdf7c0053c197b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62b47d85d4d5ed0f14e20e0b1430df11f2581873277e5f74a5790eaf38a1b7b6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4b5917acb808c2b6a52c3557591f089a55e180b535afe06fb6b802add97b899`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a497b861c16b668e93f9e1c433d924f278b5d7fb189994febf996b4fc82745cb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0da361f68e12754a5e1b8213b16fb881d1a53e925069c5d610e7aa432ae538b9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4833f980e2e46c8e9fc9ada3a502fcef3c0afe9298123f21bd23a8e0f5fe0627`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c839b08b0c8977aea4676e7f2905f37b61e43ed274ed146834af67f38382df35`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4a20646b96adb7a1371bc01f693d0f54c29cab7904d30fc114fb778afe7c1cf3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f18f5949a3c193fadae90f399fac8ee96f2a8cde824ed9de8d816ac7f487f29`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e8a34282e7f0fc8ff2d913485d322ac19040ba1f2476479d856432d11f492918`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `064e583cdd27b3ba3a53d4b7750b7cf1c0710dcb462627ac8fb05108ce746888`.

I checked the Go 1.27.0 reverse scan in `src/slices/sort.go`. Each comparison applies `cmp.Less` to the right element and its immediate predecessor. Any strict inversion returns false and exhausting the pairs returns true. The Lean model delegates to the reverse adjacent scan and its theorem characterizes the absence of adjacent inversions. The direct comparison instantiates the abstract ordering with ints.

I ran `go run difftest/slices/is-sorted/check.go` on Go 1.27.0, darwin/arm64. The comparison passed nine boundaries and 20,000 generated inputs per seed 17, 2718, and 65537. I ran `go run coverage/packages/slices/controls/OrderSearch/main.go`. The strict-increase mutant rejects [1, 1, 3], which Go reports as sorted.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
