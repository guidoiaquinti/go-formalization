# Independent review of `image/color.nrgbaModel`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The native control distinguishes uint32 wrapping before division from the result of widening the product. The theorem also specifies the opaque and zero-alpha branches.

Evidence SHA-256: `f7388fdf0ec22171b801b6d70aac559543a0c9694e979e811a0fe1147c63f701`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `ba4cb5f432b4dd14aa483d7254aab51f8383d5fd97d92a5a5cec81563031db87`.


## Current independent review

The source preserves the exact NRGBA type, bypasses scaling for opaque callbacks, and returns transparent black for zero alpha. The theorem covers all three branches and includes the uint32 wrap before division for partial alpha. The registered wider-product mutant changes the red channel from 85 to 170 on R=65538, G=1, B=0x8000ff00, A=3. The registered theorems also cover the callback count and both panic paths. The differential uses a same-package overlay for the private entry point and checks panic identity for the callback. Runtime panic diagnostics are outside scope.

The comparison passed 358 boundary cases and 20,000 each from seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/image/color/nrgba-model/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/image/color/controls/NRGBAModel/main.go
```

[Model](../../../../lean/GoLean/Image/Color/NRGBAModel.lean) · [Comparison](../../../../difftest/image/color/nrgba-model/check.go) · [Reviewer control](controls/NRGBAModel/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. Checked zero and full alpha branches and rejection of the widened-product mutation.

[Model](../../../../lean/GoLean/Image/Color/NRGBAModel.lean) · [Comparison](../../../../difftest/image/color/nrgba-model/check.go)

Previous evidence digest `b783f5936df171fd0237a0d8d907afaac907897fabcbaa1f252cde8730487f70`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `0425597a4d303a6306dd2806b2600cc4c155f6d5433457acd19f9d3b5c7bdd1c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ab136d38d5a4cef8a32fa87b91e0226beb9671fcaa829fb37a98774cb51df352`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ae934758816cfbb53d010b0261b40f29198733562a7dd9988db0057a28b2907e`.

## Independent review, 2026-11-28

