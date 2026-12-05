# Independent review of `math.Inf`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/Inf.lean) · [Comparison](../../../difftest/math/inf/check.go)

Evidence SHA-256: `3dfd0425063719803f51c4bd4a9f82ead6a160e2e55d6174107fb074de79a1e9`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2291b6876a3bb58c0bf1389a50863f6166d8ec6e85f843b932ef2149c12eb00d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1ad4084e69a02f248c80b85098211b4271d2b811d0f38ea751d21af4c5fe6666`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b7e85ddb8ef2b9d188be6a6078f3c8ba01c9bcf799a1e1fd7645de4bb64cb5f5`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `14b1ae77aa3ec75789854f967658ef60734111972c1abaa87311a60172f7440c`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a7211410b60c94837194298b41bd199fd5b11bcd957895dadea42fc6dbde5301`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `270f51135bcfe0dff205386d3130fd3d68d0d75571b5c078a7f262e4f17f3be8`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7009decb7594fd98ca19ce67d4938fb352d59796d89348eaea4128ab09b053f5`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3bd2fc2a047621f6c6500fc0e0e925568b991318a40d9d6a7adbad369913cb19`.

I independently replayed 9 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The compiler-intrinsics-disabled comparison also passed. The registered reviewer control passed, and the source files match the integrated evidence. Previous digest `483a7b6b96e0743ccd25f20b741652678a383109bb6e8b7132a5f617d73685db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38de3f0fc5799411806597569e449bb1a3e1973b0e8487aac9c28f24a283e4de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26aedf8a2b1ff2d2f3efe3315d26570bb88d3ab3b3ad2bdb089c6489411b29cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d899bf9ca2eedc84ffa0280285dd00a2a64619c0e0a759e5017d0f0912a7076`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d19e6f5fad899a357beb7bd2a4513506724c66d282390b4fe7efb5108d260cd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c01530d23b98bda9f88c7bd311ff0e4419dc83cdc438d13c7c42aff6a3a995e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a42e9403e7e5996b625ec927e704ac350a8c454c3de73fb1a23d0da66ea5b5fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `042b4689aa93340e1011420f9fc7eba654135c4969f3969171b14d6e3bd9915a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a748970250cb50d240e8b53ab9f311b2877c18a1336d43cda5c1a911e31a5efd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1da12869d43e423fc25c465496aac5442beb629120525196012b0e410228022b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `832e07e607205e2d8e47161cedb2c12cdcea6489c1f46c120e80c7257638dc35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `395fb8e1d1860f5cf367bcd2cd15e895f4c81860f6c868a9b944c7d0699fd33c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6404d2690951aa897e0b975092c0199a178d1e287e4a3beb9ec60c1231fb530`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `787ce3f0a5a01faa7c3b58f0d820c4c541efdc8908b5893cbf845816d331e295`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `848728eb9ce297b09c5d1b73e8d7a3718bae8638abd046851e5837fa0025b7b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92f802a0086003da877c6c96a4a5fa82aee3c1621c49dbb581d760aa45f08ba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92798eb46fdcf6073a5515c172db8f384e26a87a43730673e2bb6579e4c07584`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `150502a272a821ded629a84e1e37f67e17ef662fa5a33daf4e2690cc536d4c63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `609d1efbe7d3d6f6ac01a4a75af699ec041a0ab610c2fd1ddacd2739954b7c89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cd950992fc5dbac430aea63b16415af2794a5eca002d9be3d25ffb738d104cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c90f4728a2d9f9e59df1b5e20b825999e9737e376146e030e0f679df9cb5bff1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `461231400f32812c2e746d0857ddde6d2be7b3837cc0f78db8009662851a1c0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91d0fb4c4bd0ad21179a1a72e7b9e2000396ccd4f7592bc13b7e7daa8ec9bc60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bdc5d0d1543f24c9e3c734f6b9ceb92b8a432d9f55ebf749c1ef5eefc024e9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dd708d7d43d8205c8a3b860b63c7a4f0da8ecbecd50f469d70623d63871ef8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cd7fb0577ca33d0f4eb16abc3583c17caf974599ad3df355ab30127e492cc4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca6948ae1f6b0abf876d18435a241a927fa6d89b865cd3b79fe5a32b70c4c763`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `593205ebab8d7d696f5caca985b6afc67ab64e82569b5c616f69dab1060f96e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2684fa37486f1dc637b9ee6ddb052ca479e3745174ccf054aafff12e020d043c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c97aaa1ac0b6f5ff882bbe76038392ede19b6a86cb6e64bcff02642d3bb2d7ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c11122dcf9ab8969f2e4ff81f9a78dd51373e747fedbcbbdcc80ba447811f35d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22560414f2ac2bcc9a2099bc1618faed2c0caec708fdc475c62f9b3d249995df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44c6f10ed2d02cc700bdcc4bf16b21a20cd0ac03f23fc8272ba8f600d18c04c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `891c6193b1e694ccfcfd2801dfd6f59c71d17942b66d32e50136838fa42723cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05237989e0c869fe939fa188ae1be2e166ded1245b6ecc457353306fe918e6ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df6e0df7e5266ddfc829a7aaf81dedab9954a6c8a8355904c7726337b63250dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f3449380162eec7bd6e3e767162581320785cade9bd9aab6fcf355aa6a0c7b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff0dd7320e2269880a980325aa72b97744f9319ca31bc088c4a5725963c74342`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4ba04c12fd7a2115a71bd979dd9ae6085a9b61e0b0d8b462b4c7eb24413263d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8f40880b959aaad70887c139fedff8f9a2de7ed5cff4cf4168552f579d88efe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71cebc56d244d1722c6a400beec807f15d6b77293c58c9320409bf066ed790b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99a44b67b44edd6eb43da01f4682f9c90b5869a518c2e14edb6cc59766f50f73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29e3d9ab078c7b349fb087c6497f6f108e281f4afe34f658d5d295379d606cee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8ff1e47bb8e479e846a455106b47dfe905f774358b1938e13f3c0be71d022aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `898597343fb6f546bf0720ff6d01643581bdaadd15ed9e923c8a8e1d8678d56b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b744024bcf541e334a227f7733983a05fff2bf29c0702f0ae8065911d8030ffa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a2e40df30ec011336a3c584c1f8f669f239ab9a37c30ea943cb9631fedc6f5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `336a6540f593c7779fba7c29e9d84557d4f92f8bdbc00cbc23a3727b5bcaf2d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6434c91324d2de08e5b0a0476d924b326643c0f8f0074fb42d027a12fe67d65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d122424cb495df44eb2ac7f21bdee2455ad5052860b1a7de8bf51fee0f39b455`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6508d5dcf095d357b0e3b37f63c65e5eaa0aad0c44985609045b50c73a88b909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7b0496bd0248507b4d25aaed5303d74ea3e9262ab664bd93a10848d7416afd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `016d2f42d9796e0ab3a8c3ee3b3438a976367c4b16882f7b883851f519278dcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97a22c11af1c36fc62f634ff625a933ac0fbc53f53ec17336dde03e737b21ab9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b23127437aab2174eb5d11841f02150767353a3168bcae716b67abb816102f2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35657151ede6c4b7e3e8b52dcf74a18628db43dce411ec34a07ba9ff201e4dfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c91ffba97833e892a74ea7f17e1ff624d629a30d4a3fdd06e188f19c99da900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c8bfd6191a7c41f8f1f0aee20f50d1aefcf0e56d60efddb5cff410197563bf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecdf4bdec26bcd2876a87a35ad23c95ba6d222fee3a7109757a55d36fad0c464`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f00a5558ff7f057a579d8d9f7b560f6ea933402f9367b2498797ae4dd6e4b94c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af30dc03cbd95301543552ff427044344cf2a4d6bee47dc9e829020d15ca6812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7999a96f0c446b0ee41fdf9638b173d6ebe35438e1c22dffcadd8edae2eb433d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `767dbf0b12a4f72b4db31a2d8e180059952266efec95206e0148d0c5419c6a97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a816d6333452a18aee99bd8560aae877d029b6d894633b36f5299a8aed1cc2d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1563f65f08207f7c6f8faf275bb403c877f150e64729b4cccd139ca43584f90f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `357c3917bc147aac7c27fcdc259a5d18a2df6768b2a6bc30c13c5d411e5a849c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d08bccfcfe82490c5923bc47063cef8ed13d081169b2c470ae2bbfcdbd190bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6257d8a8db4a0283d9968bc59d451724b71b9691b6b417f334d58f00fa74d104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4334cc9b15ac64340f4824468bc14a670ba46f689281a973bee59a5b8581dcf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0a5dbe54e913b1100e45ff21ee605d01419148abb6d99b3ea3218d2f325ce95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0157cf3eca3585d1892a9193f23aaf7b70280f840ca078b91741d7409c061cb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2830e41b61de84e41bde5cbbb575ebb2e9e87b6e553f31e96e5b73c91742f6c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccdbefab8050edae7b7c7748f36d3c0a90b95432beaf8ab3590e86a5d375c629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ea1f8b99727f74623780172f8f5066f3ab6c00fbab5e2f72d0963ba3a9b31bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `370b196173795088e535e696f72e19c776bef28942095b2ef4bfd0e6033854a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7074d200b37f0c04d81e29081d3488ecc20bc6804e65aacdd38da3309437b37`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e62264bec380622a0846ca7a04df9728ffdc26baf1d57bc18293b71ec270d3f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `217032ff66fa2e37be6aa6b1da7a3db9cd31720948108ae4fbcd9016610abcc9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50470a369eca2553615339c3cf205c16576e5b0d2c24e51aaeaf91c744588bf2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f09a9a73d645ebf2cdf183aec973776ae3699d72c617638c4be26c1f987bcbc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00a1ff2a3de450231a0d708ae38696584cd8bc7f721ff1d12bea06c5fc605d7f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84f23453c2db1d7f7c34829be57e65d392202090bd7945c7b2e9293f4c86f989`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be30cf1af8ac2f9f4c2ee949956516d3f5f80fc16c517622c10ae9a3d4fa283d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc505e59d1422d64efaafb32975dd609cabd020287d4ce173c5e3ad116194e47`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc031b81f3ea65de8dc7d2945597d67fbfb84964295306cab4528038b2b0ee46`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1355281b965b7689bcfc5be0d4487c066ed6d0a0fd326f2b69bf8c0abcf81dee`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3cf3f2ee76f9454fb9d588f49b5fe7ab9df85226eabd67205638b1c557b5a9ab`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7bd697dfec61c4a340277fdc0e8565b0226c11043cf7b62a746c0e932f830e1c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4a4cc37736c7d538382f6d85bbdd3aab6d083a82495a5de5825e96c9f260f2a6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6267fd8a84141b8f1975e319a245db8c49aa90d237466c404e8f433e61081407`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f824bc21e3dfd0561b4a165c2035dc35c7d0a9808659c446c0cccf74414606d1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af0439a1f29eb7b25bb242ae9f95c4ec752d578953bcfca32256c34a1e160094`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `153fd278c61190c3124181ed35ae1def90077fa5150c4c00e777e972a91c2668`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0d7dc821c0fba19270e7ff4dd9ce01b46cce69c405585203e959affadb965637`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d567fbd5300056cae37e4c3bf6f4408b1633f6ced76a378a1833dbb460bf7c31`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3cf23c870287c3c921f30288133f5f2e73bbb5434645d5b5ddedc4d0a501a7c1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7467b0a9e066307e5e865897ddacc0d07ba81b382bdf63c68dc5e33b0b1ad8b9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd78e0e045dee054a5b9b1c3cbd0f74466a7975573a46240ac131c5ec5a71ae9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ca7a6114d97922bbf862e120df8f3ff1524705be306d0a32e31542a161e8535`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0fe35dfb42f8e78566c2d24d3a60c40b8484eabd9bc77b1e9c7d387e8a10a03`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0967a51ef0aff4fca922eca3b463833fffdf5fd3790721dbd28e6e27b7eb6ade`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02bb58e077794a7a3d190190073ecc1b99092a38b06b581e1f0bc81637512394`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09d3e11f96a66e2a6c106496f60c36353ebdf8a83f11d8783a0bd9295e6d6f63`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2cbc605b97865f8f817d9d640c70c1e7a24c0dcaa3463f6df26674bca2e31f84`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce0a5b64c91665c3d9c5e46a0afc45ee0fcd48487b50dbf334491943bf995616`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7b4e191150715b48e5a05fa8c5884cd15b6cac3c12bebaa4cbe5e2273f152e2c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0432aa0f9b59840bcfee9db7df164e6d2d7e609c3019fc4d53f28c24e390e2ed`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16474bbeaa0d0f86160561d7e15b56e1922435a9fafab4b89206034bc0a5b72f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f47bfe79ce78b30dd29514e360c6a27352d0c34a39292df48b857caada19d06e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `276a1fc274b00b6cf7572c16ff6b92def3dab683cfc550533574560fcbd0914b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6e874df6fa6db8f80c17aa3df0c0165aee311a4fd1d80b5b5152fc93536edfb3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3ed1792c7179e9eeb0639a8b44585628bd1567e602e4f6716d7520c79bac6c57`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `24463a109e239a5370a6afd9f5ef30ae74e08de75b2adc0859ea0b08b5d04aa8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `350c15f402f9970701f84a7cb20dcbaf51f984fb1299dda4004e241f96f593a7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7ecdd562f095b98f374744fa2c8293d44a2dd6f192808ac523085dc9ab9c559f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b306500b29de6bdeb051053225904bd502d9507883a5fb137aebef703668911e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f093f963d2b27ca60a0eb46a38229eada7e87ca8498a17853e3a13447aad5f80`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `74b0b85f65e4fbb3447b8d7da8690c6aa7a5308e56a2dcd808e1ebb04d8b14d8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d8fe6675a79d1412e47d99b7861dfe4a6eeee4d0cba47e34ae61078fc7f68207`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `34edab41626956bd1b9258915f31d8300dbf41cce358acd6d011047167fd1f86`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d692520b16d682cd24f2afeec9eb8fbf619aa054daa0f8b36eb602a2dec8a749`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `35e178ac4828ecdc19f518c0f5b158a3287fbb16604dc0d386fbc8efe5d94ad7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1785e01f4d74df32f5b511a89700a2adcf4c51b3551957401fc76302b04de815`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ce72e54f50766605c84f0d0204be40517d4cdddfc50bc6a9600a2d8fbcb2d876`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6311eb31c01de493030a9f000e1aed5973f9c688c25730e09cc66435e36d4179`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d8c0b9957fef4ce3f2d3e845f40402426d16f9389e8621b145aaec162164ef5b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `19de25a020055f096ea9e9e32a91b6d2dd49945bc9e7b8bcc9f3a9256f31adbb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `dcdc852c61382f89cf252da1a8485dcf7f8b17f116f6becd6a66e6cdd4bc4701`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b78817d86344a64d7383ee53105be01e37d166b343707824a76e27b303cb1141`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7a49569e79980a021bcb4dc79349262a604ecb9afbfb18976da68ac2c7e10a0d`.

