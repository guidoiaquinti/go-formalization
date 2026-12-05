# Independent review of `math.trunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Trunc.lean) · [Comparison](../../../difftest/math/trunc-generic/check.go)

Evidence SHA-256: `7fb0173f0c02f89ab6f6ed0bfc4ab8d68d50ca053aaa0bd9414658eb2f1dd8f2`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c60b659ea3a785ead72e08c586a1e116daaa50755c274579a6eb94edc74bc788`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `06d667a0c2c45511e2aeabfec9fa96d49bbbe9b0fe26ddb6df33925fa286825b`.

I independently replayed 672 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 with Lean 4.35.0. The registered control passed, and the scoped evidence matches the isolated files. The previously recorded execution profile and reference limits still apply. Previous digest `5c42d155c7a3ab58a47d7ad8ffd4cd7040c6e5629ac273c74b2053fd089be1db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01f75db055532674f3b4f6413d9c2a647a62db5c1e07ea3fcbaa223f9859ebd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e3d1a8d90f4429fb0282b9f6355a4d2ab1284bf13cdb49fc57b4ab84d13607a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cccc3750d9533833aa4edb944d7ce777e2be8714e76143ca8e7bde5ee438801`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2e33ab61a6a2666f926eac4b19b31deef1b1c621123216aebe25f9f82ec53cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d66a172000a2ff6ea8f1d276fc5404854d60b976c4ab050eeed71584ff7bb534`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bd424bae7fe76f2f5b59431858ddf623cdc80ef9561c5c0edfc43b1d914a057`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ea6d16085b0cd9529dd14c40c3e407e092d1aec114638bead0f3bd101fc5771`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13d232b4113dde0a370c0befc04d0b1e6127da85e6426bc292b87b9813056cc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e03f777010ddb243ae907e837f541590d1fe7591e1624ea5245ee27a10d9eac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `857bb49a3a86db8581e7b9cc1e6f40cb27e71c3f62e9ce7fbb8cb6630649a608`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79a68a3c9ccaa376e3494a178f1bb2469fa23774c64238438ca5f0d8fda65f76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0168d630517c7a882c09ef1e2afc0a534fe803a3e226804dce0dd0375c01bd25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6975666e1f01b0e941f5a440cfa41334587515fdd8cad267042fac1ae4acfb19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `467f3309c380229c59e4b057792828aaee34232269c6086cc2436a7f6dfc74e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca627fb213439926824ea2c3f27a35c115c57c0479391e050a115e4504dd0857`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a224dd92de11de497bf33e82673bcde9ce39725103885c8c2a2e46e6ed9f080`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0a925531c48bf7ee55224cc4849858a9d47f546357e58544db01848a51b5f5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f45f1293c6f97c9a9a28b706285131c6237ef5d6098cd269ad38e3194cb10f0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc92c6399fce0bcec73787d6dd1f20db710d50c70a17a908f303057067ec64bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2e0a79508b36c665994fa11f83997f83b7e6703a7110f18fdfd4c10570fbe9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33fa5ddab968d0289e9eb7f82e390c9ae8f91c0a91c93bb10591678d16ab1e36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2253213df4df971d08f334858c9c86dc7cb04e1fba19624fa484b19d590bb0cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a16d3bc9bd031629b1f46a4e62a7a2faf46f8f39582f390901ec3e3c7ae9c31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f04e19bbe470d383acaa3ac3eed353845b3d78512b919ca932fbd232323fbea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bfe2b743b25770ecd81b2fc289438d4a2435c913d690f71a9867fddd084b53b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `294dd24c67e89a720f943eecf5eb7603bad5164ada90f6e98dc65e502346f8a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c69a863bc4010b20576984a82a71de0bcbd158906851394fb2884915ea76adb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77468ddd4a98189efb5c8c87ca246685b42111c192be63c697d8ca5e68f7378d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38920c847436784349dfe413598cd30f6eb9259fba9f7901ca5ee56fc803211e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1e8809e934c616503ddebf054b8e0727e056a7d77a6ac8234a5b143f55520e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a08483b17692f1090aabb02623d262b2b2411d46238fdcdff618af0a6227237`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9db9e65b468c49ee372c2020edd96c7253c18f3dab86125e33941c316bb432bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bbfc4b41e4592f4bed5b86f39788cdfe75c20141af900e667457c966999ed6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `366505b34a167e77c7cbbd5e9237d5bea2a22a8ad05961579204219ab0a74974`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de1fdae964d32a9cca9d43778bb6c93bcb22868dac525158e57a3540c339a209`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `893be3ec6c977ed20970e7dea8534dd3065952ec545bfe24dc608ecf61cb9d03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb64b9526c942419b2979eafc0c935fb6b7435fa0e1d3607ffd939265fdfbf13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b2fcabf8952f507716717ded5bda9a4df75c6b96f51cfee46dd773996c9b800`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58c835f9bc562e6db7ccc8e10d1a71da0635521531949fad87df9b55ca5e5f24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c82a0649e52a514db5551e39e6956d9bf009d54795d72cba2956130d4e25ebbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23bee462619cdff49d4f9d5f6e67e1e3a2de47b28b1713cd66c667cc7d9673f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f432ff81e1e5e8147581476246c0f3c8c8f85b227e88ee8ce8577d84560e70d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfc0a2f0fe85246324885f9cf3da7736a582ff4d5da3a1aded0da122d8188c92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b748d6b7e10444bcb441a92259bc24ec7263c007d238b1000ee197e872342793`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d47ffd6dfd0efe4349edbac70eaec78d5272bc3c32adfa781865e9a34933f4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43cc07e482075ab9ec2b2885c526db2da28004d5557bb8efaa69f941cff72afe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74d44e074e303e3d5377ecdd4b7b54e1a272236b35faee39545ddbf130f1df3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4222b851aa8847e9a256543bee8038d6f34db7de4456b0082454845d6a084a89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72c6f87b59b9f5d781a3f6a4e4e1c3a3857dc3fd60c7f4c33548461bda4efe4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `358124b84f654133557f45c097c035726d9c92812486c9b4ce889ed25efd2b59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9632e14deb4880852a327a8e1cd869cd901fa4357894321c202d1974574daaf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6312f4c40370a0381790e7a863c66868827e02bf55ad787d091fa5db05cffa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7283945b2dcdf6d6729bb0cd747c2ff38538fd7bd82af2df9bf9b9fa6e5986ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1de66c3e2beb4e3fdf136dcf925654b0666669dad07d679189a88e4a88684e1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28c8b82136241a6118fbd677044ee8da005b998868003faeaf95a621d79bf178`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58ff7cb4882393eb670b91e595f00d6ee0d8dd8c7da72665be38b62837c2137e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad745cd27f799e00ae5e0d35c312c46d49e4fe0e2457f91dad57e80ad7c3adbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29dd8d87d3587aece7a2d7f62cd0b99ad960d6d3e9512c1f91b311f7a238782a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f9fdffa72004fbed77536d6b5b37c026b89096eb472d2a87518244b545bfdef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edea13abc5c04af0896f5a53a578d6a8398ddcaaef517c1753285d7691925313`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f409faba2f3a0a04739ba0c113fa948fde44bd8d57951068f8a13df054c7103c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eca5861ec0dc0c13eb882bb61fb520b5b6317747e21b61da2a91dacf36e7d73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2383e3ca21c6b43970d4cb90ef8a62a392b23089654e7433256992edbf26072`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `316686140d3e6ae8421d897605c693db802349a48d01d740dd4f972916b8724d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df589108bfea335601c71db91ed58bd5ba25e266025fb961c0f2a741cce415d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5158ad315f3d4ba57ef54dc2910612a5ef83dfca69adaf67323fe9732aaf158d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e9ee47ad5afac0be092915df809f86eef73acca4f14483b89b4a9eb315d40e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9df6e5995acb7a3c4f70533d72a34c99a429d0c9fd7845f1f68194dd7843f547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26f48d0194ee10d1209356eb82684efee839138fd708aea5f53fc34871f324f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffbbb34c4e280e0bdcbc81b3c1a73bb494f6eba3e96e01ccb5cea1fdc0198b77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84ce9db79f714f4345fe6979451ab219db11e72a975f3e6ade7cc1da4f6d2fb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07c58952a2c3501654eb529727a36b11ac00bd9f74a6a7a7aadbbff4991041b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cd2ccd94264f2ca6bdd124ef01443c0db0c8e6260b37eb6d123049fc79a30c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `228ef789ad031c3afc9ab2f6fd995f524314e1c0734c1f0db0bc8d0f5638b7dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba4dbdd5757c9ffb264d52dc79a74d77e7d198adedad01884b9d0f2d360004ae`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b22c6c1ea7306b282649ceac513e377f80d336953fc87b61d64e71ae50b44a3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5df314114fc0c780e1cc39291983b7aabb7d17da729ab269a0a7fff32b614028`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bcf62b21fb55a031f1606694eb9740d91df146c46ebbfa8651d683567052717a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2f5d2086db1e73207285b86e19a579df10325577c8d8867616e169d19ba3d6c7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9b61b231aecd6ce50733c41bce09950eafc1d846872be5bb97de73ed8342fb3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6836205e85e98423b37c6fa01b5d21d708f3a7f1215abf7aae4fe3ef164c4d06`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae137e5ce869b77c638dac56978cec4cdf786828119b38bad8973657e396aaa8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8ea5a67cfaa3bc30d84d7c3864392b504f5b60017c3d51f604ccdab8ad1678c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aeebc29467938151b1a33280a6160611bedc75f1ea43d3c4a5bf4ce6cf7dcf6b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9987db1dafa5eb3ed66ad19b8ae6404e66a4fad3999a89d7eab2626bd2a4a337`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c0db2299d0a303fa0b4cc48243c66e4477fc663df377028a1a0c7d76e1907ca`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47f9b255d83cfe8eec2fdfa26784646fa101a25c1e8bb3270e6d597101c92b4a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fc76d50c0f3a2b90d5aa7446b26d1613cf8cd884b51323d03a0a709cd8aad914`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f63a873ada796d94d73f7d42c52f6e6fc25205b6d8449d023d0be84e0ed32292`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f80757f269001e28accec661a4ade5d5b9efd1b0fbf416505720dc27e298ca5f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ba7ce7847616d5c1905a786aabcf0e44cc5500039304517bbd5c9d54ab988c7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55a24e31cc945733c90e079dbd2cf069f723aaf96cacccbd2f71f877ab5b1fe8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f85a728bec360072cbd6bbc9de10f02e69c2c8782ba6940400b7d4c35ec6355`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5af8fba2a170aa371a3deaa8a4aa481f918ab07094dd6ee2c869bdb15a0c2a9e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4a150bda5bd05efdb372b09c038f832917494b957c720c0d94e3ebdffa9bd414`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f57a26867af2b1759030c7f131a38b20e7c19b9a162d51db2f132bd50941fe0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d53e0200a6f226e02bbd4f4e1beb220c7815b42e3ed91829d1b5e5675a99072`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7710437494294f0b435d169c1ad522d23e6b3a54559bc9a5642337a2696b7cc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c37e089337e6cf7b8dd379a472fd41ef91d56671db6d74a9d6fc07e72d855cc0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e62e10e48313eeb5d7555ea5ea6104f0c62391155fbe37f0f85c121ca9469bc1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f74c868f278890ac420ba50f6a0460137d65d2211e1759791aebb0ad780a8862`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7a93a2623fbf87d9f14cb4e9adfd389fded69fe465f35bcc7a82fa2119a16132`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `648203800741c6de04d1ae4586c43ca09f99c62ca9b7ea2655e37e2d9b441814`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1480d24d9b6e64f59d335dac3d35a7859e6ae2e1d4ef8c8bd28ffa2f01429c4e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ae03cdbb103956079bb5634b195d067968fc2e096dd35b56e0205922b52fc0bb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b664458387121cf60619707c05a4d28994c948c1848545c0ae4118808fc840c4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cc009910a605978bf49b35f099f105a1b1448ca2d65ca26228ef2b23a1fc099`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `29ee2654f2343601fc144992251910fd24b67e779f2cf674b5a8a7daf99f4538`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3a8e14a7c06ca310cf2dd293faea73aaba7a1d73af1b90b4ba215ff864d05e21`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `85928b7921ae2fe0187009cdd018436c96da4017be86207e92ceae0a9c829f2c`.

I checked Go 1.27.0's private `trunc` in `src/math/floor.go`. Magnitudes below one return signed zero through Copysign. All other inputs reach the exponent extraction, with bias subtraction safe because the exponent field is at least 1023. For unbiased exponents below 52 the mask clears exactly the bits strictly below the unit position. Larger exponents, infinity and NaN permit the original word to pass through. The Lean theorem proves that the mask equals clearing the remainder for the appropriate power of two, including unchanged encodings for all exponent-2047 inputs.

I ran the normalized target containing `go run difftest/math/trunc-generic/check.go` on Go 1.27.0, darwin/arm64. The test overlay calls `trunc` directly in the math package. Go and Lean agreed with the quotient specification and numeric conversion oracle on 672 boundaries and 20,000 sampled words per seed 17, 2718, and 65537. The comparison includes exact signaling and quiet NaN payloads and signs.

I ran `go run difftest/math/trunc-generic/review/main.go`. The overlay control passed ten exact-word fixtures. Replacing truncation with flooring fails three negative nonintegers. Canonicalizing NaNs fails two cases, including the signaling NaN word 0x7ff0000000000001.
