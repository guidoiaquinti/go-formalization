# Independent review of `math.Nextafter`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Nextafter.lean) · [Comparison](../../../difftest/math/nextafter/check.go)

Evidence SHA-256: `e5752b5ce168aed3f7218b5cf54bae1e804f966973a78d52bb0f52eefa6f1742`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cea7c2ce29c35fb2a20e25f3382fe95ee13fc19bf8755fa9adaccf8e43a98514`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5f743f5ccbd5c62080aece3b1b5c7381c9498db2afea00a22a744cdcf9a9a3ee`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `72a86c6b6ed15876c2c73e694fc0c8dc2b0eaf3d88ed915966e96d5edd409d0e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a19fe7b2e8e05c11a559f01f3b415875de5812e505da67f439699e5c0120e2c1`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e281b5543fd018c42136c465dc8ef9d0b859bfbbd3a4f03261c979518287427c`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c961157087dfa5fa204746a6aa2aee5a75f79f59be8602ec5c794919fc9042f1`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a10868ff30dfb31f6699b697d7ce801620e85f699de5844aff1905c6362d85db`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `304665ca26e8c133cac106a415e2c85dbbd39217321d4f61d0eba30968597f31`.

I independently replayed 576 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The compiler-intrinsics-disabled comparison also passed. The registered reviewer control passed, and the source files match the integrated evidence. Previous digest `70d2c3d8c5ec01cb9373feab80df02d0495866d2ef5aebe3fb9a4ebca3d8857d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `655f25472f62a82dc73d7e536cb934e2f909345496794648cf8d3ed2a846b3d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a55e2f8d2e5e8012d98fb05bf3ab5268764e91805d8755268c5bce8166661c72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `927ad2881e3ebb45c14f20c7480f1e05cec4b2bd49b2b38c9308189d61ba08cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3a7e10f8a305bb781adc01d720ae4570b363bda2bc1f2fb376d8a94e0ddf3d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea036974f34d50faa309e0c66bcb5d8f356d930b88d54061304a00ed7e65fba7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37604e499ff581054f1181c857175e88000551df051c478b4ff19aa599d27a73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f24623f06c919f48dd4be375ff587cb5e61d2f682455a20b0be562d52b93da50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02d90f9d8a7c1f4e4b45b97a4a2bdd1fe9fdd7199fc7facaaf176c7dc014249c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f542727a038ca9630a5ca2425f91937992dd75cd631ca89d4da729e94e1cd19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d053a93d1f20d6ea38e1c6f8f36a2f0bf08dba6e752d2972305c859ba8dceb68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83faa8b76da6920a94168ccff0ad8135a6807c19ca7b7b65dbfe539391feb9cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38d44a5404084c0af59990749efd150beaeb15b96e1de3149a480369932eede8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e359b8b28c69fcf3eb7aa90d9992dda9820796b5b359494d977dc3e46c87b4ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fc6fff4683966ec8ee8d77953d140cd21832f6d1a9c01529d8eee95d61cdc4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3beb40ac4e365d5821ee5ebbb818e34362d1a2fc93a3d0eb233fb3607811e5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46f1cb0df24c772fdfc02c54654c794c99299791db158d6f92046bf98991abbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1937345fa08c35a27236041c410126bdf4453e6a1c0b51ed7e21e115b3a72a4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cb6d9f6a7f0bf98d910d711fdfbaa797d47f32d1cdcbc11906b47c3330e4890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d15b71e1d7374109e15f8cce0130f24119ff3dd82561e59b6b38d9500dd9c0b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc091fb9368bc9145e9b039229c12b870c2def8c8a8e807c694a1373d0b6c67d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75b3d382e11c7739ee363d003ae2db223a04c724e2fac457479799f3ce222f47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa7a28fd0f5a577c0c6e09b1bb7ce09b5b05f7cecb664da5872a571a6ffc9b44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a83345e7f03667ba54d67ae49b5f5703c12114e6139d1e3c577edd454efb9de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a8bd0a12c56c7bb9b84186c60503e777fb1e3f74ba5279ed34528b44ffa54a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48eef3ebbe347343c16599a8858a65d39c46730dd9cbea328faa75ea7291e95f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5b4e6698ef5836b6ea921322d687198bbc5d616d329629a80e717d0a5a90acf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49f190fdf525ea56f23126594bb900dd140eb73861b3256f4bb7a3bec5046f9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0161ef1312df7585caeadc4f7a58dea2f7d58aa8b1d8e6cb7a66f85b0eebe099`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8021a6b89c1e2736c757c76b61a361fa4ca8057670e28282bf342349b6e55145`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3389b70270a720f48c7195382010b515b1b4106188808ab057a3c561aa5ff9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4042129958dab71a17e387c7ad967dde10cd3f38f8d294355a8c25c7fbb0c251`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da683fb061234ec5a1a05e57e90a1b7bd3eac80ee0b6e7bab7b9d0e34a06530b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38ba25508214c996aa364b01dd4e3f89c1c1017873400f648ab3a0e1056fb480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74cac16a06599460c59edbb457860f509fd7574554d4521c665c3b57d5615473`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2bbf2e5aa5391c551ee2a141af8542b474f1ace730e1d006089da5615c0d155`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a9f5f5373196e8960021c2c581828d9aa2b9725f3c7a26bde3ec85d10d71deb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb1b01986d9174e92352b0d55c51b6a63aef8d8a453109bcf76c6a03b0766fc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5676c854ce05808185d219b5c79593a2ad0865226348b3c3a2781db7272a01bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53f175a27ca82b2385bf7b61787bfade622d7d596171e9f0c88b5905fcb54ecf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ee39e3d033c2aa12748b007005d84c73a80e8a4f058aaed46a50a1dafe088e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d76a13ba79fc5c316516a0b2db366e03367d98e4c35e1906d53e3ba93cf7091`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a2b54e2a142697d2ea6e7176d9168631e59190b348f8a94c61bbc1f4bcbb47c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07698fdd3298f46eeb13143012ac0d539d781c70058fb0c8f68aa3494b5f7d9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7df4853062cf4b975e53533ae25398503a58a0d6943ad0deb2f02aaed5fa7f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b323583ab39b599786b3d296ae4d214b04cfed5c660e17cd5cb42276a3924ecd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c352fef35779ce581c1260b54fac697477756d083098bc39546f4a3dfe76c07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2c19373a5fe0eda674487e488cf65ab01e6897f7c643025bb984a795d648aff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa27606f78bb70d940dc4628afa62542081b36499ffb65b16876f5c842584d37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74184bb6c1bd26dbdcc4f662a620ea3bff455fee3bf79a41c5df6424e7699722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c26dfa95a1a0bf9dbe86772763737731176859acbc3993577e847c414e8d474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eee395a435627f847416e721784949a7a15d87d42bef81c4a0b49fb192e7c6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3d0e18571a0a593e27eaa8e84b1a39d67e52f65f7700f0b0ceca114ee92624a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da2242f9e1f0c5aede48f58f110ef2c7fed13e64a2f18194504968918a58454a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d601271893bd088778cee8678a79626371aab5faf97edcbc0123ddb4777e3ebe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `648b569e9f035ab4bedda0718f95477eadf786a20b68fc84a9374fd497e3263c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd81866bba0c6b27b2552e1cbedaacd08e18be7a117773e6332dab185a814bf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fe355f29c20445dadb3e20bf216b725fdd336b56fa2f45a15bfa7adad3ce82d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3da8ee9d04c3460bcffb09dc12dc9e058ec2907a3e052e985d8173c68283a10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `532daa41b1c80cea234c5dd60f718ef89c361da7ddc8182f4a85e621a73dac40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf5f58aae1a9380b11f4f234c9eddbdff53355241a902356f6ca611919960745`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f2ef0891e156daa392dd1d394509a897cef005519ed579a2d3c1d76b370a9ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `401dd82eb91ad8facf91a78a037a72de9323e97e704809c444b7fd838f934e9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4f7aa57953456aa71ee70852af172481a0fb6370d17af79794147197c15fa92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1d4be342be6c507df841bc8db42f7e1ae2b8bb534c9a52ca60850a14f90b6fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21a60189c820968411ed7b5c1ce0df7df6a6676a88cc56bde3e2b4592db93f1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc5e0bc85475868e0993e999db1636e1cc5d826497fd62f5329cf88d262af285`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb34a4e10cd083f61a8676b15b6829409ea96c6d9b38040a21b2a3e17304d3da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8fd4abca0cc8be839bd0255d4947fab328a940b1636043e62dc78b744ae3b13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ab91789eb887065fb6304be959c117a48193b9cfd9668fb13315b1b0d3c3c3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12561efa1e75ae179c4dcc52d871a410d90b19d39e8f9af1abfdc20c0fcabc0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01e69959b46bbdfaa091c6c40da4f758d0940100c97e45c80e3966d2f931cc56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `876e2503b954bab66b2ac147795034c8d82da74f1a7e2b5905cc223188648146`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee6a783c2c66f86b11a15f95a9415777c2b884347bc5c47fe26e787683a91750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91f21397a8ac171f3c6e7e69f47aae47fe1b6e007006ff9274a6f0c8b20a5c03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b909c880d4500034449f92c708d03ace1da395ea4ba466d4e96bec035e3b6090`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46e8d37fb771b7853d95430fa3134e63aef043c1f33c208918a0d4fd6daecc99`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b1bd3b97d30531c6aa0c69268a7e1422b5f40d3adf7ec5e89402392bcdc69e82`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be60d9f9eac67e7db64a04cc5c223dd2066ac5f773f93ba1cc7c3f791682821b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd4447c7e7ce5c024cffd2ebb09a72a96ca3df7c825ce595e6024894d5d8d494`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b175243c27f68577fd9f9b135668a5ce8bac67f3d68c34298ef1f267e395c4b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66e5fce695d906e9003cb7eab9a7f77c63a70bd86be6d8c2ac961abd6dafa593`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a79879ccd55686230aa59a77a3e65f7cce1341b04f2d7b35ad56dea053c61b73`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66b17a39b5f407971f1a67e33de1de02454405da0c5d2674f71e94e603a08660`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db7f683f4af96b9cb09570c7b5eac08c4ff107d8ac4a820449967d41a9e8df03`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ada82cd349a2c413e05cfe14bf942c33867c436604dd6ff9a21bb0a3cf791c3c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5633e068fba6300f9a9d01137eb8c351b2d80d97a35c3bef48f2b1f3c6b8045`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a8b1d93ba81255ffee8967a0c5929fe030642578f0f1f21a8b6ddd6d2b2e859`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c4f9b4a9c597c5c364e8d836c60fd855f87cdbe3016ea032ec031daceed23b9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `201a5e066a4ee10fdea79717062a8dea6d4e67a8f6ac2ea2fd30b3dcd5e62ca7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44902bc99c6f07c4c44b2d02fb776373b0c8f68712ac845c10c40534299be69d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a067b8da19c57f23632e3d1e34687f81e30ceaa65d53c8b267a8ac4ccfc9e60`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27b8fb5318ec315c383f596a8bb6eed3a6ffc2f27c7ce518c9ea17788f974f36`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54e1c907a1516ba897051bd042d7e3845021fdc9243e37e1e17aef5b8e2b94ee`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `654da1b83d61bd645ba54f087647f08870b723ef0bfe387d9a39de9bf7a01f36`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f495429357572ab14f9c34136cd56005e050d7f94143d049dd97c6e95cd065b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c7054eeefb08023fc524fb725685863624a2d89e0f5c49a17fe3d4e17410666`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66908a241de641d335b19e9ac65ae7ec06e8ecc4065cb4598bb7cedac9574643`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `51b7e4a32ed6546185a51093891d48543df4bb262b4fd61bb1978aca2de6a1c4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `729d8b49a11cddae0c1e426c3ec56972fc0b82ca41054a8b868b4f954ca272ba`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7197175a137c0b4a5cbf7e4dc1e397944fc631a2f85ec0bad2f013dc30ee418`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4f984da77de072a5576359fe26291dfc5a8f473489e9a524d35714c3482ef1c5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08bd77803b9c762e62554daf2bcd2441cd24e528a10847ce7198690d169b970b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3843f215a107ed1f9bdcd02916b43f17306555f8981446851d59d9b9e4bb9529`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf8cd5a92f07a6ca678d99e88df737094ae2b0a76fe77c3556d031ef919531a2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `161b15cdde89032a30b4995720fd6658b83fb22f063474fdfc7353bab24b265b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d752e55c6f492b7c66406f3435bf76b67c577920705c740dd73be87c59f9dab`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ab6ce7ad451e47411e9c8f7e2b019006714b4567f5075352997868de4f0df94`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c3e2beffececbbd5b3755ae556ff0c38cca4fb7bb8f62e370ed1aa331bc965e3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b87a5f1de219da4d8e8f96a58cad171cb94d7aa0b88b8f6238dc93f2d2e42941`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `32d765ce99dbb0a1741acf247566b1ccb42aed0b1d38e1b2877e7b452b936ebe`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f204a3d713d02c77bb084b2c730a67f8b9a4684a1d03546b99cd8fb01ab43686`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `79f3371330b6d48cb2f223d422d8d275a2bb273a3c29bcedc2790a66cb3eb5e6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ba9ccfcb8ed37dda78d96270d7fa4917fd4c88974da6975cc1cf15b2c38878a2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5f4063565dc92dfa05a637556454d9bd650731a3cd09e1c3af76d1d6393daf03`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4d55d953127e6f9f0eb21091951293253ff30deed48173a38c74c45fbedc52d4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3d760bd8b315a481a63e1a58b69bdbacfbe337c97c2c1b64f00cc8fdefe1e33d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8a7683d825dc4a8fad96b1c4d08cc85857b347e64d65e5b65c127b564ff8b772`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8950b7d8049fedc8301611a04a4676af72e5269838666ee75754d1cbed689706`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5e2680006e4f6d9c1ad6dfb1b5af4c035cd1a9a0cb739c54c6d269e68be84537`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f92ce5dde24993cd3b4333c3e87ac5344887798c830d768f5d08a14960d33df8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `403114f18329c371792115505c4913ff6191c048c4bb9ffc186f04b2d5dc8899`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3675eee494a1ebc2cc8fb2872add7a054987247c115f78f2bc98f6c0364d26e9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a24df27cd3b884b7750ee291419d4aa0b518e7bc7beba6d80790f5ce94096674`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `824cbc41c40a94da9f10fc14cbdbbc536399ad3bd2e42694e4fa3af9cbb78a39`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7738349705972fde680b39698b03fb14e733c3dfa1ecd6b226148631a81d4b4c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `57d5c4fb5f9f9b471d2a1a22024754c4a646125ef33faf0c0e8fe4cc6dffa694`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7baf6e48e423e146e7cae0ff723a637eeb8a98139c0b98be7c3567e9eefc7d04`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ff083673507fa5778348281f49b28d3053a279ccbabf7740e6f656b3f1bf45e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f30b2f9dbe01497b419eb83313d9325075e1f91128ef759fa3988712a872135`.

I independently checked pinned source correspondence and replayed normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `19a42fea3823e9adcec6d33d971832f880ec196b5521c97b354dcdebfdf57d87`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `c4f5279c8ee0bf412e41adde127fb649c93746dd0054ba32e03d701cd6f730ff`.

I independently checked the pinned correspondence and reproduced the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `8ca6244e877921834b0177f460fe14290a3de17cf54cfa581f3f50940e516992`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `5ab2157fe11b83b28388adefb57615c0b8c9b22806062df1698cd1f0e0f547d9`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `9876c653d61394fc7e00311ec17ca0ec20c48a1d2a02117c66a61bd5f0c4565a`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `ee94bd1b5793d1a1e121267ae09ca55569169ca309bc88f1a66ff3ffdfadc7b8`.

On 2026-11-26, a separate Codex reviewer checked NaN precedence, equal numerical values including signed zero, the step out of zero, and the sign-dependent word increment or decrement in pinned Go. The model's theorem specifies the same exact adjacent rank, with the original sign on a step into zero. The word-bound theorem keeps the result representable. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/nextafter.go#L31-L53)

The direct comparison passed 60,576 pairs on Go 1.27.0, darwin/arm64, in each of normal and intrinsics-disabled compilation. It used 576 boundary pairs and 60,000 pairs with seeds 17, 2718 and 65537. The independent control checked eight explicit words for zero, infinity, finite and NaN transitions. Go passed all eight. A positive-zero-only mutant failed twice, including the step from negative minimum subnormal toward positive one. [Reviewer program](controls/Nextafter/main.go)

```sh
make proof
make diff TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/math/controls/Nextafter/main.go
```