Go preserves NRGBA, returns transparent black when a is zero, bypasses scaling at 65535, and otherwise uses wrapping uint32 products before division. Lean keeps those branches and byte narrowing. The comparison uses 358 boundaries and 60,000 samples, including arbitrary callback words and exact panic propagation. The widened-product control is rejected.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `8782cb0e637a671e4102fb2ad9f5c85d4d9e18f6a327dc3c23259a209dd32347`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7521c92f172dfda30dda569f88308f179a3fc850ae49df064929afea0171550`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5340c584852c22f9e1a9796d7005c8004fd20937c7743282343316facaf91ab5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `933ce7500d0ee05677fe3ab25e74d8b34ad0cd34cf2137c144185b2b347931bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56faf0c04165698fb6453432171f4d814ef92cb8ce2bf5689311945cdcaf7b0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7681f1b014b539b4e7f11cd93f5aab0834fd799a87e68a6bd65d1af5d7e81b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e33849f83276f032d63d13c118411ad585178eb2d831ab39cc575ffa1101d0d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5716816805fd4003e58ee20292d8a92aa8dca0da47d65cdf899f75312d881471`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c95fe893f57fd9600915ce93a64d4c1212e62559bedc8381e5607776577bb651`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ae67a0c3017a91328d4416dcce516beb091223c0389921eab53e3585d371345`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `300b93aaee4699f1ad4f5d9bf8021ed42b05eb343636529daff7d98148b43423`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25cee361cf633457eddcd640efee5aa684f5813ae396f712299e68e371ac20b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f2a73929e4ee7062e79076d5efff672c823f3011e2cbb8cff66c830766970c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `747887e26f23945fde5c41bd6de455ec30bdaa820bb3d2885d11d44a83704c54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec92fc190e5e981ebd41766fbd69844fbc9093e4758539c351caddaed3e7809c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6111c014f7dad0c413920c595576ede45cc950c9bf0e932cbf5debfc57a0650`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2ddf282318b9fe9db46e6bbc8461c161f9d7e1ff5714ee1125571d9ed83a7f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `327b95f4a1a6eeeace55e8aea6c21c503605cbd0e97996a256f8750a9ea26e2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9c3d1fb4948ebe7031c1b95b88ef93ef5d6c46e97cde761c0d2cc46148334eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e435e1b35ad154def5e29bdef5024ec0eed608a4fea9cfd5732bb03e45164af0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `690ddb378f2253748005c663ff6e229b76146e3b1a4a45d4aee0b7919e3688cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fae4017db570e68988e6b789f7b3cc0927adcfc5045e41478d8747c33185901a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1a5c628381d8802c2e69dc33653cb9f3015f9e27b2b7cfa6f2a4d7a700efc44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4488823b9eeff9057b1f53d708010b2f0e5b637b93ab323e5eb507ae21cd720f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f156299493c15b335061f8ceb06e7469a0ebcf728f0755f065da1b365fa72f48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97c456478cdfe896a3fbccd1cc3d7f338597b227094cc345a2920caf14733aeb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebba950c0bdd0a10efdfbb49c99bd7deb0918bde48e4c1e5fdccef0eed3c51e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80ab972aba461ed4392fe5abfbbfdbc5e0c522171aaa2b9ec6b48ed70cba5dc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e45eef7480ea0af59eff11975014093d1b16aef9e0f99a6b9fd397c37904964`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6766a3d388cb46b558398613289d9bc6d9fcab43820e4cf273188557c623bceb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c4424fa9c4a07a0ff993090aaa9bff16655a3134ca42dfd798b80ab32c9348f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fd1a8b03fae1b397e8a6c99936f131556cd2ec84e1f597a838de1148cd3e589`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90df7830d9a3105d93bb0c843cab78b30a94be67a6470a78aea198afc08a1f09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86a24682165e3c1b5509c0306bff3f2a2fa9114e721eec866814a418be17752a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed2a15819ee0f9a89ac6bec2c594afb2ed82534e086e7caecef5a5aca4bd0e16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68f5015a6bae04918eb23936d3e33f7218a81940f3f06e6a439eac52b5b5bbf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f42fd0992864959abaf8a32c15d89dca8d29733c80c05bcdc06c9e49e04a8c39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75632377e90af3485008bfd76f98c3c09ab7a02da321323b5e30d84c375ddf19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0f681cfb2cc4cd6015759b5c2d05019808b700b031b214775bd7e997ceeafa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3a0b1a6972b88174d647afff73f96746c03f84c3fba152771d3da8773a34015`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28540e53691ca96267789953b84dfbdf50c5c2b63e9e9c1f732b288e07fc003e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25c1fefe5389be9ea1920b1022b6fff6f730cde9d4f495e15f93e335e4c438b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac8cc447ad75928286cd53b024a680e47be6721625238f008a45427d63ff6d3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24f85e80eea7054b52b6c0bdb64f37a8d9772a48d97c16e40bdcd011b1b1417e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9d540a34cdddea0d3ca057b21f89996e40c0739ea852aa1e0129ebe9df52dfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2518dc4b59a11f229ee85939fb22304216c6283b56e059937482d548edac82a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e68bd33f2793a2d5092a82f189f9670fd348a5abb5cb703b03ca30d7fbeff381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `044ae7ca7f1f074f7602b736fbaa6df7d9a465ef98ac68a623a20f1b60c1cf4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1937a3caede93ad5ace25b3d89b40e8ee4598b8953fa62d43b4a46b45e081c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `111735d194a023dcbd9574fb251547e4d61d5f79675d908b3f04edb2a739e8a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5bf902b2b6d22d89a3a0e61314e9e3b3358864784ff754b2f9a2b844a886d7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0ee84d4e35715c380f97f01499a94d168eee2e9154dffb8d7d3a35133e5e861`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76e626569ed5bb31f007f7bfa5798e5daa5c26462defe4f3eaccf67a038fbf9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3d200d35a57859de5afccd655fa4247d5996375585526db222f380e716865bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9f00f4a293b48558b28d4b4fa6fea55a82feb3de015eed8b6b7681d8738ea9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8dd3e948e43c70b7b81fe43ad10a7d66e86cbbe8bff471369e15ae935de4110`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b9467fa375333c0d327ac2c1a3300f2d5977b5b45d648f1e572849c0737ce29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2b87598f69fd1f83e3f1c421ca9fa8251f926c93b97d293d8d70afe41a0e1cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed6d33fcfab136504a50eb5441658d1934ce5950ed01d243216e9e94bed70382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7badf30b1a93315e28690544a062739e828c04a07ed144c5c2a171ba1799adbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c54410f4a1b669c86f33686a75c0905dfe10e5c9f8ab6db726d5ae68302338b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `313f78007d49e2a00d212a994532341d364e70dbb18c93bc76c2d89eed07233b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c383b41d66131fb7d710708aee443880d23daf6f594a8ab027452657bb5108a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fce9796159e5de5cc6ffe37cabf230143e0c1423d6bd4a19a076354d5d3491f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1161a35457d70d613a4c2c7e09428f4a5c407a4a1c15dc2d51abdd936f95daaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `953ef0651a6ce3a89eb1840e626e4d147e26ac04a3803cd682b94a6ab314a0c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6c7d2fe186d4cb4cbbc1e5e4b2fe2c8cdf46e86ee0ecbef37b4d8c94994ba35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa93e08bd0adc4f0236b0af2e0554776f1675a4c27d1bf13f3431b76ae65f958`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8480d667da00cea0fe6dc1c21cb02ee7b928c5f407dd5776e70103fa7b56f36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `622726fbc8b0ae01f1aefcc190fbf70129d7c338366a585947eb93961cccec79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a06d8094e2b49a8c7a443738a79f87cf44e957b799ed72bc43709dfdb609398e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc9b8a48f674b5abe0cfc2b40ed0edb537682a318fd49522834da696ad6d1309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ac77ecb405ac68b982f718baf62363495590af762553bc7cc6b9a5d78cef726`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3984f76107555e69f754b69cc37b34c203f6ab7de9f58570ae1ab9b3958fdea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `458b4a8500830659325251496d43e8f80b96f24ec47067529122e28bdfef3d29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09d958c4083b33a889bb152bcfb96aa88a84d8da4435615343c9a3e39e0c53cc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b6af03d9996c1e4c269f5fea0ff3cabf56b2f7c65d6a20f70ec7511490a6d6a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d549bd835548ab1cd8e69b2d5de3018f446da8ab687d05998e1d297c8b29c9a3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e24bb68d48d5d01915a57f2e6e0ddb7e034684310c777eafb880e1774b223d70`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e5832b82841386838124fae275218ec8d1953e5ff23d06e04724b00b5913fb4e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a8b3fcc59409af85e2aa29ffaa62a607944da059e4dabaf865921a61dd4b6830`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c23f8b5d4357d9967de118160220af34cef114416846ace59adc853c9b231d09`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7d173a5bd348aeed9d0b353ab1fdfcbf25a079f7480b63acb10d625cf522090`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c54807208f79573eaead336f48745b8b4ae38ffc0473126c45451e6db65eb93`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b2a6258bfdc93ac16c41dbe9f4410505437211ee97ef2e7d467b78860210d5eb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e9624629eb22a6efc17b27483c2d80a9050d47e7605b785599c1cff591eb028`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `941c755f7de9b35c29840e1d1c06907ee10ec3428190adfb2da7fd27a0a73d0b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `00bc012a38e09a3ced2d760520803e5b4dca5f305308db370953327f8d59dac4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1468e1c2bcce8f694bd6c83d09e72a27978887a930976adc8287084c2be3c76`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `230e855085ed486f6c236d5856c457bb341414bfc0b2e52d9ed63f23458113f5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e20d17f0bb43f5d6a836df5fca8b8b5c7917e3757aed54ed424c4ab54a255912`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf996bf1fd2adf1d123713dcc5e44706528468f9b1b0cd704d4b9a99528b7760`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2cf93639ec15105fbcff6b02160c7bfe995b3c40fbd6a7764c18321c87e1ca7d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d163a8061167b9c6e1d9e50a07957e7cdf1b4c3d12bf44f58f749233121ae04`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `463d84984c57f9416aa22c64b0e5c51c9bd3e71671edeb5f9d485ba13442fd0a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3c56acfde20ebb65de4a71e9ffdeac24bebfe0abfe5aacce928a96eea2b4ad96`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6692173aa78ac2cb2ef56681468deefbfcc38ddf6bc590e4180f8dc4c714e4c1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45808b712cee8d2dbc250db7e99287fa24e24e9b524d88c21eb586b406f37d10`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ba17c4eb1894040b069c05fbab561c1855623c84a53f581a48cee35d9215024c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff63f47abb1b0fcf0a9bcb602cc5aafd511640ada1abedd33c9b6067e15a4414`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee63d796340bdea8791166ab218db11fdafd625d8a683da14b54453cd962f3c3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7414115eba88c8bf3240415950524b17055011822e1c9dc79b1ceb01656dc2ae`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5761d17571437dd501f56a184ea06740fdf1ed6eb996a206bc1649d4fd2d310e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7096c2afe7c8b9cb79732f204ca0b32d34d18f67481d81b5d13e588497e40ab0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `902f83841dbe7cc0c4c83db48e525f1fad8846a167e5063a7fc70792f9e8391d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c56d4879770eb4db99803d0cca179240a2d6a78203262e84b5d801bf6fc5bb4e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4a4f1d8837488522d0df956387cb30b0fb9b3b7766613d929d4301b7bf804dff`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b368ee8757206b7bf05b6f11b2287988209a2a5dcca9274a618cbf0f6ecb7945`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1109f16293323ec8ea97b7b65a8d5824a086cdeb401107a52133be375dc19441`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b71683a596525213a5777e51105e3a930a14e8a860bc08f0cba925c5c36d49a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fa0f17b38e9004412c305cbe28a37f052caefa5507075e44b003048034c2a4fd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ea886cc0be20eeb5c0fdcba7f07570ac4ee766e0ce196357e7bbf7f103f4453`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03955678ee385afcc4bb08117e5bc4bf5d65ace57bdd0b4e248200f58d84e030`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6fc42b916182f0ccc0a6f044da08c39b887736617ac3b34d222384854ce4cf17`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `71d97a39da622fe3a81fc92c38639415c4f3fad235c4f2ef4ef508e46795cc8d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `207c6956fd9ca55627ac89a873247e33c5688aad583a4744505dc40ff4c6f33d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0f1c8277b20acefc163e1cbcc383dee2b2f67349a0b150edea763bdaeabd6ed9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2a65572909425d49eb3f3ebd0a2631a5694c8202e10182d02e1937fc43edff8d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `16762c7f1d0f17d7cd2dcf30554f9847ca737a126acb2ced7da3d3a2f2517d5e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e7c79d1eebb2132a7d4fde5f750b567c60393597d4d18f3ebc13ffb86016017`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `74c84299c2deda4a8977f6fe18a1483aeeea0925b77bff109d40113f8bc7da38`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d8bc5d4e75c94c3442439db28a34e991f34bfb0a768490a9a16adec621a7331c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f463d7547ce3ccee0ea79b1c63902fe91977ee221bad401e8bc525b9397fbe5c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `95dd1b5e33e98da165ab23e27050210412cddf6121aab17d232dcfaef7155a62`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06cf9269a3fcc729ecc1df231f76de842c2bc4690e54e587480c718e41f93b00`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd3e45b5829504af55eab04107ee5dc129b7a16b81997236f3f2a5e4e9b84c67`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c039665c1428279db08c2740b1c4096b75e980d4e4c426dc11c4a12899b4850a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cbd88bffb9ce2821885e479a9dcf4a08b5dcf709aaf256cf05a6a54045a81feb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `image/color` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bfdd097e7a446b101b8e5db9a2e4e1a40a51c9d923df28e06a0e79ba3eef2337`.

