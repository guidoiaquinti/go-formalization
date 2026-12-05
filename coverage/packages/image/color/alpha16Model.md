# Independent review of `image/color.alpha16Model`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The native controls distinguish the applicable word extraction or weighted rounding, and the same-type fast paths preserve their typed values.

Evidence SHA-256: `1ed39dd6727cddc3634f59120fe8375b602352e7732f0ff1898959e22bec4a72`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `b905e7d0891353ee0a9633cbf8ba2abf48c0d022d3c45a1b875d2c6751438ed3`.


## Current independent review

The exact Alpha16 type bypasses the callback. The return theorem narrows the callback alpha word modulo 65536. With alpha 0x12345678, Go returns 0x5678. Taking the upper half failed all four arithmetic controls. The registered theorems also cover the callback count and both panic paths. The differential uses a same-package overlay for the private entry point and checks panic identity for the callback. Runtime panic diagnostics are outside scope.

The comparison passed 131,089 boundary cases and 20,000 each from seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/image/color/alpha16-model/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/image/color/controls/ChannelModels/main.go
```

[Model](../../../../lean/GoLean/Image/Color/Alpha16Model.lean) · [Comparison](../../../../difftest/image/color/alpha16-model/check.go) · [Reviewer control](controls/ChannelModels/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. Checked low-word extraction and same-type preservation.

[Model](../../../../lean/GoLean/Image/Color/Alpha16Model.lean) · [Comparison](../../../../difftest/image/color/alpha16-model/check.go)

Previous evidence digest `152e5f02ecb72d682a7bb8f81a447e7f9951b97b59a646de21bdbc136650a92f`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d4b0aa7a54268f9632c7d2dd9db9c84a2db7b6e891ebeab2c6c59406e37f3c92`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `5b0b5329cf1359e0110b328eac422a13eaef523d310ca275e47eaddcecaf80ff`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `f3472d5fa866f0f761b4dbf1d4ab398f781db82d157dfa71a4ee97aef23506bc`.

## Independent review, 2026-11-28

