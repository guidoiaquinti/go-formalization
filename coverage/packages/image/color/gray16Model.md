# Independent review of `image/color.gray16Model`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The native controls distinguish the applicable word extraction or weighted rounding, and the same-type fast paths preserve their typed values.

Evidence SHA-256: `06a238218fb453109a652a1fa45314ffa0a9e08e1f8b43b778ab2ad3cd95df40`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `e0e3cd237f1b0abdce784cf14fd9411021bd9583a8aaa7cd1ed00c84665f2303`.


## Current independent review

The weighted RGB sum matches the pinned uint32 coefficients and rounding bias. The theorem extracts the high 16 bits and proves the unwrapped quotient for bounded inputs. Omitting the bias failed two of four arithmetic fixtures. The green-only G=436 case returns 256. The registered theorems also cover the callback count and both panic paths. The differential uses a same-package overlay for the private entry point and checks panic identity for the callback. Runtime panic diagnostics are outside scope.

The comparison passed 66,538 boundary cases and 20,000 each from seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/image/color/gray16-model/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/image/color/controls/ChannelModels/main.go
```

[Model](../../../../lean/GoLean/Image/Color/Gray16Model.lean) · [Comparison](../../../../difftest/image/color/gray16-model/check.go) · [Reviewer control](controls/ChannelModels/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. Checked high-word extraction after the rounded uint32 weighted sum.

[Model](../../../../lean/GoLean/Image/Color/Gray16Model.lean) · [Comparison](../../../../difftest/image/color/gray16-model/check.go)

Previous evidence digest `d103ffcc31022cc0d6179159c9f8feaa8ad0108ddad46deff6cb03f194356991`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a21a00f21c31e37f821912b3db1f2c7304608c7555c8aa33015a07a2eea8bfc1`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `2a9f31e83f1cd41c74ff5f807e58e1cad3d373d2436750429e44a523fa25070a`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `520815b7e8291e718419e535d4ec8f52f0a6d5b89be65e4c33b1382602cffed4`.

## Independent review, 2026-11-28