I checked the pinned Go 1.27.0 source in `src/image/color/color.go` against the model and its three theorems. The concrete NRGBA assertion returns the original value before the interface call. The other path calls RGBA once, then branches on full alpha and zero alpha. Intermediate RGB products wrap at 32 bits before division. Shifting right by eight and narrowing to uint8 retains bits 8 through 15. The model abstracts the callback to the returned words or a panic, records calls, and distinguishes a callback panic from a nil interface panic by call count.

The same-package overlay exercises the private Go function and checks the concrete result, callback count, and propagated panic identity. I reran `go run difftest/image/color/nrgba-model/check.go` with Go 1.27.0 on darwin/arm64. The NRGBA half checks 358 boundary cases and 60,000 generated inputs across seeds 17, 2718, and 65537. The generator splits the samples evenly between valid premultiplied channels and arbitrary uint32 words.

The reviewer control runs `go run coverage/packages/image/color/controls/NRGBAModel/main.go`. For callback words (65538, 1, 0x8000ff00, 3), the exported adapter invokes the callback once and returns channels (85, 85, 0, 0). The mutant widens the product to uint64 before division and returns (170, 85, 171, 0), demonstrating that omitting the uint32 overflow changes the result.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `5f72d4e7d909d2065e6ed722e95599a6f80d112dec37d7d24631642aca5f6dc2`.