Go preserves Alpha16 and otherwise narrows the alpha word to the low 16 bits following one RGBA call. Lean gives the matching modulus and callback outcomes. The comparison uses 131,089 boundaries and 60,000 samples. The arithmetic mutant fails all four arithmetic fixtures.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `170da3e455f3ea4d5c131f7ac542ab928084061f8b5a33de5b3c7003a605b8bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aefd996218acc83ef3e94028c0d9634eb4f8f75e29b9e3da44abdce6d4049da1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `930ea98da983be1fc2f540dc91c67840d15c6201b2ecf9119ac161abf8d4d365`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9421b519f9140d7ebe1a5a24b2cdd78afd403114573a992f1d6da59c2dbff4d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e6d03de4c561c873f2527c0c8213f237c17362701adfaec79e14c543bdaecc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a26bbfc0cd7f9f0301e1d19ce9e8736797fe4d1ad80a43555b3a3fa62a7f8125`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a1ee83d8538320c53baf5d4ba7ae083c008181412e51632386b391f716e8a4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d8116ea9bed038e04e7c39daf6b6571ab5082215524143e4a31088a7eb38e1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a104c947a0b0d81608031ee1273617d1ab9a5ca8b1487360238906e8f6661bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1109415dae88ebb1fdb8480b05e5422ea32ff76fddcab225e6d094ab3b7b3ad7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6dfec2e9f444840f37139c880e86aa408350aecdf29ac18fcaedb50a1dcd3ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56917c220f67c2e8171533e5cb70fb83bf2d2dfcc0d90586a32c41ae9f35d6da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15b9b3eb8812474ff3d91582b95a5102a317f76672bb6d3ce00ef1e048915fcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86d268eb89807fd27266c1e7641e83d2163e90f70b6002e5d3e0d43d91e08c5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29bb35b66bf04c4f3b65093cfb4006016c1f30f8671aa15e42f203c73e933d98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c515e63c0625d38f3f36f114d2e087407bef895f8f827ba3531ece5fe06eceb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b7a87ba5dbbdea55fcd67b918e76034fcdc94ad3d69403748046c579db81762`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db0a6b820451575c45347172f8fb58ea3449c2d5ce3fbd49ec9195ac2c5a2b32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d4258e7efbda0a5053193c8dea5dcbc7b03d11acca27f7311261c35a0104c03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31a011713dfea5a82b5f61433e613ccb8a8caff40155dae7c0f9fa96d4b2e940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83f806119de70a5a211de8b84b1e7a5dd5c517a02059994da07e4a421a3329c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `744990837635b2055c208bb3d03aa5c9f66f6773c80e9f3b08a65e6573b944ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27b2741d08a4aeeaacd5cedeba2d399f0cd3cf31fa25498ecc7cdb0ab8f327ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `304818de2ed65fac003a832d72253cf08a56582c44421ec96380e65cf2b1b49d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ebd7b6a8444aa4a22a6ff7e30a3af911d838e703783e11003731087361117d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c00ae362fd4452860c372b306665f1c1e14f6a6900d0bd0ff697607b6e02ac2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `706c3d35c947431e32ab9efc162b0b133233c605e652a684ae7c24e0c0eb2066`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2968baeb2a245dd04ab01802122001769c6be12d747f3d48f9ae4af91774f91f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84edabe98ade3196bc7ac4d0f682fc89e77e4201f61b9bdf36face7475b75285`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `048d38c3abae88b613258bd2158bc8c1882af849f6ffcaf6c0645897e4ccaf94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `320b00c90b281c50e63e15c77d59f29daba4bf3cedc58cbb24999ee971e4a05e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cfc506ff4eae7c9f2c9e050b03108122b36cc9f6cf107a67d4c2b9cf965a731`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9aef762f017dfaab846bc0aff33b46c3e5d7fdf3a5f64328ccafff55f62df38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c601d7f7777c6524804eb440e8a4f6301447d1aa4fec4577b3950558b8479476`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91b5da6574c080e3367d38819c0826c56e7542329410625bfc977f284be3fceb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06ff82f3effd4fa5e4c9d6cc4723fab0ac3884d3a6c50f476ff8ef1c3fc5e3c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `839d8956c2da7d2877548fbe7409b26e892bf0a6efc31c11d4959a9cbaa5d31b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b32a35b2a669123d91c3778d7de3eacd9343068fa65e8bd777266f5341aa0c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f9a5b27d53fda9cbd3dda55e8d6edc2e53cf32b574c2ad750e0bd1c15b2b9ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fb01cf7199833cfeab2dbd34f50014f668f36180f44c6a2ecc592938e503b50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5751c30bd57bd42f316bba2a6e96807478e24319e9fbd306bb51c49e6c9d99a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32600741aa5cb10d9356962240db01bd2e750150591a92e409b07d3394eccfff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcf6e1d822e39aeafc23e8fce7a6ffc5368d7b08760fd33d0e7bcfd0517a6ea2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62492c870b2e74574a7a60454648f7d1bd06b57333eba8b1325d0e91531d07c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbf1f8cfc3028780d58185af16fcc499cfbca8dfd280efe6277825072bff46af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c9105b60f3472f2c51f48dd6f4b2abe357c1edb739fb95b84e371dd196ec19c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94f40f0b26e7204f6dbd12bc1acba51f066e4953880813c39a36bbfad5af9328`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `185252bba655f3a4ee65e0327bff01e14139001f9866f3c5985ec4e6620d5dab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8730e4b4a816e33573cb744bb4c4f50c14a2a2c2f7a055cc85849369a0f73a9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f9ff8114f93895af344051a04b511a238d81cbae6464ba768f79d6c52937f13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85318fb30a86731297b2b3d861205531e474bb290def6d30edbd05f5e158c3ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e3b09fba85c3f55ea20ce24fd4b83fef4ad1718a9f31cd65568e55a92efebfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5b15fdee1c6e253cd9f9a08082045163d49bf1d5acb59038ab2ac3eb335d854`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be98735258f9bcc7d85b3fabb868eec9f38b428bcd90791f05b6262b632b9aa1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83f3a2bfafde5b9933682a66f5e6f8f66834e839dfd5d59d1834ef0c27a75d57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2db760f6ab082ba3b99edfe0ab251c5f2b11515fc76162d829a2245c7b86e859`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5891f2c5b658f247650887963b57e6a850a77c2faef7f388b6bf98a554d8ac1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7856c40aaffb0f33ed0c91e0c5cf61b1d700af1c31068f93ba206443702c3393`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ce9c7dd6f6068068412b847699ce199f3538ee0e73c9c09beca49d03f01e597`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d250022a1a5147b71bba86698c05b65722803d2998ef0174650afa31248c1d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28e00d8f2e147bf049fbab668f96ff167ca15d16466ea95ed1d1c43dca97c25d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46357b7ccff7da70fcc345d23b3147cddc1aa335452b7ce1fc97f8bf3212406b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea9e0f7ca1afc36e0d4d024efd6ededafe126f41465ea1773d901a481c2913d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1102626833ffe14645b1bb0033b68d058a16da7d3585984016b7734f5dbfc1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b14575c8b7aa4cb2bbc7cdc505e6082ab00f004a89d49f1333384c0204e5ddd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63ae7c821e62f9a5eb5c848b33b5b6f96cf21ead3729b51861150913e55ede6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df8087dcb0f30b9d657d1e0286bf775933697ad5206776e5043bca8627f9382f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6c6f880e6f0afe059eb000ce15ae2c94f1878c9cc0b11d944070d0bb9540191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a9153afb0779fe68598d01d2022ee1074b5b5cdc4a73157c9c6ef38827aaa66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aab25e8a31493ae2abfc940a8517408c1de8c0fb54dd5a1e8f51efb751bee67c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db02051d11f5098f51dc2e7e87b4516b01d8ec2645cf9cf1153bb6b0caca8992`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bc05c8a3ded6391b02623d53fa6070678df44cf4ae0d423b6363d1dddcef7c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17b53bc481115febd37ec520b7628d85af383a1a332da9b861cce999b90129bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14afa81bc13b3ee3e9d23f6a8e34003c9e9844345a28a8f496ae95ecc942bb03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `879d57a490a7ef2c0c29456932e4e938ef80ecc9174bf2bd4ac1c5055ee01795`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c922aa5d9e9363d4f4bfd3f4e147c34f7be894a8d1ea1273bff575596315438`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa64669e0793379d30e13e60e3ea76f35be35395f31ee5cdf93c3c9b77bc5651`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `05809c85ab0f0162c20245d01fda3fa8cdd030348ddf6050620cc52b5ece8083`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d41c4c99350ff31bb657dc63544fe370567821f608524fe7a1eb83c70cfb9dc1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `80ee460dab602dc492d9c7959f12dfbc3aac7657683848a0653b5bbd7abf4ef9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f814b7740842e9f94034928adcc5d8846809f5ffa0cbbc7004d75f8ca2b07424`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b7552cde0a14258b3bc510a315b2996415761990132652f71aad7f7ce82c58f0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64d889dd6459e7bc3fe13ba43f07b5c98745fdb0bb185be096d1e91c6dbf8c13`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `44e10a7bc4af2dbe515ce217c7ea850018717cedbf61e2036f7b8ea2bfc63ad5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84c9ece82a3ad5fcde6b92331f6d49a1e1d2ffa4e6cec1cbb388dae7cc58ee53`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16167fc33d1e52c5f7ebd8a0e16703c33fa2df75fc8c2d8c994260806a086c4c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `effe3e8a94fa8cd0a2fc412ee366db03d0c64f2b42d2f678d4aacc010886a12b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a6288eaf0313c1305ec6d09c05e30ac17b595ea4c15a898b9499fb838fc07ca`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f36e94805d647a58501a484f91d033ee9e328110b97f6bb0f8eae60d72ec5e8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4c65873dd5070b8090d54ce132468f77ec41fadaea905c0748479128fce89b1a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2441041b914aed21a5e54ffc4e0d7a3ca550c2e3403f250b68c4bb288d895af3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6b0b08dc5f155ffcc70fdc6b065154f290e57a16377fe6fa68926fb86d5b0db8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0eceabf145171be73a5edc532798ce5d785ee103e47a857890ff1f3cd0f90db`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6fd22ba8555025591e3afd07431daf30470ac5281a7b79b59d097ac04839457d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cb9a69f893879b52b5576cb8a58680b5d84d675d95d3962f6809c621d640e186`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `319c1c0b50edc01e7d64493da7eee10b0332a21f4d0ce9ea59d97640c015528b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c74389c2298adb8a87843087a32568a472ece162faca449a28beb5816b6c3260`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3795c4673dd4232ff5e15a4180e8884e01ccd231d213bb6b46c9fc5e9b1dec92`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4220f7fbac1fc586374a634cdd8d6d59bf7f3c151303a63314d888ef027e834`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ea9f18ebd5130bb5f9e203c956dd74c70ae3a1b35df4b631ec97f399a4f7c035`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc0721c2815dca66a3f9b2079c744acb1c23d6795e8378c2942cc931bbb224c7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16bc7c851d089b0794a0e9c5e0a310ddcde62bce6c72045851a1f71d2c087965`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a1032db82d40c53c6afa41fcf81c7dccd15f1b89792130f69b00f7c73fc490e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b211f833cf543b9143aedca26f3c0c01cb58595671a733caa51207e3f35e7c6a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `11d21538fa58984eb67c9c42ecca4f43447ba020a35e27b39b6bce88f4d71383`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf5a53b5fbef1ba0eebafb436d0777afe6fa7447ec520ee0dc2811e8eac101b0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5be4644505ad716605325f6ae1e046d7a4da86ffde205ed9a9b226b5fa62743e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b065ef9328309356f375ad2114372f574bae34064b9749faa7fd856269322c7e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `faba79b6caf40dc5c050e56b6eade32c7a7d941dae0656e3b909124585b5d6e5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5f086450eed425787d4f0a637ae3cf6aa4a316e7d26550d8e879c785f59e963f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ebc6d6fccaa443a15022cd5050df3a651d5d7e7657ceedf4c4dd4b0f0a5bc77`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `58c42e49acac8e740facd9354173bf4ad31c2ab3c39d8d43bc8b45e9147957c3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c70a0d9a664f7b6fbc35130a1c9f71ef08c5195d34407639c3d40604e2e1d31f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90c926b00b5bdcdcfc10c8b1d75c518b2d10b5b9503a48d7059e68ca4c1b62c9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `547d05cbd1800063cd4efe25ddf26eb9e932291adb1607feda443d8bf12822f8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da1477d48e6a3afd5636ba540218422860ee7cc756025ee08b4920f069974b19`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8da2ec229b8152dce2a602285c61e6fdf848ff46d6eb9efc8e1d23a7ae573acd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63e73be1208835bce558770d97cc1fdd9eaf7a42d635d1ce75a264bb9e3b6bee`.

The fast path returns the existing Alpha16 value. Otherwise Go obtains the alpha word from one RGBA call and narrows it directly to uint16. Lean proves the exact low half a % 65536 for every word, independent of the RGB fields. The Lean panic model distinguishes a callback panic after one call from a nil interface before any call. The Go fixture checks the original callback panic pointer and checks that the nil-interface failure is a runtime.Error. Diagnostic wording is outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L236-L242)

The 131,089 boundary rows cover all 65,536 Alpha16 values and the 65,536 unsigned 16-bit callback values, plus 15 wider-word cases and the two failure cases. The direct same-package Go comparison and Lean agreed on all boundary rows and 60,000 samples using seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. Run `go run difftest/image/color/alpha16-model/check.go` after building the registered Lean driver.

The shared control calls the corresponding public Model variable, which wraps the private function. Each model passed seven fixtures, including distinct pointer panic identity and the nil-interface runtime error. Taking the upper 16 bits failed all four callback-return fixtures. For the word 0x12345678, the result is 0x5678. Run `go run coverage/packages/image/color/controls/ChannelModels/main.go`. [Reviewer control](controls/ChannelModels/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `efbd391361edf9f2e341d10fe50369692b86b9bb5a38330c7d2525c7f7f4618e`.
