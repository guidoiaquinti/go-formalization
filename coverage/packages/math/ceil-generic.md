# Independent review of `math.ceil`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/FloorCeil.lean) · [Comparison](../../../difftest/math/floor-ceil/check.go)

Evidence SHA-256: `564aa4b7ee1699a79e985df61f0c40b558bb4c3606fc3a4ac35c7886fe4906f4`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f6dcd4f77432540eb274c936c67967f7bb3638e06280a017f32259b5382a7fb8`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6b63d273a73737d274ddc5ed524743ea70bf11e91bac1746dba33609cff1988d`.

I independently replayed 94 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 with Lean 4.35.0. The registered control passed, and the scoped evidence matches the isolated files. The previously recorded execution profile and reference limits still apply. Previous digest `7ecfc19a3f77c819acc80087631f4d9752bd5ebbeb84d3bdf126510b552d464d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `819be18175aa9e61bb1bb6d0ee4086644b4e0a945d8d1207cdcacb3e6ae865fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95d25409f00c82df304e1f24e9163c3770b1717d7c718efac368274613b6bf28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef836abc884f6386e7b11d391ac8cbd3345ffd083acec9cbbf68f98c5051ac20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2e66b6da4e1974d4f9e67bb554c3c7251092c57b4f0ff6545650298419830a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63a416a126ff028ea30466d8fb2b3c6da4f133ba0400da26f9dd875c4f5e29c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9b7323e2259ba31cc0963e4cfff1535634e407f527398f98593f6a510b1fd7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f358993429524cc416949b04d7bdb1df7745c9e1149e45f53cb745da3645b944`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a41d381f35458b7fea169f1807889d54b6e3d9257646ea4b9dc6006cbd4af7b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d477c4b89bb7c514d2d9c647c822f872a60854fa29104613a8330270ba291d18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dedd07cc248e9cd9fc96b8edb6bf6b2cf54277a92f1a9e23602b643087443cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2963e3de1358243e8035dc6fb0fecb448c1638e6ec8b1ed55ff235a19ede685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `476bfff4bbb9b659dc20442c132f748a3bad5c948209f86072cf3f20f03da740`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `221020b499998526c75b9b176cf28ea325a4b843e1aa14db5a0e2571e0bba61f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac497b6da32d2b5bd03d194640f1c5eeac97dbaac1129aac2e9dfe16adce5762`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35996c88d97339797a0b395dee93ac76517f967111853b5f64ad3eed72d850b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b25b6c5bb0d06223dc604c2e68988ce07041f0ccae7094f96e502e3cfb3ca86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac2e6600318bb63158fc62f2fd7b1c40010e1178ddba12ba2cb9048409df64fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e3b80e7a9e10b91323af993dd65f1feaa155616bc2f0bc69473a022f383883a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0d95bda79b525313f3d152a9393b7b376c4f16045de16d442d0c23530256b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c45b1561f371016cc8382e14ab52b21cd573ce46a2916d2e258e571a4047e458`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db580d4beb9e2152ecd9b18d7ecd6aa4eb7f23f133a35230d6fb9818287da4ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fda29e7cca0efede8ef9c2342a921498627d5507ce61fb7324185b2043241c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d5e51baeba770339a92586e73ce57cbca629b26ac1da4d2b3dde199ecbb3c82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d694e82bbb772a4f8352ffba79731744d262370d0edbe2ece11485f4c21d041`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b8e3c259bcba8323052c01c11deddd076d4e6539092fbefc4957c423f0dbef9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `381a765184cace27252ef02bbc7039cd3b1247d58573a2668a4f5d8010f256c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4f1f9b29c8508ab1418902b09584c3279a4e992c94eea6d069d72131a8333bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ca2d34b149d7fe308570565ff8d326dd562b244216294788dcb518f84cff972`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `737cf489563aef622070c900370d3177260edf7a5b90d4f4fa80d53601d69db3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcf782f5cd13755aa49a6c9d25554c519304d594c0c90d05d8db524b3f1e3195`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4277856384a2642b7d430f59d0a5eb9075fd6fdfb373c3ee4ae274c138af3084`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec817719a3f600f18d792a1bed1fefdcb43a0a6e7308248cce9c0943bc5f7a72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a2387c13b55975a107f9b7e104ea10b06e16e17daa47bf1d0c6c8737ed6581f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec8a533523729bc89072ee2d5da14b39c06cdaea56b9716afb87519f8f6c101a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e24f325b83c9a6c0756602c63e6a453afca7c3eccd3caf68d2f3cb62f075d06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab99ff75ff2829ab78af56ae9d51ebbbaf2cbc846a8de00ec784121cdb20f520`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `013df80dc3b492f6fac9ebc5e8b944238c97cb41d73e987d4a0dc957b8dc6040`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `868e6bd8ad0693fbc551e599fd1168ab1becad3eb806d2873c733220a737837b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e03ebc69a6979caa31cfe39523ea775afa0f411d0270bf29be04aa6b20eabb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `811600ed33f7c0dd273c67b42f1805a9aef709d8254b19494b896e163f5ec49e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a14dcc122108dbb7d81b18bc24b6e53ec85d0229f53daa0cead1da1a2f23c2d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53c498b117721776a67dd3113c45ff3ae47a24a0e6bd31d2d3fa1977384b753a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cda802e298d85819fce768d733000c3869c51e4c037d44da863faa4a193abef7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8a0be57c6410286dc24c835d0dfe68137a810050c2a2224abdf2651418795ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0dad38826d78336f6876c85a2b5d9b3f4ffd59ef238f8fc7bab21674bc25ff7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e7b12f9db9f11d255a3cac5eb3d540ad19702eae5eda7b7dcc38ae64e507461`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ac32cfe8aab4eb06ee42f4dc4570182498b2e7fa1e82d526c50cb866aee188d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11118247137a51c1d754273edbb42212d8de73d8d1b36c4e1eda42070d043df2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f1314f9e31ceb138738447627e61ee1ef2f5950e9104576fd8f6eb15c0d2527`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6bde57aa3ea2cdf6bc9effcd6fa22639f5dd991f7fcb92829de65c641160221`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `705e7dd3956a137833cd02f5e498b94e9af523c6fa0b11679904cb64ba2783a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adb9b6020039f62e0b869182699b00d00279b6b1ea3372651327935d9779e278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82875ff11b6c8a275eab63eef0894e6408b7a3af14972a558b194c8395464b5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f165ab0f8d0e9245957b69e1aa566ec0402ea93b8c784e41ef9519e1968ccf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fe6d4e01a9efc425603aacb474ba801c450993b95e112cd82fc5f5f7678dffc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f0988b79c55312ae97ab850034776966df41e0247fc72527eb0ab8d088f0306`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e72940299b4e19508e7d7e4fc461ab6fcba3da741d1fdf790a480b3a760ed327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `318d7059ede62fec85b66f84c4c19cb9f6cf7c445331a1f5f44808eaba0cb8c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a68c3789ec98616d4ce2ee82ef6f9faf099ed7e47ad2ae038bf815d3041a658`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `478483ccb64edf3a9f1fc26ae6500f6273e945b0a98619e368aa828c84215730`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4b0a51cd425f989120f4c14bf2daa2514545a4989abce4b8d6d6da489b73099`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c0edc0e3fdea8e7f3af0008d709bd1f54a7bffd12fc49196692d6cb73169e93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d26ecea0f29c7dca511ebc00a2e54561f34c95c92dba4d4c5fa82f8a43e01d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e6a01d36b5b0a5ce19381c7d004bbe9ffb30b2fc8694730cb1aae0a0f5fe2a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2adcb9853edcc65a90453c28d376ad58041b9ede7b4e5435d3b39ec3732c448`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `372fe9419394608c69b2c6b8a3d7927c2288199c3e36b896f2e73cdd532b4d8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e5320f5a41c02baafe73d3d4e0f390e5b40c3149f9dfe74657b7bbc20e9d52a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96aeccb6ce604a227daf3c8a1ac3bf56c7b028d5f97ada02d7fc2d3d28b1b4a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a17442e229127009004d67a0b9548ed19df4ef043ff200391cf838833514d02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ca7f9b5803dfe6f1e90fde45433977d69d739d1d680bd3bab74102d810b7441`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc86eacef642aadcb28d5fc16574b4dffb4c3afbd514cc390879c7f11f22c076`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `047e70d6dcb41c94fa5af86be501ea89ab254063994233a6dd5bcbed43f9c277`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9afaf4045d80dbf5e2caf1e686b3af290ce97a1327be3bac41f750529900d6b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9786b2af0831d885d0391b2c27315013b225af8a0e3c2ad8388680f8fffa3d0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8263493bfa3ee1eecb17518d5562b929b8c8b61f5982cae9cf17e06d6418cdd`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c88a85d1b6053dd24f6940ec032b055faf9cdd948b3024f020ca1bd0ed6fe514`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e47798d8311fa7d0530e5d66a44aa4efd5b429c9fc50c6ec56b9b72c06657673`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3a9e3955892f8a19cfb031942d148f9166a630dfb0266e4817d72bb29b55d8ab`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4f436daa020e6cb3a9866a272c3301d30c5e413c69f6b25d9acc3e52a73524e6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1b10cdc1012304871919892535d39b40e70aa9b14bae0ff5db9f155bf7b6bb9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `036cc08336c53c20ae5602561079e91232f1cab969123707abe266d42e17c149`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f78ba0c96750fc92f6425999e800ad221e140ddd98ffcc7c739bcd02aa816558`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25ebba0f6293c0249f62e946972ddf2e6da95a16eae5a4ed47fe17521ade16f1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `86b123d0de4af17756901ec83165f18738132664753c741af8f15971f6ae08a0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4232d874351f8f9c6b7c800d4297c84c9e63f95730f59b37aca86c32fd3ceba2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7c7dd995c7a2e8c59b4ddf7a59b278243060c6d2848b93a80cf87659711b408`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b48752d017c9ba03709ad7a3284e7ca7739f6253c4890c9c00d8a2a5693a4405`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc69a8f638a41d2bac7ccfd73f60f292d7dc0bc54db1f521a9dc03c703ff793a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `370e37d59b1406219841d453f468133e79d468eb5bd938d388ccd5e861443c7c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c19225e912f35b9af3508e2cba111317f6694811a4bae7439a950aedaa80994f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ac2b1fdd002a36bedcd7c35013b2694c61982acacd12ac9f39e9b2e8186b6ee`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4cb537a444971db0ae28e024431332a813073cc75d9f88ee627b7569746eb227`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `472370962359d491360d2516c0f3f3cf140cb52f1c15ee0e072094e979357ad4`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48190b78a97ed4d644cd56097ea5004d1a9055fba9355e7014d48885ceb551e0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06deca322be93e9e550a8ae0b6a70c4c80e343a233213831422e1a0f0f87f0d6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `097071c6205062c9dd5b193145c13b68beaab2d223cbcd6b3a8783b6b35e2d4d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5cb152ea67fb05863003095d39a5b6374919f6c6fb9c3a9c76cacddacab60eeb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0652051e64dd6f1a3552023858426d16bf467fbd3b6aff841acbf4e6f97bc982`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f033021a9439a7bce7cbd7d3259afccde46ca2abb9e77692fb02204fdce2f58`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `886cb900b53904f56392dce1486118268ca1780f2b212189f4e168eb3c638d36`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b527f0b1d5c69bb5af7c18951c0b294f2ce2f50e9ec1fd69849cb2c0a2dca6f6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e3b23d4c96841d5cc18b6b3ed80178d94d0c4e42fbeccae5461fd684586f5b50`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39e6e5b326e7c3364662111ca42c17e6f2faa9fcb296a6bbd999e245046d45f6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1ad26985de0e84b2424565002b15cdfec2ce878ba012f8e84d7a93e69d746252`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be174e4c9fb9f9205ff3303983dba506e25f91871fd3b2566d9dd75a33e253b8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4f27f2162b2f392b0b2977cc2ee4a00174cd4e231750fbc7bd562e2ed4a59acd`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `088a2659798a100d7a028f53de673f2818b0cd2783fd219bfac8be9be0da0de8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a53e87617b7542551c40fafad9deb75dc3d8942ce2f80f22dfac20f731724a69`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87f83663fb72b10b3ea98f9bec3240d5aa09f9241744b83b3d6fad812af5efa2`.

The private ceil helper negates the input, calls the public Floor entry point, and negates its result. The Lean theorem verifies the sign flips and the encoded floor formula on the intermediate word. The registered Go comparison checks the mathematical ceiling with an exact rational oracle. Its same-package bridge enters private ceil directly. On darwin/arm64, the helper's public Floor call can use native lowering or architecture dispatch. The run checks the actual private ceil entry point on that platform. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/floor.go#L42-L52) · [Compiler registration](https://github.com/golang/go/blob/go1.27.0/src/cmd/compile/internal/ssagen/intrinsics.go#L754-L758)

Go 1.27.0 and Lean agreed on 94 boundary words and 60,000 samples with seeds 17, 2718, and 65537. The check compares exact non-NaN words and compares NaNs by class. Run `go run difftest/math/floor-ceil/check.go` after building the registered Lean driver.

The shared control passed eleven fixtures. Using truncation as ceil failed three, including the smallest positive subnormal, whose ceil is 1. Erasing the sign of zero failed two, including the smallest negative subnormal, whose ceil is negative zero. Run `go run difftest/math/floor-ceil/review-control/main.go`. [Reviewer control](../../../difftest/math/floor-ceil/review-control/main.go)