I independently checked pinned source correspondence and replayed normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `0636e42c3f60f68d654d42d6948792c0d37f4fdc22205882b7bbceee888b23e2`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `7f401ff033b6709dbce57989d7e79c75f11eca4ce434eb6d0920383b1c0abac6`.

I independently checked the pinned correspondence and reproduced the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `6398018ea09839f6d9ea4c748f49a9a666159659e7ab2fb5f23704e0764bfbce`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `c58de54111c4fd6ffe60315ff4ea84c93a862d903c85516b076b99b0799fee4e`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `adf6b0970874be9b3b3fd7dc08a4dcc170f04e7360c2031aecdee3c280ed858e`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `65006423f71f6852db698e475f87bb6f6e5e8249607c09866fab1d3ef64f127a`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `839228eea0267517130dabea39042347b4a8b5def9446b5d37ebf0acffed5c80`.

I independently checked the pinned correspondence and replayed the normalized `math` comparison and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `8fae320e4c24ffa12dad6a528b7e882a38080e1f4026a3c0ce4c25004d5c8b08`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. The preceding digest was `814721b1bb57513d972d6751cfc230108337e9d4cc60eab94917448d260bb6b8`.

I rechecked the pinned correspondence and confirmed the normalized `math` differential and control results on Go 1.27.0, darwin/arm64. The preceding digest was `bd2d88b0c6333c57a92891fc01c1eecf2e709f3e82ec471718279018eb75de9b`.

