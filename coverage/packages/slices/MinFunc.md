# Independent review of `slices.MinFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/MinFunc.lean) · [Comparison](../../../difftest/slices/min-func/check.go)

Evidence SHA-256: `6da17b9b2532462360ccd29e67eba988559342c276bdd84a87c08f7fdebe8785`

## Independent review, 2026-11-28

The negative-result branch makes the first minimum survive ties, matching the pure integer-key specification. The labeled fixture rejects updating on equal keys. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `9e5e8828e6a56dd7075d0efe33af87ceb30c039d847dd64b5ff7529efb79bb0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a08436eb9c1e8271746d7aa158fee2ba798439a7adf7ef48dbe448a8badbba6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9351087c5732ded75c4625912a19280cc9b08f99e002f0683f0dbdd3fd087873`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `879924dd5f015d4da13eede1905e587c30d770654284becaa91a8b7a587f635a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40d1ff6d57638ca45d78f73044f0c8cc05d85ef4257495eeb88edd5d4fe076c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ea00ece5c0a9c3443cca3d85afd445741ee929ef7aa7b433cc98e4273cac50f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dbe5b1e26e3b71cc8683eccf2bd1360843707b2e05e5d98e42b2dda946fd703`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6433af2a79d86c082db8d3b83eab27f27541066e5971b227d972ba1cc7a9e4cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c1dec71b7200b7c4254aaadcff92678b28e88305b29dd0a5e2c09befb01bd6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `946c1b2d56c0f797a71e1961c4f9716bb3047ef5212169884f60b3ad7cf7bb45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fd192a17f1c6bf507dca6b3b7a07cd655f3d331cbdad1ad4cb208ad60902c7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db1f1cbb4319ab24e030072aae6f4541e72049a072f831e98423b9a8f3862e5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cca835d4eb0061c3f48765cdef81d47f6878b74eef579556def2538e5f30309b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `790e081ca0407c02e7b4b1b481e9ddf48ae323094b750a86d0b69b624564ef33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95a3b99d034e042321dcb535243d72502e7fb5fedc39d97c71b9c8d66300aef2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67cab00b3dd1cf5b454ff9676ffc0fee7fa3f418cb644dc0e25e71100679e602`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dec758b8943d9bf272954f64957217f1cd56ee53e2106332c94b5415a98a67a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `460c1eab9265d238dd887752099164413df752bcf7d8b641273a4860df09e5ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e20faf7b4192ffeb945c1d369f5bb84cdcb8983f9fc44093f4e50604f6be9a1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71b2e2d5968d11066c15b6763e62ef67b3a647ae3af84b034a9cc734cc70fcb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e59c023df3ad42c612003cb44cf6c2d35bfae5d2cde9b030cd3f9550df57cd98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b37081d316f752706cc27bac7121aa6e47a7ac3cc356f09f7c5f12384727014`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f391ef7ad2546f1c72d9b3b0af4f0e4cbd98060e92d7253a0b94424b9c16ffd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dc7282e812c3f01d1908495b9625206e49d3c18c5af446bab1c31a8bda179d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1376a5086d936962ddb0a7e771932b97af078a7793c673e27032277a287a8a01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e66b28e849aaa0a11c523ce2dbcbd6c6e33cd4b3d8eb460a87e0b9c5322ccd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84341d5a669dc5792896387bc4cf1ac53c73c27d16863cbb84492a75430107d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04b6a7154407dd299435683d3fe6a03155f33437b3e114b381e97d1a4cc99663`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab0d7e4b9306fd6c3aa1ebaf2e07de336c01fca93ea78f82de54c914c05f3ccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfd44380c0c2005afd1365f5caaa679b4ba392358a97d419f1e1edc89d9443a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e957139640231175ec40cf9fcef1fb510810f6fa823303ff1373f6bb4800801`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d542ecbd5b72bac4ff7d57543783c14006886dcc8a48aba876b8700f0ae01ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a7fcadfbd12ad4a79ebcfc68497ff48af63f9b38a0cac65412415baf35f9e94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `005130782c57fb5a9d6fe148a6e7be26993e6b605e8e4acd9ef3a7afe0e836eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c057708a27877a781c8bf67acfaea79f425708a07ba732c6737065dc82f0ff53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46ddea540726f20fabf8cdb87cc440ce3b496887825eae905ee6e51e48ec71ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89fb09647b5096a7038501ae7ad29bcd14a06c142ab72287da28593a977b3b4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `babaf19c9e71e4873226b769076dfb1154eb1c32606124a2598da2b934d04b16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75bb51727899ddb45ddc71419173fd75d0bb089029a724f5d126a3ed9dc57295`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aa72d0ee94655465f115a1a8eeae3faec1f7949f5ea195f9fbcf5c2e5d7c2b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb5797f54f86c6df27d42b43eea82a672b581d3d59c8fbb11aeb2e490097b523`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4244c0d5bc77612e06aabfa4c68245beaea80b7ee62bf790a0f18b14a5fcd17b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26656ebcb63f6b1bf7229a25913afe0f3032a5c49d010b8e757449a1b2a4e470`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `371ea0981e788b12d5d8b55c0688dbdc0a73a68ac4e38e4872cd4840bd00c256`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49768f7b429d176a08861fe69219d826262a052341f23a0f0aa4489199a8cb50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa745f9524c0b361c3de47eaa8ee42c57424b48e7c3a07da144f6f1c3399584c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b732b1c5c618ba70946b83cb92684b7138ee7b7af8aabb3e4ca0b39b9f84745`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76bf801a1ecf31d656660f7252628764d3e3593b0c64e7ffdbb97a54c93c494f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9783895097954778844e176405d22fe08755857a6fe7bd012a22431550f169f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40c764578c5c72e00bb1ca80731726f9803eb81609af983697f9900fe9c8bbf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fea56c25f94ba898762a7f2f9606373da884e1e5857f4b2037ba0e413298b9df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf849c4947365eae1c56f208680de16322a46a7aa364b81feb3b0f6ca4d22dc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee0a550abdb0e1bfff912364c1900b08992e2efe72f3adba5c08852cf3f92207`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b9ec905f3d990b5ce27fe7807cef5ec1a4f4c65fe490aba6776b77d40d6b825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f276e13f5daf497c23f808950617a6a6566b3701be87b169c823bda99ec452d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c32c9d73215017f40ca748f7c4d1b4d40a501001e2f630819d1744818df33ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b106bf55eb20a2c1a527813592167ba8a93b456ffdfb281cc5b16aeacb2f8614`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a68b6254c38583466d00714dfe5119ca157a07be166e7f4d431971cd28031bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ce872cecc73f310c63c58a7e13eab827b51853e4a440b7607a11fcd1ac9189a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d399c0bcc75fc7a05dfc0f30c78a6d1f691338ba3e7c95b9ded3356aaa4fae3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b30f09b0b956b7a906f92fb330afd2cb2c7eba91b9a16d083dc7cd7b4ae7504e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dcef3d7bd1a96eae65f7931a690f2ff89cdcabbd562e04c169ca02510ad9d30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `184e088258dee7b4d3acc4dc8e827415cb048eebc14330d96a2e8844318a3748`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edcf997103fffd6ede2941acd00a1d737e82a6e134ce241af2f76d2c3f604276`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b9e4d362a5bc13dd1ba656b5cc48f330efa61d059fbb58f669ef493e8c87a94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08924851e38ff37c4483f95a380995a9b7c634c3e2f6fdd1a48c04cfbe2a9ccf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46dcd127acb1428ddfd849873ee13cd8569c3cb7054811d54814b22cb10e9a85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17e7092feddcaa0c6fe519175f03c1cb345e42cb30ef2d0d55ddd1826e4dbe7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da74fb8c687b71ff5e3ab8ebf8627ee54b5b94f04f9504c13e906e1aee2c8720`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51b4b2fdd907d953c712f484730471057144c1e0d49ef04a675c803ecf0556b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5ed85edcf8c2f5f422d5cd1bf2879a5e54c32b4f6773d8004265a5170c77453`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afa861ed4df7a39f5e86d67649a62ee26399f4f4fc149589c25eebf292443744`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef67a1c196e5ae0e56becdf9702bf26be8e4e3264674a29caa07c45efd5d460f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd14fdaedda539d6106dfea473e51c9f84ad1af753ab72e4e8fc0ce1fafeb471`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dccf57803889064c5d4d9a94cf939064e9174fce3ad9d9543e7d1a15641994e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `461b76301acb776625a7a99f9b35db5699094b25f05b5acc0bd25ec8560ca747`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57d9e2f31cd1bb9432a3c135e654928dc83455c7f6342d1bd3432705358c6ceb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f5009441011792b77bbf63725ed70872d109c0baac48645345dd63ef9ef411e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `656e6066aecb65d13010737ccb9edd35faf5d070c843116f1747f245c73b00e5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e74b3e66c298e5e3afb9ca2f3616eee72a074d5b3439b09d98b9ee5f8fd5d016`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9dc433b91d1d71ea38f1efc67de0c86c7608d27fdca23cee52fe4b81ea9ac03b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2326e7524f30f3e08e1d8fb47e44dd85186145c05c611b857766eeb037f6c627`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `21057c613b0000d0023e6de3c714674739c3b2e194cf68e62f99bc3cc214c38f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d197c3d94b9909d074c76b5ddebe5ac74196b21b059764ba98a266f898f67da`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c848b9ae1b65225b322a938d08b1ea6413be36be6996cc854cfe260961086c0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d6efb9a2d55820755a3caae75f8aa818d36cbe70999ad48769a081a2ae2399d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e78b03db5cb3e0564575cad47ef8658bcd4c2e7e766d851afb2a322cd5869e1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf85fee116ddf108a9920869d0e8f166bccbbb7f6d682e0e0df1d50fad5930b2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `456ba9df3a782d06c848dbf7b9f35be1f75a4d7aca79a88f9c416044a4fc1e54`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac67921fa139eaffafc541e97ee02c6114a5d11f97a3907ac97a69e9b05c2446`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b597bce0eddf692de638c69bdffbf0bc3144aeb5c2a6857015dd834d0260d171`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68f88c6d1dd74290f29d6dd3faf73b24d319735ce458cc99cfc2e8f7b3cdf49d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d6e640a38098f654daa33353c0d3ba3a154c9e6cd03d7156e30ae396dcd875e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `608c0ca0f2a0e31be79cfae16e3112598d8c6b6e264d9eb9b57ee02acba7073f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fd7a38a6720590c28f1c6069a0fa7f971fbd36a5c52af5d1e22d3d51346ea8c8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `200dee4104eec83c514b001b9e6e6c7208756168eb1eb64a6c6beadf4f1e604a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2976b15adbdec14b658d5a33549a6b1d85ba1cd613d937429244f4cd4eec2543`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5fdf2db781643df93c19c7af2f02170db6320d2891f49efa83d1aa42da8881b1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9d00fb63a703a0b625a24a40c32a38e1031202bc2d50c170f5c9aaa69770aa9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8ac49d44e92c25c8bb79009d75526e8d0c11d57934fc2c6df830b98ee8c87da`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dacf67a58f3dc769c93437ab883434a494526638037b3a383de786fc1801cea7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5d73c3603d7e8d32c1231086e726c649e6ab6a294801e393d06d3cb589636a70`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78d6faaf3e6a92aa12a3294773a39fdccc87c6c51c1094d8c0a9593dc5c8c360`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f54e040b169f4c77b244831af55a20e3b843577c3969520e773dbc58cb14d0b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df890ff0e6f96f1848f6966ef2128f3f71dcbd0ed09ae8f5411d3f6f77d4229c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5bf3864f47d1c9e0b402603c85949bfdc68d86fb43748e622bdd583e723b472a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e88ccbb98515ef875bc5f420b80516ac6e1c600e536ed1d5b0554330f838fff3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `102fd6eb952f536146eb2ea08c2ef533469b17b99d25a67e72673fe242127d85`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e5fc471815f479992b5dccb5c9f44423fa75e9c75decf690cff8a99a8087c19a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6c03280f71757a28db679cc8dec5d81eb77428766b3b4ae9a39e28eef94058e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a9bf3e5fb1a6b7261dbade9427f617aaf416811443c36da339f3cc60d5d5696`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b890ae82d910437e074e98ec8a227aa7d06b44491191cb76957603363d9f131`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62039d55986b7949114cc3eb233955001fbe8f0667d7df27e7035ecb66a56829`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d85b1cc6263fc01cee1e31462e6554c91150309627b0af018caaa9e55cd16536`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `23cd4449d99a0d921c9d532d9e0a31289140f624df079100af3f6b23a5c0b626`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c31a732035b46b94029fdcc50fdf3e63c15f6871b478545508dbf8f509873571`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4eefc88f2c32cb377e91a615b81ff6a1e126a556e00d460f6270ee7e1e564f95`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d889f45b3ab35e0ce31c16df932db6216af11dc081ed2a3476d0a8b85839d48`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `287075aa811d80f2e60ba337b5f5fdc654185c691dfffb309978a6a3837f0175`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7547cd560d8efdbd5b7191cd801a753be9ef4832804c7a359d6705d6d505b56`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `610077ca5c8ecbd1b912e98129e90e1ed5fa0bbbe62a7bbaafb153e763d690b6`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b7a79fba44bbc64abede8a1b8d40d8af249876ca3f5c915f75d0b24c84976a1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a18a551a424242b567736e915bd0dd982bf13f702b284c1d29f0896226d70bb5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30642bd8998ad9c8a92d4c880729c58932452e3dceafd889fe761fce6abf7bab`.

I checked Go 1.27.0's implementation in `src/slices/sort.go`. It compares each next element with the current best and replaces the best only for a strictly negative result. The Lean theorem assumes that the relevant sign agrees with strict integer-key ordering. It proves the minimum key bound and that the result is the first element attaining that bound. Callback side effects, nil callbacks, and comparator panics are outside this scope.

I ran `go run difftest/slices/min-func/check.go` on Go 1.27.0, darwin/arm64. Native Go and Lean matched the minimum-key and first-index oracle on nine boundaries and 20,000 samples per seed 17, 2718, and 65537. The driver uses distinguishable records with duplicate keys and compares the concrete return's key and original index. I ran the shared reviewer control, `go run coverage/packages/slices/controls/Extrema/main.go`. The mutant replaces the current best on a tie and returns label 3, while Go returns label 1. The control also checks the exact empty-input panic string.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
