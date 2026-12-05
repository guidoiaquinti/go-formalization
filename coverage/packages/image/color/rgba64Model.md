# Independent review of `image/color.rgba64Model`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The controls distinguish the selected high byte or low halfword from alternate field extraction, and check one callback invocation.

Evidence SHA-256: `146f652141c930ee9a3c4cfd907b24b3bba70d742ae838d85d925202f3936606`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `a6aaa964c9288025cbeff6e408a9ea5bb8c80bf3bbe5588fcac183ffe60c2cd3`.


## Current independent review

The exact RGBA64 fast path preserves every channel. Other callbacks return the low 16 bits per word, proved by the modulus formula. Taking the upper half fails three of four arithmetic controls, including R=0x12345678, which must yield 0x5678. The registered theorems also cover the callback count and both panic paths. The differential uses a same-package overlay for the private entry point and checks panic identity for the callback. Runtime panic diagnostics are outside scope.

The comparison passed 65,587 boundary cases and 20,000 each from seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/image/color/rgba-model/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/image/color/controls/RGBAModels/main.go
```

[Model](../../../../lean/GoLean/Image/Color/RGBAModel.lean) · [Comparison](../../../../difftest/image/color/rgba-model/check.go) · [Reviewer control](controls/RGBAModels/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. Checked low-word extraction in channel order.

[Model](../../../../lean/GoLean/Image/Color/RGBAModel.lean) · [Comparison](../../../../difftest/image/color/rgba-model/check.go)

Previous evidence digest `fbbea2079af1543d19c43aea1a771c26a8d1d63d7b79edca898f543d042d01df`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7b34d6c2820cd87f39d5012b91a827572fbe2047bd7879185b440aee4d3709f3`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `be34094439a0899a0855e73ed9da3dba11c5f737343aef6c84c3c9ba42f39209`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `9ab087bf66c5ffab4dc1630dad8066fb5f986ead4c3ea294cccb6cdabbb53ef5`.

## Independent review, 2026-11-28