I rechecked pinned source correspondence and independently reproduced the normalized `math` comparison and mutation-control results on Go 1.27.0, darwin/arm64. The preceding evidence digest was `03a1d2d93d5a263c21437a31d4468087fcdb286bbc9f774a78e6d1b6eb32cf00`.

After the next coverage batch I independently checked the same pinned source correspondence and reproduced the comparison and mutation-control results with the normalized `math` run on Go 1.27.0, darwin/arm64. The previous digest was `5b476e4c899718c73356fff227511d30b567778d7a085c90c34a0f0a39a8b198`.

I independently checked the unchanged pinned source correspondence after integrating the batch and reran the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The run confirmed that all 60,009 inputs matched per mode and the control rejected both mutations. The preceding evidence digest was `a102316f3d4155577f75c25abbae86f6dfd61837b4fc5675f4dad877fe827ce0`.

I independently rechecked the pinned source and reran the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64, after this coverage batch. The comparison results were 60,009 inputs matched per mode. The reviewer controls reproduced the expected results, including one wrong-sign failure and seven finite-exponent mutant failures. The preceding evidence digest was `0a0a6599ff2dabaf8a9e036dedcb908d4c330790df6e2d7f388ca69e8f55a248`.

On the next integrated batch, I independently rechecked the same pinned source and reran the normalized `math` comparison and control on Go 1.27.0, darwin/arm64. The results were 60,009 inputs per mode, zero Go control failures, one wrong-sign failure and seven finite-exponent failures. The preceding evidence digest was `1e51707fa349c15d6708df242bbbff1f03e728256e3977c1ec6788bdc6287c3b`.

On 2026-11-26, a separate Codex reviewer who did not author the model checked the pinned sign comparison, both word constants, and the binary64 reinterpretation. The theorem fixes the whole result word with exponent 2047, fraction zero and sign set exactly when the input is negative. It covers every native int because the model uses a mathematical integer for the sign comparison. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/math/bits.go#L7-L28) · [Pinned reinterpretation](https://github.com/golang/go/blob/go1.27.0/src/math/unsafe.go#L37-L41)

The differential driver reads every output bit with Float64bits and checks the complete theorem result. On Go 1.27.0, darwin/arm64, Go and Lean agreed on 60,009 cases in each compilation mode, including with intrinsics disabled. The domain included nine native int boundaries and 20,000 values per seed for 17, 2718 and 65537.

The independent control decoded the three bit fields at seven sign values. Go had zero failures. A mutation making zero choose negative infinity failed once at input zero. Clearing the low exponent bit failed on all seven inputs. [Reviewer program](controls/Inf/main.go)

```sh
make proof
make diff TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/math/controls/Inf/main.go
```
