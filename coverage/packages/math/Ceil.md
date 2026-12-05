# Independent review of `math.Ceil`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/FloorCeil.lean) · [Comparison](../../../difftest/math/floor-ceil/check.go)

Evidence SHA-256: `8572748a5518b7efb99cc440607115a0fe3ed06d390bdf9b8c18a81bab033711`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9ffae315bf9c235ae4d29611cc03ba871c4bb69f20e68557b9163e17918a84a7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aa9efaf314ef31dcaed18ba9c7cc902f9eb12d6fb501de584c795aa258e31b70`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `823a5997eb4091c777b040b91b2ea9af7ee17e2acf28c2d8eb2fba48c232694f`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7477351654b3551b8fa1bb1ba92363ecafa2471a572f981ac5780c7f5dd9da7e`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4465d5589b00b90882860528c2f9136b1ea94b1fd7173683702b5a3978d4fa70`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ef76d49f9c77a88399fdccc76057fabf0db2f6fa8df00254af2c23dfb6d3580a`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4ea8bcdd0fef139ab9dde868e25c981de893a2eb27442576b293ca4587813e85`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f61295749e70348d97f883f95868458b2c123c528d271722dd5c4e91d6929152`.

I independently replayed 94 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The comparison also passed with compiler intrinsics disabled. The registered control passed. The reviewed source files match the integrated files. Previous digest `155c74b6e4644ed2a71ad19082c5ac0ee727297845bd0d9fbcc7875d1f58e691`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f3e47ee822ef81ae1671f33b6ece634dd5dec3b3fec26070d3fe4be9a23577e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `455114e0d98009b0027ca080709da2b35ec4c1684f86d1aea16861d1d14ab06d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `823c019ceed84928d42fe7054e0498459f11bc198d9f0eed586788ab1e67ab25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44b8e87db0b770bc6fe56f670bca8777c4c9ffd93a4f0fa46fc23ba7f9c6bf09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08d6e969dbeb6502c471ca5decc83005f066637d9db85f08b5e2b96e186622ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b15b085ba07d7f9b0c2667868ce0b77eb3920dcb88ed49afc12db561fa90552f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f395a540aa043a11c3a500c5df3e18794264358b7f36c847c1edc218a93da967`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5971a02aac47f1c5785e3c52ccd9b3078e6728a11fbd435661d541190ce1a34c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45956a625158eeb7bf4d952c233c5d43112d19af8536aa04df56ebb36b071dc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95a56d6498ad6fa9a84296da6428f5888ca84aab91aa152a7080fd7be3f53457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3f1469007b709dfa28c999196d036071b2c2be1e0f616783b8345a8df6568d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e294e65f8f1a6ec54b59d4d41870631afd989d4e058d2c187bca5d491bb480fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51c4e43188fbc76c04129d6a97081bfe528d4b98d09362bcb2636712baead26a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a85d0b305ae23bcb42bd254421a2bab1fb0934adf404cf106c62e0ad855840d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff3ba04a665c57d86dba23cf21d968338e74768ab761a86c6af5557f3ef6d62b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e47853c9817878c79e3df5125c9a649e3fca92b5555ef656462e5721185f6e25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0925af72289bc6d173675f5fab55ca76d854bc8a0a0433d64a04a9dcff6d39c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67e8d1cc00ef7b4979ad49b7152dd52f46e4e453fa7fc109c066c6ed4a337e3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5077697b5b2e9138ab55db9d53231e1dc4fd83b8f108e138e63df7daedca0a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6665aa6b7750c233e963b908c35c77697211fc9c662c4380c47f7ea6a1b81ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cef83330e03030dc2b3e292ae445363cffcdb0517e1697bf765481eae7e98d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52b560bded3ced07174f5635d4674308589e3b1449d046c103c531db59083ff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47eb3717fbfc1cbbef9f8455052c1428da20053d519916da2af04ea1dd57db4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c86004b000a4da6c4ec4d02b1e4b06e6709b17bb15df2faad4a5c3d45112ebe1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2041b5209b21f5fdd65f9915060318d3cd28df32e536780fc0f0741ece5982aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9899d6ca0dd8ce695b8b64c18e287797f51caedd6c9fbfed7dc7c38ce87d7aee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `545daa590d65b4df78d6c9ed1abd735ed286c96bbd571ea312eae36585b4fb62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d9f1687b965b89d826d48d1fad728d05be357e72abfd715b8e6fd6496378266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6374b22d8f569d0e48d0776b5528b88ba6d88866418c211809baa293586a0cbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8673c329a93fd5c071f47abb3ca5d50e1cb6a307aaad777b77c2ac415a2eacb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `860cea9870a8c6dcdcd15a34b9790e7bd5011cb4cc82c3b8bc8a9a292f43c235`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a853109001d42e2accc5d99be0e15958b305380c76634f1535741b7d4a8ed894`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef425b8521fee13999848dbfa1672713de2b4cc07f9c08bc2fa1313e6b33f037`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8e0b91938ca1c365cfacfa1a75b186bea0ac4fa9f2fed7c2ab7163cfe2551ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1a9c636228f8427a4747cd286b1b05e2d88bdfa0faa819c71edfbd1964b6c64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a25eaf7c6e820e0548f6c8857fba4664faf49b0df0e55739bcc317df460645e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efbb14d069615590762499e17d6c6b951f92c530da3977c02a911cff2c915d83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43d1e9607e82e1c01d221dcd96230d0f4277d016fadd015c23dcbec441a98191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `871fcc574eeb123b2e265e5751a793209c079fc95106765fb8ebfd21fa981328`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d572aa16d5dcd740e175522833cd8d5ceb79be6acf40f86b695db6806a497b4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7245abfd142c9e621e435c528b1d599b8309c140ed2049ea5c114e0a2703be05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5367fb6862deb7c58510815148b13c904f2d06a0145711db92166c4ac54f639`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a82256d910a80e864f39b9da72db35b0eed4e41ef93b32502a6e3a1dd873414`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4edb711650603650abc048ecb0c7a3896418e60c19b919b92e8568bb4fb6f4dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8557e07c3f5e820a3b9f62e6b49db18dbab924d11b9a4b6b96713ee50be162a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8c8a4f66c732ae5069e4164ec9d66ceecfbdd5cc5559017e4e99aab80ffc9ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b8739214f5dc8397370f29788a4055b537cad12c83284d0bb52465243738bc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4897cc86b7a533c7529bf621c9bff9957700558afbebe12e53e7ce804baed4ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e101ee5e9fadcef19a93265be9a3d1813230052d53184aeea82fbb3aff25c4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eea4ff69f50fd81a02e2f07f936d96555f295966e686019d558f4d6aadac694`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `304d2af3e6a8cc3acc5dd5012276c7fd0729b894111ee78c20c4dd805d722110`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `095d0642e8eeac3b502142ea085ac315aed1798fa3d97df0d4f5ba70fcac8386`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe741928e3d82c1560c570300b18af35d7ab2aeff2b1288f2645646f218c72bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85e40a10acc604a60b6ab90459ad3e9aaf7fe5d73ebfbf0226b8d094aaeb1e37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bcafb98fc49c6f1f4be24da774dada21ed7fd0f9139879b1b1ff867b562871a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `869c20d2f4cf5be5c07466343af9d9d053e9de78df546fac88ca633f513fecc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cded196b0df6e7062f9feca87a01cb2f79a63766f5391ea1b88105d5a29578fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae46083c7c4d0b40506535d2c14093aa9be2b1cef0e062f7585499011034fda2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fac1b12d072d61e7b9365b5d5e1abe3ab0978337073edb66195abf5c9effe08d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bd4dbddd9fd61050a886de845a7e12310aff6920a0bde3ef7f5a4cf5ef81f34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `521a791554446e204b3aaf6a57e85ed835a4e5c5fe81f114e7dd32ae62909827`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a09271435017e69962314bc89dc574aaa5cbbc67c4a958c6e5971ec9f41cafe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d257633ad7296dbf10f06a615c86a4c07bd0160f34e34088620fdafb9497a59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `416b455fce358c1e8279f515656ac20007a4afb78a6c49280f40ba5bf43658cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `325ed06701ce708fc498f0c55cbaacbc746fea987fecda9f54710ca9df2509b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c038c29b1ec0de435d429e295329d8330a980f1041788596ef31beff38ad9009`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d0b9dfb9aa22d75125f7227c4295af5fed8c4bf9105457e08bee230c2aadd92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `367a57c3355547730776e27f895526670a9fc5e585038b40497688a5dc129d00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d29c979b01de67f5bbcffc8dac9f37c70ecc2707fa4ed80e7c2046b3072c423`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfea852ea4c7ae760b0851a18ef99b2423dd64576d7115f6c39dcbfc124f5a77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fcef4943e82f6409a078ce5cdf19cd4aa90051764ac302e96812bcc5a9ed1f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b35676ca2e04e4afbe0f4295fdf3a054c0d97423fc0a61bf34af5c0c76c2f924`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `881e1e4dcf41505f6ab708753ddcee7c6f5dfc28bacf6f26ce0b195fd7c7ecf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db0c5b3d4457b22a7c68ce1d1fe2e7daaef15be3f32fba09a9eed4df5ed70cd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `468812c311f4255e2594aa569fa0c5aeb66ed142c620d086aec2032d3112c85a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `265fd3368975617fc1929ad8749a406db5c4708adf3d5c910975ad3edaf7e21c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fedb847aeab3a2328844052040457765515676a5771e08783925fea54d3655c7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2a5ae59a9f49d93be9a8da1555459e1cbdaa32cccb8b595471c3eb02fa016c7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `78ee59c2ff61aade95be9c21804a3adc88583c4f0246db09b11ac2a60e929719`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cdf3bae80a17f515d151fcebdcdf29212272e48ba9b1c3020aadae8748bc6c58`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7f0c025cf49f51021a4709e4c57cae34604c4171dfc37822c85542b920b6e5d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a61374da56c70d1f91662879bce8898634baa2d3254adce324c6e7919be7d71`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac31a4668eaf974f22e9cf8c68029d0f9ecb30f84bee73bc426ecf341b162ee2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c1eda96190e5c407738d9ad9bf1ccec0bb834a33917643bc86e8407038a2694`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `74b064f6f9f195d2d78e597244c4675f7c33473d48a482ed5ae60195fba40755`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `20524395fbd46c3a769f538946b2ffd072d6003bbe64c6341a89256959df6701`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc8d2d51b1bb6dd2393c18f12e89f1db6ea4278465a3920caea6f6fa2e580f31`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f68fe19cf9e4a3dddb12b9a8cf414d51ba4503b26f08df14209813454bdd0075`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7345bb2fbe2a1ef02cb96008a1526490561883902f0b2fbeb70f7ea9e88ebc3f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92214e2dcc3c6806ccdf658fed5c84f831c32062c6f198209183b2fdfad768b7`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b1ef24208e8dcbc2e0e611892e780c54139728a37e9d4ffe54196901be6fd9e5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4083c5fd64f247287e1c35dda5829640d3da9871321ec98ea8c3a7ad637411f8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `08b62a645949b1433b57a2b947371bb983ea76d741a1bbf3fdabdfa8ae556e64`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18e87d61fd817b502de601ac4532467884e9cce0bbaf06a65e634bd60e2b5d3b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4d01e68e736030e7544626fcf0672b22bbf336787ad5ca4fc1d994767750098`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2cf8b3a01aaf0315283e2920e6ac54bf9d1b250b56d3875bdc991399b5cb34b5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f8f7b37b8a55c6580c5a93f531bd636aed91bb43351fe6571366612952d77ac`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac594e761ca01a1eb77310a0b490a4d382b3bc21cfd44a8974e4fb99ea777854`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ff21b55e1c38e36e5f1d58ec04c99aefece646950e0f7053874565af9187cbb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9bbf60740787b91e65235395ebd698e4e3be57cbbe0f8d6c664c669a96b49fc0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5642f5d47b3826d3b6394b1fc8f3b0c52274ca4da94e7d1add70ad0086db5a9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a69b02600f90aa0393ad7df34a7227fcdda2dfd994f67fe8e5ba8b6ebe850693`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25f7ca9baf1097daeebc0c357a01ebd197d0f40693bf160ee98af0719a372909`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0a8da86f2c3a7028dd24d5f7c795495f939bd7c58c0e725ea37b320e8b95476`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `561991942abbe582c8956f5a381e88fc15f6078eab8f73fb6f4464a0e9a0726f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c17a8300ea0d7b8ced185e9a58085d6fa97e0c6302012e4b1e91a49ee9587888`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6307b64bcbdda86124cd77347b526db4ed79320213319009dc0c0966eedefbb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8e62ce3602174b01a6a95d2fd7971081ef514288e3870aeb9161e7a1afe718e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a7a9a4c94fc0ead417210dab82116ff457d8acdd7d5f10716d13cd66e93744e3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4be82386e37b78a2ead667560ecb988446c543cab41a3ebbd66b2c082b317d82`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `338d4776dc92cf3ddee39b5d415f75e762572a9c8cc15f3c7e1fa333c865f536`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c1deda36480e2d85b53968037c9e74315f3ce3412cf985891ea4bdd2d311f4c1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `65f946f786fe55d2b2224c8374fc775d1cd9e4a146eae5e3a3e9bee1921d37c5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f0f7f495c5f1cd1340569e6c4e1c5c5146873ca15b4b67f65ff7519875a8703a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `822ab0039cbdbb51b0fe8ce8e64e87ee936866eeb1b1726dc6bdc879a112c81e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f570ea0d05521af826899b8e061c00ef7631a2e7d36a701b1bb9b7ce83aa360c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `53f5e25a7ec2b85ffa965fe4f30cde788bcc8400ffffbf55e2ae309e2ca27217`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `95fc3fd1f39558e6b7fc00715bc694dc7f63c360990c8ad9d487c41428da2a81`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `091094e94d7cc9d94102305b5bf501d52fe926c1aaa202a8e0777eaafb9d5bde`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `79a60cc104084c1e38bb21178e691a5c73f84295641e2c9ea3307a4fa2aaf5c4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cabc54cc2192fe02c21e87f7b24b61bc04c95db86df325dff1afaab923cf1575`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `1e5bc6850449deca68cb18a4bc8741741f0432f014d72abffab34700ca772b64`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5e7b6c4c3eaceaa70d95aaf7e84e5d2de11fd986442f66d348c414c9aa0fff9d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b207c0205d85b4c09bb8b4e748b2a788ae64d46273199be25462ff2278c5c42c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ff73ac059d6b70a2f4908d60c61120256fcf8d98ded61ef3bfd60f10c3ccffb5`.

The generic source computes the negative of `Floor` applied to the negative of the input. The Lean model follows that composition by flipping the sign bit at both boundaries and using the generic Floor formula. On finite inputs negation reverses the ordering, so the greatest integer below the negated input maps to the least integer above the original one. Both sign flips preserve the sign of an input zero, and a negative input strictly between negative one and zero yields negative zero. [Pinned Ceil source](https://github.com/golang/go/blob/go1.27.0/src/math/floor.go#L36-L52) · [Lean model](../../../lean/GoLean/Math/FloorCeil.lean)

An exact rational quotient and remainder independently checks the result. Go 1.27.0 and Lean agreed on 94 boundaries and 60,000 samples per profile on darwin/arm64, with seeds 17, 2718 and 65537. The runs call public `math.Ceil` normally and with compiler intrinsics disabled in the driver and math package. On this platform the wrapper can still select assembly. Each run also checks the private `ceil` function via an overlay with normal build settings. The private function calls the public `Floor` wrapper internally. Native NaN results are compared by class. [Differential comparison](../../../difftest/math/floor-ceil/check.go) · [ARM64 assembly](https://github.com/golang/go/blob/go1.27.0/src/math/floor_arm64.s)

Go passed all 15 independent fixtures in both public profiles. Substituting truncation failed four fixtures, including a positive subnormal and the positive halfway value below 2^52. Dropping the sign of zero failed three fixtures, including the negative subnormal result. [Reviewer control](controls/FloorCeil/main.go)

```sh
make verify TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/controls/FloorCeil/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math=-d=ssa/intrinsics/off coverage/packages/math/controls/FloorCeil/main.go
```