Go preserves Gray16 and otherwise computes the same wrapped weighted sum, shifting by 16. Lean distinguishes full callback words from the bounded case with no wrapping. The comparison uses 66,538 boundaries and 60,000 samples. The arithmetic mutant fails two of four arithmetic fixtures.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `1b1df2a8716c9a2aff4fc6eea477f33a87d1047146a3c52a6096157218a34eb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4cf84d1357bc8d08b8de1b7d931b87caa837d6ee82a5cdfea64fa920204ab21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c2f3e3572ab910c49bc235cd3a9448ce9ed96cf67690b0af64da1c4f12b7bfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e681cc71c3e559f21b40a620fe10dc20478b19aa2c2dbcb4174f00ef5feaef07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b0d2642bad0a83d2abf49b561854864e59621a813875b788de5fdfcee2d526b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `223f0712430a244a904eb1b38485a65c26991cc08ca4c0e606db538ff1ee4496`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f999f5633759e39553cc32e15daccb49a499b7d90fc40606b6279948b344b8c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `370ef5f83044c298c9e8e30a5b356b9786c98b35d0856c6e6af4e24a408a2fc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52c8f943f123f6a2178a6b1169aeeeca1180a8f1bc1b238e1fcf713a2b128bdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc2f1af1ea67a915b35f3c281c51006623d601ac9d446b3f39a474798fa3e03a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5593962be1259dc9e67badd6054de402e88e6175cc626e2cfc8672b5f1ac4fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5197eab06e57ce36b8e03a31b1f877cf82399284557830da11e8a745424d522e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eb3e1d848c5a64a64c411963fef1bef85e3ad2631f45be7972ab899fd035690`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9b6bf03d65322e39ceccc023e4782ddc2032b3f7b69aad9c07432f58357ac27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72d5b0da053ba162d5514795d3959a6a2b69f44381d39e07d5caa421cd986c79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `858c3bd218fc97aac336d67171624329385c31095215b8805e7f9384b3a3edea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04632f83fa53fb760bd5c9e071d0d61da7b1e76f68d70d7d5572a8f47ddccc1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea4d612b64465ac7074dd5a98a6bceb9d66a3b8f3ac953294aea29143fd86cb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38803f176de88af8ca98306cfd923be063f00b1c95b3cc9ccbf74ed8d000420d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3ab3d181798775cef41a9055921716d0686906cf7c5c0ad57e2cdf44b689120`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9a733bd741ab6df90148300e87a23bedefac6fd4d683ce225f90b0593815e79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8a5137defa67c2a51537afd41524528f84ef338531281a8a1efd4855c10d80b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `604293eb873ab579a2aea7a05a29d259cfdc14317b48ef0d16093b6cb8520f35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fb6be1254df575da045ae3ab0bc7064339e98f26e46b86bd0209e4a923005c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd7d58894918d1bca7853958c5fa0e866fe81b0dfd26d0c5d3c4258673756604`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54f4cf4109800ffa6671cd1e762ad17ab9e5fbad419b56f30ca3e9583d37fccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1d4d7efee9da5c7f75459f18bc59f1d05fc49960cdd16d14028508d8d42ae52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c8085e9619da3175c6e5f75b44c528c93c54475ee5af910d4777aa1927bfab6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83abb0a5ec580b907ca2a2f040a3ae31980099c53501c7607408f278bf89b73c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c03d139f1eec2315958d914d6e2616b670ad4cfc58f19e176e338087fd4a34a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4af4bb812bc6e89be1d912ca1423460948b6df8fc7164213a907e1d1ceddd77e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7de1d68fd977459164ffbfeda3684699054df6e53f3c00359489c4e6b46b13f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `504457bbb6a7bc2fd0a357e787c039e7075b206cbceef6f7089f56b7d30f2bee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e12b197ef8ce09264883d41dbf058b844f1edaa5de002141f084482f60801a18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20f0eddfbf6e796945fddbe7f63cb42ec7454b0bdd6c7890fa8648b00bfab57a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b4ce656fe22f330daa56bd011624cfe2a5b0c1de4265abe8479c8d169613eb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee35bca5ea6c26fc8bbc66f0f08cf905a992d5f1b0d6f64d5fc18b8cf3321453`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9d7773f18a61424d1b10881c2411ff94bc61fd8fd7c985e2d503807824bbdad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b1b00be46a0030cc3825b269a3b18453d84555b7b9144976a08343c6deb7b32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23986f408829e34cb4f3323fc6cf3f5d9858a7077505bddbdb921e000432566e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `136e13b2abe2d7acad49a14736962998ae25c9dbb6c1e0bbeabfa5ac9f5ee709`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2be519db9383dea11b7dac35f6a9eea6607c0702ef75e630e4ad683dd3f5a7f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4fa2d821763ebfd0291c38ac5dcd64898a2fa00580587b293d6fc03655ac27c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acffef98ad67341d1d014fc37fdd0b8af06fb28ad1def8fbf6fffd36753227d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b60f593fdd08f1d3aeb6476dfc7c65fd6e55aed57a1b4512b0984b095027981`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8676278fdafb6aa8866789ad5b0d89e4dead47021eca9eb07ebc5f1814a726b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd2008cce9d8acb2d945a8458029b6ca3d6eacf6cb0b31135e4bacfeb9bb4bcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0479d6fea8f92c01139563f4d03310eadcd6ed08ddda9da985ea3628b842dc87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4768f36b10c8c46da9cda35184535f01255905da505b4a12a0ccb7c2069b2e41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b515424dc21eb3743ff2cac66199181dfc88b5204cc59951a208b2aaef3744e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b16ee104029af8862550bb49601ab08def38805919960f48c0a5ab703ec40c42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49c716c73911e6c0380dd47e47be49bec90f199d031dfe6c2b33889016573479`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20e9fccb14443fdfcb15fed65c20f7d487b3b88c85cabbe384db6b78de282b7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbd0dc7e416e933a3a140c5e141db659fd828a758c4e0dec393b06a727e715a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83e678e5193af3a17392f34da8b3343b4a9b72ea71ee5e733384a91c1ed6961a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37928b6c1e674c48662f6f9eddae0ad70d7f8cd7535d0fd6168b5c41b04bac76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ba4187b1695c3602cc8eb195e63320dd89602b619fabe2757c07243ee579b0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb84bff326c3061a0fdcaffe97512fc3c68f6e7a237569d3c989c117c39bac36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8bfaa0fd7f60141ef70f98e6f3d2df58002851fa8177b7a9a066af2ad9a1b58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e722fe96ab0da97c461f4344bacfb93e5f7ae4ec848a83de26a00912add6f27c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c7ade18e02a4c5ecdb9bcf9eb5a55e0c27a74833ac726608a6ee5a82999c4ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cef6ce49254476f9e32e5245fef30bed5f2e2fc5c41711b709311e1c9e49557`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78015127341a044938ffe05268a70b849393b692bbec2585dab279c882096c2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b81f5a1a306280e79b0be3b88c144e25caaa346bbeba062a9a7c68e03927762`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a8730dd40b3b8c3ec11d3356b8a5cdf5442dfb26581036553de3ffc90b209ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `038a508f5926616cf785aff11aad7531bf81f59ef50f336f8d0b6b12e1696dd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bc35d5318a5eaeb6e0db6435f3662ea78d57f234c7fc5885fbebceb4a88ca52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a9a2657c5a14ff9fec8a1564358a4fdab9fa8f9f7fdd3c5eed5446787128fca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `035f1febb1a7ef240cc7ea3d160f7e46b44ab1d77aed97c1bc0cc02ae63320e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8bf8e9a73556721d6b6693934456a43c742f70a376e7a46a1444a062f606199`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1db884fb85c796207ae35e722f686163bf003c2794e564f75d7aadd4d0653e28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `295ffcee7f4c248b3ec48e5013ac571fc4b0aafc39dea84eecfe7d4aeff4906d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfc3d8aafcc55c4026489cf3f26c273bccf3543324a8a54d8b3e93f300cca4ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92f384eb3766e10a84f9ac455eeb7ef4501a6c2669aa0522a0ef9459f8f802d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e35e6ec3849be7bc6ab22a22c19c555ba0d0d34e9d6c914f8448c857243f6cf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30d320dc2d86ee7ee3deba495e4c1c51fd7641a5dc0ddb519b9bef340adc0554`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `58cc673e8393a36b347edd95102f8d43e0ed072ec4c8c6de3433208b3924f1d2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2069d9e875bf3e0ad784312a83dcd7fdbab8907b5a25bbe694036366688f9fe2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c9e61c76be93c5614992e37c3f2971842b74f9fab777292698606afc6aac7d49`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af094752e5976e579cb87a08871ac8be3e83f1219f065aca6d43eee12320d385`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03b6e320262062ae48e7bbe5e363ba5cdf213cd2a75a37c71eaeb191f8a29213`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `56a7e76ca44324572942ba652b8432f7caf8ec9e70df5b00ae5cb256ba977388`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d041791887b10c8cfed6bcd65b5dbf2a33a42973c54c9ca5a31305b362e25519`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81aaac68337454c4b124ffbd537758753e61a1fcae605acf1588ae2cffcffb8a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `034073f0d670da1dfd822a7ea4357c2acf75acce1a1e65216ee8d4c68cc2c839`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `25a50c443fd17f058945059a144db76909f7f1e9c1cb19f62494a4036253511a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a44cc26e4e72068f17d925f615c749c170c135962a4b70bf51bfc7b442cc1855`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f5ee4371bd3dd759fd52eeb4fe36e847fcb7235dcbf8e80ef81be1b3c138549f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e286486be9279701fde513ac4c72b22d8d41d013bcf6a2dd8237a0722200c301`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7315f80820b3c8b7d0087cd1e7103559835059ec21c95684ccaf29357e4aeef7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a030d706bf5d0416d0724b2eba7e35f53ba2c2c01c3962784530875de94f9df`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fbfcb2f35df74fd70b056d703d6fa60b07e9b7a29086b8463aed68ca5601466b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `11b48bda956dd7fd9f454db3dcc5409a5124ffa2d2eb5758ac8f6f0895bcbb9c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5bfcf3b678f116a4e11029a61a7d3f9c0d30995134ea8866e483dce33751c2da`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2e803097947b4049daa2a5288119d35589f3603136071e9dad5db3ec5db060a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f82a128a087deaf5bf346c94f8ccfca59ad2aa98f260ce6446b2508bc53d1f3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `520150f2783e19510e0dbd6c587d77b9adc982064f12f095f5d2e2bf45de2632`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27b35bed36eb14558b1d1508121eab8df21e14dfa6763ed2462f4b665d408ce0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `599372ad2a16d394e9b27bbdf0489139eddbf4d5bb982bfc013ef083f83c965f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ba1a258932d796934b506179a90b964cce4557eebb212686afae0b2b0f84847`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6757045f6bd28fd873758edd6dea81987d713b5daa24b3249f0b755ed243e7a0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5e7066fbc292983ad295708c7898dbbd6ff873f5f3df7169fc93e332762f9426`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2274a76640e96bef138bf7ea78cfb076302e424e57f1748b372787e7edcf81ae`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1017fc8a627adba6fe23156d840bdecd365de61467e6e9a3ea209910c4ca5fc8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0864c8798b33a60484cfdc8330dadbbe057f2c039c1c370ca8b4c67e3db655a2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee0103f185dceeb7f8858e05c5c31896dd7d7c3a4cff014379a5547c5085beb1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d274bb6d006abc420144f9521e13490e252c9a1aee13f6a83591b9eec66e6d13`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ad8fbd724028ff9d95ecd28a0ea21ec09da31bfaf4e54fd2fc49d276c40fb83`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3efb3b72f9a1b8a99dcda8e50c5694e17da3d926bf7b00bd54da3b010014862b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9dbbcad96e59e6afddaac27174778b5fc8ed9967e9cbe194f0a3b4fefbb9c5b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `22899805fc4d4454f8b7966e897aed9244c42e4aea6a7245af6310fd28a12424`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8e98e70474d9f6aff9cbb32e1163c80b98bcb05fcffc9b29f066e3985c57105b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ab5491a3f506f2128db419eaf9f2683890fbb5e6c601104efdffb0446db2c2a2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b5bde7b4dba65cbdf03aafe493790e771c21a9903d3b38892817c8d5e1a59a1d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7873e6f59faf5ded80476e31de23cef0fb79b97c30a45c17003d9a0880db216d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `65f951ab97a0a3f0cb8323fc3246c990bfd883ebea30cffd6e5231cf4e73d28f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fd65d4a1f5328d5ef41635c6875c3767144f4e4977b9dcc00840ec6e06ad2107`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2c84d7886fc0ebe8cb59de4d6562a2f7b0b55d22db3f1f01917f91e0d63a33c`.