The source preserves existing RGBA64 and otherwise invokes RGBA once and takes the low 16 bits of each word. Lean specifies this modulus, invocation and failures. The comparison uses 65,587 boundaries and 60,000 samples. Taking the high half fails three of seven controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `9ae6567fe3d326520cc88c7c45eccb1db7d352d1ac5360d78c5df4b598cd2bce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd54255e71331f82eb8bb0d526a7e9b52190c69eb51fc20a95deef6ef0a81ad9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25250f5af8843d4542b2257f085dd2e4d44306a094fd3349b91d21203069b461`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c80498150283d79df216888f98f33c55938a4bf529a13439212983f8ce763d27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78108d3cd8d1a309c15b6f8a6bff4bc6c673b502ae79b3c9d2d3871901794619`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c66dbfb57a1f3ba850ea2fd9986e3f4ff4df2dfe525a2639c77accfb450adb39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b70241b00b4270a334e3ef7a7538c37e77cb23321e432db71dac583cbcc48c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18dce4c644cc97f9d04b62487603beb252c8e06c0cf5fdb838db72505aee4b9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `235e5fcd6d886cc771b5540493a2bed08774c4dee8b7009de414f026e1f7a4f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18facb35935ee7e31817c2b039618b92fb701b01777f97e835749bc2a52e785f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b8e1e8a637f7c3197f6de1f34032cfb45c2378a0c2145cf23229f2a7604cce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50a1b4292f28888e396f2790d32f837ad8979c6b76b5552a2fffe75d03144b25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b417cd6f949fd9b7daef641a1dc2c0846fc2f594a801d720ccb7f0bca7211af6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83935f824730ecf316d106391b2389f8636353f38b56a978c947f6296d49cf12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5be18b50b9187a77e275d36639ecc7ce0b4bc701ff33ce7be6efdb20c2dfe7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `035defc061106b1a4968f18fb797fbcd9748cadbfbd429a2d975d5bf2072a340`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f35b6a7615f813cf794574c43daebea4bd987c2c75e85fe8e5cc63883e44f96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2923f6fc77ce4323dcbed6d3310b166acb966b9966749376c0df8433835f6e0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f936e6dddfd01e6f487c4461f6e7764d10a9b0fe252a7addbfcc02ce44e740be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78600f4022b2ac992e124eeb4faa7b4b33ffbd96bc692fbadc6cc19726b60f65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee975a41a137f48393ebd042adb1b0d102524058f64bb9f2a0ef7e4d4ec3cd8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cf1018e767741e95c5f36f4f83fdfd38d5d40fd4b9e4e86963676a142ebf574`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c473bad727695248f0f4f2d40b39b74d0758ff14d179191134b5f950a18e87a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09e35a9be6f7873762c0578ba073147af3f2a20920d1db8ceeea8d6af3119b20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60578e46fb19a245bce20e2f9d455cd16c8d76ebb2e858ec532350451a1f7975`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68077d352aed3c04fc82768886f1eaa91a7c0061925233ba6f86bb927feb29df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34b718e959aecac88964d82e97a602811bb0d030576e3fdfb7ce728eb7ecfbe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `162f6c93d3a93b55c4b8faefca3212fd053028248690c1a8bf4de535bdd1e7e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42d31858367037a51e1be27f781e0a98009da71d3efcb88119ff28a4a8af61c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18faf718646f1c814098926e66942daff3a7435c189cabe28f8346375b17a678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e16e78b784e30d10c83298423c6d1d9b066b88847652c84642f09fd1249f90d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f5e0f8ecd22d7efb489455518d014c45d8a5febe9e6b381788d18dee8baa1f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97ce5561b2c1ca8fd29db505da9fe36417982b67665c0f4c1af0bccf63a39952`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e57c6653fc11bb90ae3fb2ecde32422b2b5ec55dab37a2dc27a96f3deaee16b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7545dd8c7a00676c4e7e80976aba3d9a520e469a9c685869bf344a4b5dba6efb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fc654ec421340616b1b78634239a8cd78281eab87d250ae19a3bea58e850380`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86a03561f80c208d697e3325c56318d0d7cd7690e6e7ba8002876fb663f6398f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8fbcb307fa5f6562d8c9653c43d8e6245a351466989c9245b44838db8af8099`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7721fa0226b7c5bbea0576d541ef96fc3fa8f5503ba5333570d53ad7f8d1fbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d7a4bd7196cbf4295eeca23576e2f943433cde33b1726ef103bf550817d8a2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01097a6526c9fbb344b14becb7c62b88ec26fcbb3d5e89e214eb2d4cb04bf261`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ac565ae8942df3ada94ae61fe4a725e29b06235153f068ed615c3ef30acc438`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90488bcdabf32bc8d25adb0440955d34758f75d64a35d2305d92045a54221df7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74b4fe5294845c1cd49f17a1b66822faae08517699620f19ac135ac06c5ae1d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c00e2df750c83f86ed3ad9242db86b6a6e894bf607af7f9b6308a16c3cfac7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5729a1b475b75725f5a9c971640a8941dc5a6a1cd4664b1d5c8942d7e18b9957`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6451fdd6484030a0f9ac5bc72b8ba061ba088c16f38f5b7e0be773c98d9b0eed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6cc51440102887b5d23ab2c364c76bad79ee06dee24fa2c7d0aad4da599f8cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a931dbcb05d4cd54481d1d6c12c2ef1bc2012a5efe90b7f8b2fc2de732a33d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cea0cc730a59ef623543ee922f69c40cdb80384053db5ab8173794db76303c68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b550c1bc01bb88d3a9024431d58e48500591b2dafdc89a30c4e99bb2bccea793`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `119b16c89dfde1dac17bb5a2f7dabd144ab49a8b6e3303f07646b5959eb483b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3a8af51400cddea2242afda690645b0bbc05f3035598f16b470bf541b99978c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f07aeb096a648c3bb1ebdadf1d679f751a9bf8d23cad7cd2807d3210b90674e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8ba12f32cd3eeba58b1bff813fe4ec5f89500f322caed4f739ec4e67311fc2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a19fd8059bd38153aef133edd05aa5627acb6e06de8dcff58f55023b45e135c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `571abc0d15994669aed002923b294654d403b79367d739f81a42fc18a53e507e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9fb99be083fd1bb1d09e11e9634088b877a55b3787ecc2997681e16010865b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a38017eb6ab87e6ca7d6bd131efa763e3f4ad6eb62c7f760c1bc657d47aa8c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4f2984a1897cb32b8b962bdb6690b2cbb27801dd92f40fa819d1e2c9de016a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `657005377f462a511a43ad721965f0f8b7de943e59f457b1529d4c161b35ebc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f49adee14a466c79f6a05edcf4e79cbc38a84f2d0b373be42e2c5c5ff3e2f45c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `475547018d5e089ebe4d9da9268834999f20ee8e28b64a53482e3207af39fd9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `364ff556b5aa499ad82f066a3e558e4c2ab4b0dcbd01b622eb29599b5f5a46be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e850d1fa906aa0561681886e435fa8f0b718fb30f8bf338bd7c66441ac3c0ce6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07a09cf3a140600b0ee7984e6b64ec74a0452c67c535225f8af4025c0f934904`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd1db97320565aa7540a7183e1553d6f2b48f486d8d61479133ab2d7d03dd68c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1297a7344ff3b44296a6a316d976c5b69e593b15475ff10d147ed00f1b43c9d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c06798672ff922e71b3e18836dda9901a0a65a226a734a687f4ece9047383d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb9ea1e5b4647c3ef4951c0e346b3353c8d9ad1fa09ccac7557023dad6b024c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64ec1f87a1bbd86adb04034a56e2f4b2bc16f140a6dd773783422d5ff9d61db2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5859b9f7a69abd5113deabedb2caaebe1da3f835426a704eb94f430fe716999e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a52e4e1ab1d2f8248f4c28dfa120a6ee19d1893f35320c6bd8e65199358aa10f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d130a7033ef74e1498546b73471ca7dc246f3d6a309b02ca9b9a95dcc3e2901e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2252b21949ada729b5e92050866e5db2c152a69ba89f73867d3b97bd90a5684f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c7d0ae207b2fe6216faabd242818e7d4e2d5035ea8360e0ea56272ac9a8942b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c7f0fbfff76c8b8db7cdba648eee697ce42864476abbb51ebca0905d1416f610`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e917205f67c5475dc57e29381f666139b35b6ef5a6ec6ca5e8cb71126961bd4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `abedabfdf7dc93f04f4953ee73f6151227992aa708f3fb0eec9347c6f19c64ef`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `56dbed5a991ef876653c6d5850f2ad9e3e024b8fb14343f6846d69a4edd1a8b6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ccaf26ff7a1f6a0ed60dce5fa41accdf1e32458c526ad876fed7f2d5a9c5ecc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2165483b9ad989087dc7aaa1fd462ad9f0b1c803d56093c64094e5cad7364c0e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `588d66363e7b02db3c5159a60ed73e2b19efa1a96b7c76f9360e077a307da645`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4881f5c660348802a895bfceb4c3fb6d5b681282ffca42019d7e66f45876ff53`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b474583be89e9e49e3071a40b35f75683f8632213e5d4fcde6f677fe9573ec7e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ba975a90650d78ace3cdc723cf1e302fc66881d6e384ec22b94d75867bab53a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f848c188ddff271ab7df3b25e2e0aae9d685135cd97ad9170dc3e4110c96ce86`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d5236e5e969bd74d775a8a46b6457ff9baef85949be4ae94c2253b27c988285a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55c184f45916913d94a9c8ca69f3de86d50a308b2fce186b6ad3e4a176f0210b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fd6332edf79768ed306c78ac30e8a6ed5b5a640f89d4c1dae8e7dda4572ed815`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b3c33cfbf3d5c4463811843ac62884e5b3fd190cd4d024c1bfa581edf904b4ef`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd070a68992b2540c7632fc93548c50af090556420987cecd641a6a880ed6776`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc71a4633acd9e897a9e5ad8db25451d70165abd953f95cfd34ddd189cbc575b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7985d20ec66f78d59a71c3982f9fe85b4de195aca51f6dbe4268cf16f4088248`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9bb5bb40bb86e53e6b0ba7f1c7cfb48a87692d304656e9fae7810dede861702`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `caa4954f8f84579f2d0d78b1f1f62c2a63352a48442962e8456ac3fa67d8f8ef`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d64ed119c1286ce7ef881a211e1c0e07e2300ba8fc77ca5d3043585da0838d1a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e2a53fe0f3845926704447874f1431dd97b6e14eaaf7d0ebf026ea174c98226`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca9da53cc37684d1f4ea43d5dd22fc15ceb0a5a49f86533f0c7dc56bd6d012b5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ceb231afd9f27cdfe145b50b92f34d9813fc5a5ba5b6f71660a8aa44ca760bfe`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e981510f969f06e6c0cb6600b7f6f169b32a85e3f9dd5dff25516529144758a9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac521129cf68547936fe1b7f20b72195d4c2cfef27ba14c9bb48c54cbe110310`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5614dab8aaa53a29a8e04e530c4d6e122371c33cb5a45aaeb9b35cb0f2529a7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b0924bcbbbce841c12e76a816409927caabd5c3a02c0f354997d7208af90e8dc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4371d68b927e1acdffebfc8083ca041fba53cc3b46aab26b15160b1fb131ad52`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9d88cb11a19d1476f51cbd395680ce3b91df99c7fc8e75cd123d5f8ca3fd95e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c286011a63c3c0909a1e035441ad4180be81fa70de94cb6021a783e76b0022a1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `acb1bd05729a556ce0a0c6d7ea55f325ee2219ab25000d3ee694dbac8bbcea8d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6bc84573e109a0fde9d1587c5704bdffe179bed6222c312760c33b53ac372cb3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d6287799127de380ecf17b9b0a30f39a131b7ed5c49a0ac1abd516dbca34d02`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c62392a5c5a09783163dafa80b53b153a103aec94c0b547944ef81bcc1d0d82b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad8eddd301bdaafdc8a6d93c4c8695ac5688a4da61519addf1768d1e614a462c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d3157d6ee60ec3a2e13da34817fb7a2d5e957246d5a990a0f547007a6085874a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6e0f18b3cb509654c751a862b1ce4a0ee7b904c5e038d87c4b5ffaec0e5279fa`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `355b084399529c4e6a8f6f28a76e7a08825179cbeac04ed1aa6b9fef3709ba68`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `43d6fa28810b8e7e04293b74a5a92cc035ee0e82d302ba3de62756f17939108e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `775d0863b8c2ed864227e6288f59fcef04b438d620ee1e05f419f672cb90e345`.

Go returns a concrete RGBA64 unchanged. Otherwise Go reads one RGBA callback and returns the low 16 bits of each of its red, green, blue, and alpha words, in that order. The theorem states this narrowing as remainder modulo 65536. Lean distinguishes callback panic after one call from the nil-interface failure before a call. The Go fixture checks recovery of the original callback pointer and checks the nil-interface panic implements runtime.Error. Diagnostic strings are outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L184-L190)

The direct same-package comparison passed 65,587 boundary rows, covering all 65,536 values at every 16-bit fast-path channel position using permutations, 49 callback-return rows, and two panic rows. It also passed 60,000 full-width callback tuples with seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. Run `go run difftest/image/color/rgba-model/check.go` after building the registered Lean driver.

The shared control calls the public Model variable that wraps each private function. Go passed seven fixed fixtures per model, including a callback panic with pointer identity and the nil-interface runtime panic. Taking the high half of each word failed three of four callback-return fixtures. For input red 0x12345678, the correct red word is 0x5678. Run `go run coverage/packages/image/color/controls/RGBAModels/main.go`. [Reviewer control](controls/RGBAModels/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `51b73647bf4b32bc98d1a9660ca4a07ddb53989fc1cfe8e87eb140fce3849cef`.
