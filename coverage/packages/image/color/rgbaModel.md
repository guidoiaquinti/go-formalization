# Independent review of `image/color.rgbaModel`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The controls distinguish the selected high byte or low halfword from alternate field extraction, and check one callback invocation.

Evidence SHA-256: `0d84e98c762dffea421d96f44bfad3080fde918ac7cfc5b62da6768a81d25a34`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `c56a0b18c6f182340c386aab5d24634e634088af07647b8f38a4ddd319415a12`.


## Current independent review

The exact RGBA fast path preserves every channel. Other callbacks return bits 8 through 15 per word, proved by the shift-mask equivalence. Taking the low byte fails three of four arithmetic controls, including R=0x12345678, which must yield 0x56. The registered theorems also cover the callback count and both panic paths. The differential uses a same-package overlay for the private entry point and checks panic identity for the callback. Runtime panic diagnostics are outside scope.

The comparison passed 307 boundary cases and 20,000 each from seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/image/color/rgba-model/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/image/color/controls/RGBAModels/main.go
```

[Model](../../../../lean/GoLean/Image/Color/RGBAModel.lean) · [Comparison](../../../../difftest/image/color/rgba-model/check.go) · [Reviewer control](controls/RGBAModels/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. Checked second-byte extraction in channel order.

[Model](../../../../lean/GoLean/Image/Color/RGBAModel.lean) · [Comparison](../../../../difftest/image/color/rgba-model/check.go)

Previous evidence digest `4f42f1a2a486534f54a3fb63ac705a7a3e1cd7592129f9f21eb874311631abbe`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `e295c76914fb97363a1d05f8fa944fc1d4cd791b1fa87b7de2560517f1c9ec2e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7971ee31b585580dd26ee109b2abb1af2d2e8600cb4cc8d3806abc98cc8e6b8f`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `3c6690fd0f19e8388b4a7f3ac9c5d65ce30b56767796c0a92ebdc823078ff977`.

## Independent review, 2026-11-28

The source returns the existing RGBA interface on an exact value match. Otherwise it invokes RGBA once, shifts each word right eight and narrows to byte. Lean proves this projection and models callback failure and nil. The comparison uses 307 boundaries and 60,000 full-width samples. Low-byte extraction fails three of seven controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `4a5941e598d7a796be66b9c164fa7f9f782c501cc68aaae544cf4b3d9b6c83cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a13cde835962264969340c98399a8a6287acbc106426aea337f81b8d586046`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6b7345db81c5f5a307e675be7a1831515a2ae7999332118e48b0bc9728cd239`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77e48f5f7ac27d33b5c2f05c7b97663d5fb1eb11a7ac01c6afe6e7f6f3a3a000`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dac98998c14ea2b1fd6f1075e6b701c2309208212badaf6de17b830d0be24810`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df2595181994d8462e04b397974ccf0dd9ff01d07217e76a4c0fa85f845e7581`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b901d4e72ea0c97da020d075ef37569e0f6e7fe3e460283706ca3fdfa10f320f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32b6e1733f908bb93f707744c282896fa1e142c945e279ac3888555d94b8b580`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad9bebd0c50397186c3f90cd24c01256f39ac14b1bc7da14bb70e028e3864e68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dc1452152f5f56ea73710196745c0983da0c168f8d663a82b8c1358634b6b4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fce62b62c024053e6487a6334e6340dd5e85afd924a5f0813523b4a5361c61e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `129fea4950f428b6b31cf5894901dabf0586872a0c4cf4dce4d8b505c2b3a922`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3d8b64a511075b19fb0c570731601a058bcada1b60c30e9e1ef9b16b11898f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc0959c9d7c641780929b184958c758f2550175f31e5897a4246dc17c1ef3604`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a2c8251c92a77d17b3b751031a0e2d8ec6371c935d3c0444b9fdef5dfc8c9d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `961138d91c7a642ee625472fde78dfcb3267b433e89434b9673a9b72496248b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `960f7e78900fc3a21d1434ea4e5988f2e7608f492b6e313d38254458a351e128`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `224820a3b42da7c8d0d40429a149cbb3b5eb28b30ff2c4cc03425160811aab04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a76ecd6e374a785433d11b10a2254e49c74cc1621e2a7b79166bbb65f1a6f890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4413fb858e9177ef7d54e653d1fb81d4bdfae536a9a5f4354feb3152a1ffe037`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `431a69fa17a7114f8efe5fbbec3a50eac03de1dc5b79da49e23b997c8adee1bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa52bec67815bbfee73f6ac78984ce54b5d294467ff607643ec7127fd139a678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e61f6c10f24b3b8b5f37dfe6e6893a4441030b4d72af61a2f67ef71fdcb567c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `549cc019566fc76fa9e8cf1a69ca99cf179d17d4e77ca2023c3bb10ba5b88001`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a4c32e9e8b8bcf2737355d88bcc7fcece6e0623ce7827e64c4b25179ab12ce5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33a6d97d7c9f7c87541d2e83c20f439ed3d03e16ff28dca77d16d2d772954342`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `879c08ccb791afe34a018a33ec3e8b9a4cb81c4ffc49c1479cab572dd12e2854`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82e7f22f4b963d9e18f003bbe90147df06f6a01403ee743d59240d2e2546e9d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `332a1f85bbfe92bf6b7d6b236168b23f050c88e5cd7e7068accf2aaac5a12f67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b3f6f777b27c78b7bf8cb1c3d553c0d7cf74b9c0117a0fe10ec1c06e40d3745`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a369beb013537b050ec1553a054026bf319063e83b044dea09a8a25a1a3918da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eb482bf3cf162ed70cf5d8baea919723a30d26002e58deb88d6e3f8788b3dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c046aa6e36215dbd8f17dc5ea01b692db564fa16f3fef7ca2b7bc394cf13f69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0977ffc62e0b75f99e40f18e89c3f59e8decaaeb19ea3fc19cf5946af0f981a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6a5bf2634c7dba472585bd61ef3b64eb50103510dfa34baa0672cd4a3354777`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44540ef652c594d594fb682281d8a61491c4f9481807609033b6ecdfc5f2ef81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12525950bc47d31e6cadde9343dea7ecf7b6309fa2f246fa10e647f9dc4c50fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6fd792d7083977bc1cd29b5916bb847343bc617978287ee4f6883727295eb06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d0963b7887aea6f82f58cba1c9e656c11d44a9225c07c80c64c1d908928eba4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7982374a38911df931514091a0ec8bd9055215c99b4abc0326d0a5af80016a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `457ad015ea7cac3e45a719ca7c22d21e70d19736152c5c7dbf5858904a976a5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99c7bc85891a79bf313b7ae84bf2bfc6f93b9ba8309939a58cb73bce23528b3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63734e1da4df4bfe7b6d42c59a459caf9b34145bb2709a1cf0d9894252c3def4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43fe899eaa18fe92a036a9522c7f0e30e638de8426fcaf1aef958ea4e912ca03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `964b0e4c5c38ddc280561fdcac8300a031074264565219233c7974b7a9c89890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02a34309bbf31e4882de76a41aa97af70f08713d8c789672dad3884cc19ee724`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f044efb373bb36617c1947af3b45c9237b315de28dc3559d92f69575a49b8e45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `805693ce4f801c1caef7a8829309f1920238b5a85d022f68f43123d7f56cc561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0bac12ead92b303524f8507f6f28f3467fe5e8e0f2316a62d9bcec6b8252e72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e502520672566fc339efcbd5dc7ec54e037650f17f9841aa645b6430836abe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d4dbf5fc45dd175a903274ecb5218299e9b58143602b9a4fbfa156d93dabe84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e2a42790260f1987a5ef3950f8f970c37d61505c85054b54769024cd073fd6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `064d248ddc311f7ff0ff10005f0a3ed20fbbbac9f68f523c67bf1aa50cc03b6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9f4de227adb5a9710d6a6da23a773533acb01d011d4adaee2c6ce2fe42aaa3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7e2ef943d41b013a2e4527dab0856e8e9f36ba7fb0fd1d9384f16fdb9cf2e3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0260e315171238cd291753383af57b63338c1ace71d9a390e19db84801dac9fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e699b6153d2eb58498b7832abb7c6073889b15adb56212bfb00c938b7cfe5edd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `860030bd9f042e104e2e2878e7a7745c645bc419e3f55c4e349c2a050257796f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18b354ab8ac606322dbdac73cb8112b92819466cbdc8fa8577bb160cdfe8773e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7750ea739d137b6ebbca4f02d815e5f6ec962fa1908097310015fec56dd5f4aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e82be4b60aa3b5fd34214d45b1284ef6172849ffda862cf20a0dac3de03b03f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b24cab31cfcaf97844339fa65ea54ccfb5ecaf49d0e4bd48d10e4c7231a51308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2575b5b62836b46f01d5c317c3fc0e9cd4ee3b7e2a5509b6aadec9ec4a1522e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7eab0af0bc44a57b970da82e578deecf2b77c4151f46435e1088f104edc941f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35822b6d3fa031d491405fa06d99055a8f820dc9b3d695c0b707356ac687977d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a96265dae5552134a40ed1316d1454f8da1e2e72c8d4412b1788eb387dd567b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d88d0ae9cfdd2e7667a0704c89380c824b9c723ff18e8b82f4c18bc8ed49b4ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bac6d2310be39aec34a8e4a21e29474ef7673d3edc7d06c773eb346d004902f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98c10f050ef4b680be7ef680f2a86f430e85f3f0370ff624c664f3ae37cbe01e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57b9c445e29925e47ec951931c0423f5e7172443886ad58266931563c80fc52e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caf84467f638d94a8ed6a608220fef65c1011cf58a044f2a3ad1a07fedfd84ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7dfdc575d9ff241756138ffe2f85eb7c63be58161735d8711f9c74703c6d49e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d56dbc562d7f9260ff6e6b404ffd22388a13db3b89923f5857866eaf4e75c55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0208e4f518e459d40ce227e75762d719e0cbc7ebdc79abd55636966d1c6b18ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdf27607892aaefe14b2bf9ec4b946a2972ee12f3faadc602213d3a29a7e67fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38122c3947ae5f1ba7dc2422742b56001d44c11d40c290b2b3f0d28f0f42b749`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55068ccbc5ab087ad8537dab0271b2dce1151d3d73f3e0b0fcf47a079a34096a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f8ada51df3cc6541fe42f6d852edccfc55abdf3cd0cbf6910f3c95ce385d145`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca119d6ba55e03a0dc0a102a7f08defa0290c3bdda172ad9930d8df19d92a456`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc02310eb3b673b8433c9b25840c3f002e8031a8342209d884c765a7c61f0b85`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15984ba2dc8ec5dc55ef9e2c30965ba7e86ad9357ff4ffd95e7b5782efa61c99`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bc5bdd3e0601f37c914e4a61235b0e928bfa67080fd96a9a91c30bbc1acd9cc3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8712496dc2ac9b275fcf941f19d06f18b7b766721578cb3c0a651336692c88b7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c467a8cb2e42c2fcf599b16a771daa243c6100914cba5ae03f0cea3959dedc5f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe203f4ff7def1b1bbaa61b3b3efffec18854074ac765c7beafa832a9931615e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4e828fd0041915cc00470a8ea502f361380beb86f6cac72d737e8dbcbda50c19`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aeaa487a52bca69adb11197d2424f764bd06263077969dc85a43eb86cc18830d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf190ef4f5b5fb3b9a07ed039e0bad858162fb2e4872c4d4923c1de903216e9f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `86957af6fc5b6ec3bb4299496ce4f2b8b25693bcc8f24648733e336e065584ac`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a4590205a1b89f4941690fc8f0936cfa1ce66dd316948031ca681bf4a5991f86`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f6f1f6f62b8076f394bceed95b0957528fe790f0372d38f2dce170923dff3a4d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac9a43cfb8daac123f185f0752a5f1f505e6af62535dac5c98ab2ec8fc4e8858`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2799257c148b14da18bf78ab05ac44f96690eb2aaa447dca9e9f4330489f96a7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a512f9644504899b152d77e00e4ea20858db2de25eb798ea441bff45e773d5d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91e259065a4387fbc2f340ba0b095ca529ef4975413341c1afdb1c6e65bf6bb0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07616d656abfd6504168784c3538ef3bd5e6b6cae46355a09a2f65eff1279308`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc32526ab31a6fa8f6242c59fc0eb2b2fe6c225f8cee524be07cadd3964e1b6e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fdb699314c1982a9fb1fa7a5daef39af3905641896454851370f25f7c9ce5b7e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a451b66cd20be6016b533bb2759581cb3299197d58d8974bc7e444ee86db3fd6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `693ee15c99d92a3d1595b53d583767f19ee0e0303c269869d3ea8f83e2b9b270`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c011ff36e37f45b8d657ed92ae07ab785e2955ed04ff8c0228ba138252111e14`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b88fe5f3dac53cc06b4895a9f03c31c042c3bf9b3d5c4cc3830938eac3a87980`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b37ff8933c0848bf84d8f49c890f17b8a64507f981d8a6448aaf170fd7b00fe2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0834d86ba44e5b80a4c7d5d3c198f3c7e6244761d97ef12453b6c2f8e5cf0e0f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `82549110d961368cbbe630f3acf3f39710b55d8d38d6e16c15bafb617fa73bb3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c33b9a31e186fbb3338c1c9321f39c0b7d29658e8a65bdd75a706d7ff03f90b4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b51d50f65e4aae107d9616232841c8d5dad2983d7b45e4233d777e37ac47338d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `55edfc81c30d0338c2d2c803a283f59c28917913baf8932d88c402a16d0bf617`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a66e62819973095f34b7b156b8c8a953f5de510b59cc0a5e9f486be5b452a8d0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `124725eb3a6491ed96ed498dff9fb982fe0974e98b6ecaf5481f8544dbafbcfa`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca1e3d584426b21bb9c01802a4959c4871e8c21b2846cef2d88224915ed13014`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87b5bdbe97cf9a056315627aa5c6996543f5cdba298d933cc1c752093efca3fd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c5675143d03acc4c13afdcae2eb6c41dfe2f9ad00d90edaad948cb92eca62a9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1459cf5eae7b235580572c0d9887da10e6ce8835a90d2d8140e8050691a3901f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b9480c024d30d3436a60ce179b7a433405ebe2a73c42ac50d0f0b28c8107ce6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee898d8d50eafb2c5c3255d3b79a823c2ae9ef350eb17d770692699fd14c894c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c44530d0da53525424d5785ddc16c542ea9931a5246971ac6f766f7c327661c`.

Go returns a concrete RGBA unchanged. Otherwise Go reads one RGBA callback and returns bits 8 through 15 of each of its red, green, blue, and alpha words, in that order. The theorem states this narrowing as integer division by 256 followed by remainder modulo 256. Lean distinguishes callback panic after one call from the nil-interface failure before a call. The Go fixture checks recovery of the original callback pointer and checks the nil-interface panic implements runtime.Error. Diagnostic strings are outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/color.go#L176-L182)

The direct same-package comparison passed 307 boundary rows, covering all 256 values at every 8-bit fast-path channel position using permutations, 49 callback-return rows, and two panic rows. It also passed 60,000 full-width callback tuples with seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. Run `go run difftest/image/color/rgba-model/check.go` after building the registered Lean driver.

The shared control calls the public Model variable that wraps each private function. Go passed seven fixed fixtures per model, including a callback panic with pointer identity and the nil-interface runtime panic. Taking the lowest byte directly failed three of four callback-return fixtures. For input red 0x12345678, the correct red byte is 0x56. Run `go run coverage/packages/image/color/controls/RGBAModels/main.go`. [Reviewer control](controls/RGBAModels/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `3ba555642128ae149baef96462545b042a39834b9d3bdfe74c955929aa2d59de`.