The fast path returns the existing Gray16 value. Otherwise Go calls RGBA once, ignores alpha and takes the upper 16 bits of the unsigned weighted sum with bias 32768. The Lean proof models wrapping uint32 arithmetic for full-width callback words and gives the unwrapped quotient when all RGB words are at most 65535. The Lean panic model distinguishes a callback panic after one call from a nil interface before any call. The Go fixture checks the original callback panic pointer and checks that the nil-interface failure is a runtime.Error. Diagnostic wording is outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L263-L277)

The 66,538 boundary rows cover all 65,536 Gray16 values, 1,000 callback RGB boundary triples, and the two failure cases. The samples split evenly between 16-bit and full-width callback words. The direct same-package Go comparison and Lean agreed on all boundary rows and 60,000 samples using seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. Run `go run difftest/image/color/gray16-model/check.go` after building the registered Lean driver.

The shared control calls the corresponding public Model variable, which wraps the private function. Each model passed seven fixtures, including distinct pointer panic identity and the nil-interface runtime error. Removing the rounding bias failed two of four callback-return fixtures. For RGB words (0, 436, 0), the result is 256. Run `go run coverage/packages/image/color/controls/ChannelModels/main.go`. [Reviewer control](controls/ChannelModels/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `4bf31d84ebd29672344612479ad67dbe0f707bf50028ff950acfde8a9b872b43`.
