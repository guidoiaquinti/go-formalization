# Independent review of `slices.IndexFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/IndexFunc.lean) · [Comparison](../../../difftest/slices/index-func/check.go)

Evidence SHA-256: `08cc49fbe31c16309cc7f1910a797fa951cb5590bcbaac52f0e79c74cd7c63f7`

## Independent review, 2026-11-28

The source stops the forward scan at the first true callback or propagated panic. The model separates the pure index and call-count properties, while the differential checks callback order and panic identity. The five controls reject eager evaluation twice. The differential checks eight boundaries and 60,000 sampled scripts across seeds 17, 2718 and 65537. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `3cc32ffebddf763fa09509619ff473f96ca1ddbd62229274e947447d7a8c9c69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c08206319b9eaa375db8a8aa3c9b9c762c8a974a149f1745c50d546170780ca8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `431dd4bbb18b0a86022550fafd4d1ef6e1e61079f27ac673b9a65666bccc44b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca51a92b3e05774fee49466d7f00f608bc96e057e05f218b7e967735ab224e1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aac72e4940c62ec3f96c3016bf67cc7727c926678f0b2de74f1cfd5a4c876e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86912e800f9ce00adee8b7aa66c82373ac5b3319730746c93516b1359b5af44a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a0239aecaa59e58f822364519a2a309e10aac01703f99e599ab2705e1e6697e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a74cdceeb0a5161ff14c8bcd4956f8898f9f988c66a1ac0c18171cf33a8bdfae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c994e90a0ea49ee2f6fa4f722f3c58804495f85b7a28150761ea6d37c8e9a969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b8baefb4c0cbcfc850fc63cc664914ad9ad6ede6c350fd36dda33e1bbab7452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02e2f28ac4239b6d7e212c61cc87e85b8891b580887d86daa4e8a8ec61995773`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4645dfca3ec7b672a5bec5c328a328da82145945f57e6f26f13bde391f5cb872`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d31f21329cbdaa1963d35f1a732b22d58b0f56dcc2b65a0febb12ab02f365a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `142859340ee3d5b5f0419020d3a07f850cca662e3b015a83a7e058dc3676d6ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7be6684925546381491c45181fd2279af8cd0d8810e10fcf905b3c35d73b9d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c76c38c744ebc5d7a6405a4c767c9f69518def5dff296ca3d39b2e64b2491327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c21e891c4325e52a39dc12072d3e0b699b8e739cf7c348529b4321d96e149d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc234ce63eae8258c6570641d0b798edd1e816d0ffbd030c87d3aa527966ca2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14d22a4074c9a9af9441cd656f4513ea93a529bcf9ba65994ed22dae6b80495f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbc84f75ec45b7dc4a9c9f05576a344fd5c95a9f1e739dd00b80f215c38e34c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4deede07b39906b5c7473f18bf753a07c3fac3b70cca4f4f1b5b052576a771aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f1d9cc484ac30345f8b5553e03ccf055a5e554da094514cd7dead18e635e310`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b44fb0c314487f006f806d7fea0bad7844bcae5578bbe950797e475692c994e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a0502715c459b26a85c7160393a369fdf6fb300284f3edbbac749fc91f9c1f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50135baa5f33b492562bc5a482b2cfba8099c4659f4d7b88ec20bef85f220196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b841585a62d6efa8af1586c3bcf68a2f0a5b7c2fa10fee87ace83691a6d6d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3f3069d1b2d17342a0c8b714327ebc7dadc524ff6a52cebe429cd9926664495`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14e2fe1098843abd28b4096938d6e9be2f3ca2ee408fd7dcb561657be2554061`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1ee28aeed434a8f9a80325461851ff9c7154c3530a734f6e9cc914bed57db09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3844ff929baa5fa8446964c537bb39ec93d472d8326a153a0e05a123d2ac3e60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77f42dc127c785186d3d42a0c608b43c3f5c57c32e1c320022159003b3bb1c30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `774eb0309fbe2176039608be89ca514277f307fe97e30bbc18d672e38a683e67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9baa1208c1b9b4640109cd3aff5aa737959839d21b393b513d05c9e6131f49c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e156490d8459b847e576dd28601540982811901b4b4f67707d5b5d3ba3590cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2813617101ab32fd33e8f1e7a7df93318b38505287054d4fe83ad4ce120a83a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbed630402c1f8cfd2baae42d8c9a2ff06cf6f630358673474e55ca91ce20e74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1a6d690dfdf251cc89a0de8278ee93cb9cf43afbd12002f58f819a88088fb95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1300421076ad9cc13667efde6034f72d0c6da0262e500f4c1bd9fbe8e13678db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e53f4666d468a42f81c4f2f8929238a3e1ea5ffe0b20a9c8aa73664b6c2cf79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5c81c68ca88b1bff57dd90df9185ddb381fe30c68ff619fb0bda6fcd19909d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edd9a9940b2463f27c8eef65d0b46837d1847ef13b73d2214d80349173f076d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d50aca0f6581314a554c8c29c148f1442f1d8a8420c1d5064f7d9cad9e397b39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f260aad94d6c6531899762e70ede58fbc0ffdf752672c78847cb444fc1904e1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de5a0b9eecce435c1ae0c3810c0323a904e751eaf88d52032e3d7a95e9d87490`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46b875ecbcb0c086b45e486fb142677eaf4b6dc9153c4b2781238688b541c3ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a4bae74c2a3e9fff2d21a243ff5e3eec371a8479b2e3c939865e11ee1f5def0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `526872d099837e2b7aaf41fe090aa8175866a2bf72efd4129d10f8df36ab81a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aba7c11e6dd5a3feebf6bb25c59423321dcf0eb8c898a6b8340d03a7a66e24ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfe7844524a4ee6071ed16cbbb5d3481df8601f7b2acb26261af69ba7c36db82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0083367dea4e07b4021c1030b86cbcf599af13d7498dcab41fa3531bee76e97a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0f39a9b6acb8480568f3f7cd9aee335b2fd91a5a32bf0550b89cbbb9a44da9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da6092d14712cfa7d0bff21074fcdd382f32f3a6f36684d14a746486c30885c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3002497b1f28e9b7474775832d8ad8d6fbaa62c2581e1ce1ccec0db398dea0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64b3d261d9c099df85559dfef4ad515ee832a7494858b479a9bb6e7dc8e4d01c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce3e6328e7cbb146a6e7549066a12b49181f92e35ad2b126e6476d2f0cb36edc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2582e85692d38d2c69d373956193e7a1574e417793d6d06050758297b7eb3410`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3eeccc1f3b0dcbaca06020b4fda97f022b974c56c6fcc2e5b71ebbccb247d532`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9f17ee38b411fdffd51c3aae919375b20ecdb5087132e5fcc8e22557b2e09a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74cc6816c62647e6ca0c0c7b4642bcb1a53502baf2f054797752cd71e14e9348`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50d214434d58db305636a5cd74e03481635173a6d719bb34d382a0cab291ec26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d206e68479e88832005dd72d0b64f85f078301313774a8b5ff64ece8df1eb8b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6cdc9c6c34aa762a6bf694e5db42deb2cc75e8f92d3541bd3da660d71764cf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f87b8842f08078ec9e03448db4bb8412b7b607bfa9213e18c8ab978161b645f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56738317459b968cef6af1b5789c3b17b1670ddf61b7a1dce3509e00baae7d62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3f0bda258bc350488328095a864e684258a643a23f01f3fed0c88eaac4e96e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a88df11806901e832f3b9ae994ce6b26b8afe211846f1da280c04d258fb02ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed7dde1102871ef6e8ec28ab6d83f2c29d637ae831ca46b2d50965c7b1446ecf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bec75433d96550e7b503a9dc093d1f5a76b253eacf7d3fc39d0d750cc0ee2877`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8d04e2754107d33e469ba3e7e516ce8d1a7ff682fc2b24e0b61a2225b5f57c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d18a9fd4ba4d4ce84bc90ae5fab611333850c11ba3ed841ddc3761a6ba51f07e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd3b93f0091111431745a58a64385c974cd33e4a0443a463cbe341570f2f8aae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13f7c506904bc72e0800b2b2f89170a77ffff4bc0c6a9ab444464a7a90f12e3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e51ac9598b75c56cb86235eef1bfb92a1b21b6a1e4117b4f6747cfd37712b127`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54e70fbb46ad01ab6da1c1f9ea46fc6daafc33ebb840863fc05f14671fb7a729`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94c828468d074a318379bb12d9052cb7a6b7c6bfb07b50e36fa28537f1ef5b8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c3d1b7b45102a14397de93c5588e6ca5efe3cdc4d9932bf9a03fcb3388aa841`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5eb346f9eb75762e70fc3103cfe470e1fa989b45c3cf29021b597b1c0b020376`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `76568385bed6ba54b824ddf24b87709e76d5acac78d559fc517001eb0c54cfdd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f89226107f6400c8c2dab3a708d3112c648ad6b35f9c9b9eb8fa629828ad99a5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6b74c8a5c9da72b880074e536beb8c2a9fa42dce5574b42bbc24a3dea23c3b8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ace6ee75812db9ea11fd816bd79b41b64131e4875135abca7d5da5c1299a310`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d9bdc188a9f40642a4dc65290a8472aa9195ab8283e1432edb2923d58d4bc93d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f5f0ea73a6c79d28ff3e7b46be3e8285154c315ffc91fd6cf044ddef9c903a8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9d6cc7700fd9c0668d57d5e97e8601ae4ea63a647c959491cf02137a9552f2a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `769cecefd67a6e87382c1bc0b10bcb6a22118c4d4033a131b6a85d18890c6383`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2836cc2bf4429584bd229d62d6b131faf9e4666d84d7312d9ee0f284100c0371`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `808f571c25064a2fd762220b9514f930b135931ced7c6ae9e44314df67f588fa`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4fb36521e46c6147a874e3bc5408b347a7d5b7355caff0a0af3bb90eaa007a4d`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8573db207810d6492ec932e57906f6513d5d6d50e03586e88d7b45b2a4db248`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7bbd884cbe713b412ed557ee979221dc66c20f68929cee842edaf73855156690`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12cc222372ba1de6e8d0594b7a5f07efe46df6bd19e4fd99de5acfdcd058bf67`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a546b57bf0238dcc34ce07ee5e27445572359240c6cf2c242c8f839c1987c34f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9d65ce750095d117d05755fb4c8e2e6c3fb37723d823e0d5728bf7da4371b453`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79e8ffb87d5e5ce9f0c03605bfa057935323ae6b0ab6f225b335b540eac6891a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad0322311537053c594a1615ad0d401f0d7405c43b6329f3b171cc65be2d9a3f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `611e8c22acbefb1a4bc13f20548a05d67d469ed87bfb2690cfb352950c177549`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c79e5754e0d8e979a8b7f7b03cbf11fc266c8700b48f72c12082b78c22cd9ebe`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1182e20e077cf0215e9cc22c1a47c3c70d3acd42d577771821fb3e5d39ed5f4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6bcf0a3375003d44f4c5aebb06c7d196cb4a09f860e69e622190e763d9e4b1a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94a8deeb5219dfe0174abdc14c6e46a013201adca994bb62ba8965ae67078504`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90140887435ed0af12766698470eb96a8de0c074c6455fa1ff0f2115347b2c1c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25bef804c4f13403c0e85e72fb1698c9cde2edaec01b1cca71e4a65271b12135`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3910bfd35bcb1fe664da5838609b5f02bdd17f39efd2eb23dcd2e4fc1e6f0282`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b81480cc3b76d07f7df2aa56c42c63e2e64d2ac8d9091e9a5797db2de8782873`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2247a570d342cae6f7f343aea8b3199cb6939cf23a51070f6b0d04b8c8064e68`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5407c3cde25d0c35b1a722a5412afbc135e0b33d248b1c9aea7cd1de50c66fd4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ec23378009283580403a3f990270e612fd9010705925a350b6f260947dbb6f7`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2022c1ffdc64bde1c5c33a0e19c38118cb7ad9dab1554597059ed8537b65e74e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d47b45d13069893dd0dbc0bdbe3522234ed6ba3c93eebdc9965d0674988dd96`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e24b854492839f8f470b527407caa64cf556ce2a695190a5e389f07f2226f706`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d6caea0e881217a29fdc47d02675778ee0e2e57536bb0ed3aed7833f447b875`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `14914829619ce51dab7264aa59aa3f063e4a5bb907c34ef2b5461b5860ecfa6b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `459699046bb960dee82b612aaf01a29f0ff4f9cf05ab43fcbf31a13acfe08f37`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `805dc64b220cb27b4521c414c531dbfc79d6fbd446e317edf0e38599b223258a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aaea6e94c2511071b8c3645a7a145b1ec9c6cc0aa7142f9af90876360e9b4aa5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a366e4319ce35bb6303def44e27e1fb4f6f61330cf58b97bd7233f308b105da`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d61978ea277a7293ffd2021bb54fe94373119fe570237888f1c666eb9935ed8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b826acf8f392c475773ddd9c128de8c48022c3590759083a79071e6fb08efc3a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f5f16cd9f624525e9a20c1c5cf82751ecec50932d620c8bbafd092e719defc39`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24e5997c46bc0cc366e47f8bf0d10a4023382e08f18634a6bcb70c38b7e0a413`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `509d136943e8f50b5846382a8fdfdf150ae22b4a24c260b064298e577bc1ee95`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5fed572f7a58c0a28c860f83128ab02aba2b9a0239d21baddd7611054e45decf`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07ba69d69124a8bb90a02fe4e18a768f2e08ec46a019de1d0ed1d32bb44aff49`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e19a112cd523dba0383ffb553059803c1badffa355f485982a0b340d10e3063`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ac83eb0c0516c6e812b33adf9b433e4ff827dbcce31af9848c2f37258748749`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bfabf3c14b165fcf46974fd5680f9ea251c0ac7535c5e3bab5a1702c8318e93c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ebded020984b3d4185937f20b4607de68dd2fd4abdd49b1b82962a0ab3cd5e12`.

I checked the pinned Go 1.27.0 forward loop in `src/slices/slices.go` against the Lean recursion. Each false callback advances to the next element. A true result returns its index and a panic propagates immediately. The pure theorem characterizes the first true index or absence, and the call-count theorem counts through the first true result or panic, or the entire slice if every result is false. The model treats a panic as a category and the Go harness checks the payload by identity. The claim uses fixed elements and excludes nil predicates.

I ran `go run difftest/slices/index-func/check.go` on Go 1.27.0, darwin/arm64. The driver independently derives the first non-false outcome from a backward scan and checks Go's call order and count. Native Go and Lean agreed on eight boundaries and 20,000 scripts per seed 17, 2718, and 65537.

I ran `go run coverage/packages/slices/controls/Search/main.go`. IndexFunc matched all five callback fixtures. A mutant continues the predicate loop after the first match and fails on two scripts. On false, true, panic it calls the panicking predicate instead of returning index 1 after two calls.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
