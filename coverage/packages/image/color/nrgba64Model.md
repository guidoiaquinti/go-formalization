# Independent review of `image/color.nrgba64Model`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The native control distinguishes uint32 wrapping before division from the result of widening the product. The theorem also specifies the opaque and zero-alpha branches.

Evidence SHA-256: `c18fbeb4b2312399595b89086b546d3c96a689cd07f385ca975300e50dfc31af`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `4f87d0c2e059d2c19aebaea4be99f1fe451287aa2ebcdded17b06dd381f289c8`.


## Current independent review

The source preserves the exact NRGBA64 type, bypasses scaling for opaque callbacks, and returns transparent black for zero alpha. The theorem covers all three branches, using uint32 wrap before division and narrowing to the low 16 bits. The registered wider-product mutant changes the red channel from 21844 to 43690 on R=65538, G=1, B=0x8000ff00, A=3. The registered theorems also cover the callback count and both panic paths. The differential uses a same-package overlay for the private entry point and checks panic identity for the callback. Runtime panic diagnostics are outside scope.

The comparison passed 65,638 boundary cases and 20,000 each from seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/image/color/nrgba-model/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/image/color/controls/NRGBAModel/main.go
```

[Model](../../../../lean/GoLean/Image/Color/NRGBAModel.lean) · [Comparison](../../../../difftest/image/color/nrgba-model/check.go) · [Reviewer control](controls/NRGBAModel/main.go)

## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. Checked low-word outputs for zero, full, and intermediate alpha and rejection of the widened-product mutation.

[Model](../../../../lean/GoLean/Image/Color/NRGBAModel.lean) · [Comparison](../../../../difftest/image/color/nrgba-model/check.go)

Previous evidence digest `0d76735504d47ff6e2cce37394d0ef4113ae10d8af730b6370ea707dc7e28206`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `4c88a3dc5882df83eea18ecb478517e5861fefb8ac3f32d13084eee53afecfc7`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `0a2c583002166a46dcbfe765fe009db66f0e580243ebddd30120f5faa954c100`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `197b463f6b23d99d29ed721753295c767780c9e78cfbbc319913b6a28237a572`.

## Independent review, 2026-11-28

Go preserves NRGBA64 and separates opaque and zero alpha before using wrapping uint32 arithmetic in the scaled path. Lean proves the low-16 result per channel and the invocation outcomes. The comparison uses 65,638 boundaries and 60,000 samples. The independent control rejects widening before multiplying.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `681e1ee9f86efa5f050037e4e271e3fab03d12fadf1a3ac03512c0e101821e91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83312f0a70cee659a57f56c0b3cefc0e8cb97cb5ee3ecc2d739e13fed4f30f2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b044bcf0e64cd10f00715af3a1396e855fb40b9050b18518fe610063200de65a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b386b4903eb2c63a9483075c73f0ce8a02a5b19e0f77dbed3beb330ea1709dfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71d976675ce47b32cb497b687973af07d6a6308ef701db1cde2b5b330efd1cfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `567ac3d42e04f7431ffeb4d8e8d9b2fffe585436bbb19147e275af888738553f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58d6b444902dba797d4d40b27a0ba145921c07adadfb3b33a82b69ab5da541db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c13148da1abd9ae616258f8bc32afcbd226484bc633a026c6ddabbf870439969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9f3104d2ae23e7c8ed2a32c6c220d01ce821fdd9f3f3566d67a65c5baf57cae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb896aa31f6cd2c63df3ed3f319b43ae1bea01e5c3775bb2bf6e399a9fe9f875`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b18053a168d0f9da6ccf27c1d5e7caace63c768348cfa24acbe8611d1af9a1d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01a0d657bf6c8fba274403a6d39d07178f6a05d0db6ef97cd4aa56353607acba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aef65ea8998784423b165e5a18bc19c7a003d35c1892ea35ded37e25c456d0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b359754c51a8c15c6ee9a64635ccee16ac8080fa229afc400312407784b0158`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47c04c87ad9d46f24a15b98101055cf3515e11c51573321dd1caf4255ee71b24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69c3216b564f8c59c59ebd36de17a060b347ffc8e95f6c60f7b30b9c1e3ae42e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `529f6e0dd9d2a01805e6b6c9a31b120167d77599c74ba04ecf73ce590ef9a53a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1e95beba9c518d9dce625f1261c93811136178a41a0125ddd4b4a371f3fbdfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5607d7912212b63dcb89d8f03b5599d9a1499c4c762639ef9fa563351d724afe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `110b085c540cfe8f8787e14f4acc1552ca84b0a851e6da96aa8234fc0b3095da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34e3522ef6ba636e9ad23ace3a990b365847ddc752f8e526584e0e379ca83f13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `235a539067f4e0f9269c504982795e6e67ee65866a4bb250f171e7405dd48dfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `166ad64ef21c4859db2035add7c36e09af94aacdf2ca9614eb4ad6e9da2075d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b887e3fd4f3f80add81eca23078808c8c28a41832335456ea0c2060c2bb80f57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86009c8da7d6f5287e8c357a8100d434f3758ac8d443987baebfe712ac9b0d2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `087893b888c4d9a7483ada94ab4fcdd551782f7f8d8e955ccd0775093b28c4b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c044bd321911ca023ae467da76dd721d5d3cb0ae38f9d9940c071bf1235a200`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e04f503ac0f880b3699fec675e172c1d2c5ad414c41f42b3864a342c3566eb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d32c9e6ea07ad51f5ca02d76fdd52047c3c271f8c6096e80be5e4018d9337573`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa8f152b9736acd2266e2bd121f64b4701a781643e2dfdd6d6ca2eaeb9b4f217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c45bb24b66c9eb293cd1f4d12fb725d04b5948ff86348612b494a84b129d5deb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3249c22280771ec02861d587ca7ea3ed9b8f645e07f5086a2a388a022318f6c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d38e2a433f0d4a2f70d33bf56bf2ca3e7ba497297112978f65c44504c0e2efe2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7625e1707d4d5054fb06a65d70f719d241fd12b8282f1c0c93a8465b8ea6913`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ee08a2fba7b4a2f307c079e43ce2968b72c7574e602f81a7fde7b2e776b5fda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2e7ff14501e19522f70a94fff8bfaf3796effa4644d9130249914abbb32a6c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0284edd8573e24fa13bbbe4bf243fbafb650486852793627102d974dad179f52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b82c06df49d6eb5c6c22372894d5de4919939455b9c7c676f1906fc617e4ec12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `694862183ba3f0b5420d3661e22b5ea8cd93ae3f131f010d84ad6adc4f893069`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ec71f0cfbc6d53b997989fd83f31e781eefce5ed7977d05a9fe984e0d6f5764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e40796e232371bbfbb95ac169efce8d25a4fd61e793a4498c2be0fbc2653217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7b7db7269866ed743b1f792af768f982904a5abdc40e9c9a9b8ed0d38fbdeca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a63ea91573b5ced8d1978b61b65eed7fdf44bcac818da8c2ef4af7bfae0803cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f731868169557e42e58a48cde2de78977ef42031af4ba5001a84a0f65bb0c69f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a84306c0af2d18a63c36ef89d824d4f679c70023d17d51f83291094a54676ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dc19b7acee20f920ab6876530d2d1772550f50b03a311003df6ba93651b697b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7869b9b73a79ad422df7ce057e2f605d847f68a695f2d8b6e6163cef33fe218f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5ce0b63d3492b20f73f879fb84ce6676b58ddfc254defa81bb215705d9f9602`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b836024365ce9ba6facea9d7649ffdcfcefb7c141c732b0f91ed9d8981fd1277`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf7ed0252ce6ab2de2d35fb50f358464c5cf304cfc2d9ff3479ab50fdb63431e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2c39e8c9188094aeb678f3be61cba23707f2b979e8b80d03171deb012a46ded`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0de4c33fcd76a3b714286a8b509b4447b9334193a9d1d74fbbf01fe2f23f30b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `991d6a0bf840d04835b6ff9ebc34577c524a774eab1971f11d9e00c9851ab462`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4124cb8cc1e983751415ec6bedd5ea7a4605815c886bd28dd8c613de3fd6e288`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3b778aaeedc068f2fa10d06c8f8b849f710e83f305962a961c6601dc9102ffe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb377bda1cba3d1c1e7fed2456fdc860817970034c1f7354c06da4ec79b9a3f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08b0ec52336b28da2510f68f2cd826c1d8e276c6cd000fa3ca42274a1dd60e73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c07695865680020c43f29daaa9adf2f96b3afac5a41910771f8e630c4ba9c758`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `910fcf78761afb05773077a2245011ccc51d5a3f528cc11aed24c696c2cbb1de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21ee2141d984ba024073ee95a0d31ee70f967807e66610e9c32b324a9f0b9cd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c7e245d6c74186e74069c3c6dda8fc461d0207531312650d351226f5fac9a9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8da9562613b4112dc2709d28f2ad5c04336961a74303586e9d510c04d672a8d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d59e111b7911d512463c054e8d94e42556dd2d768876406566fdba1c45ceff2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77dad95032c9e44014ed79860ceb8a83c697a3ed3bd65c129e6b092f3fdafb46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47fd4ce71a0c2174bb7a5d3a6eb810ed8b468a39506675f25c38945cde8c3bba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ded28a083cf6c8907e0d5e71ca23579dee99d353c397a0cce64a7a6fa2426ad1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `488c26c7898d616d1e31e1c26bb1404a2864d31bac1f28880c24b6ed55328f57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eafbb5a7ea58c61da7958dbbdd7b68f3ae159a9a12e972c35e0a5e50ea64c850`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1a3996a2f13688c4bdf8144c1bc44e0c6d9945dccbe0ec90cbcc5200bfea5e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c4c314c7688c25197ec3845324bec929919b9594981824fe2117d41fccdaae6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9cdb8842b1e3929d7a42f3e5ccf25070145ebdb4e8bb8dc2557d9b21a91ef46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51000a306049833605b7dfb70e00212e4be3523af21afccb4bcd009c0b4cae4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `888865fc2b46d432530f9746a6a52af11262bfd75b2360d52ad3a772509b39aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8743d77aa1f0e64ddf19f06dc9e85ee613728d3e8add31eb07b188960a3f0aa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `284508c0493c95271cc946342dfbea06ec795d32e347cac4f1b90e8d3f68f08d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cba50740c6a35c7c11da98f5aefd51c5b2a89e0f871bbffc1d92611a379b2281`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `205758f9899d27bfcc2893e911d5a3b0ce019ab98b5eeb1c9ea8729d6de021c5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89cd4b9b4989466db97cdeac6bd5459d69a5e3911f3aa4067b3374896bacbcd1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f840758cca131970e032868b7d9be7671d3f328ee9a0d12fbd1c577729adf9d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1ad7943f9faf17a9c1f522245e41653fae9c51e2dbd39030043003e3d4537c8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b58ba162fb6a77194c2a07537e5c5b789930c4b1c04d39257ac03227d2336c3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a3e7abfd1880d491da52d40be8e085179e7c8a32c6c643a89923b9a585d0eba5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `436cf0e6c67bbce3fa6493c8eeca319e5b26ecfdc1c4d593ff24dce86a2f2e10`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50a57e07001cf782269726335bf512a336ab6ea4ded9354c8da827530f798087`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `063098bc2ad004026b68b2ea4151f8ae5c476bec1809fe45238e1344fef733f7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd436b6869f02dbd9d27f5968eec9427dd901ae37878dd51150d24a2c6c4e25c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `30dc54aca73d9ee89a8039e97e5ed09e6961376cc463d26139da1e014ffa5c6b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0eec150a25add66ebb2dfd7787da5bfd27941b6435ce43c1c16c3db9aa3cc65`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `839ab3bdc5fdf7ccd16b2ca3549d59b23da928b178e56ffa23e7d0c5ed0eb771`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `990285d2f556b8e6c4711e00a835735298c40381acc9758e0aab65c9dc829401`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe2e87dc13ee7fef78a74a4f7813c784cd40970135a16bc903d356e1b8820e19`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84dab22d2c2b9c51b09319594c1320a3c5bc87f3f9f2e91dfe1e9f55d2b4df68`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5209f227d316d16ee638aacc03cd185647c54a7bfe967572f5ccb64a8a3b2121`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1d9c6820cec809e4a3548da692848e9215c664ddf2bcc68b55e4c731c99a453`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db4c144445bc535ed6aa4cb89f9d2f0b1ff4498c0fe340197c5ee95f38f87f3c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9ee15ca3d68bc48b4cf6d6145219024aac1be5493ca4742552d40e9938506cd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `997903850171d90532793250324dd9b12433c08db014a48b493a9f4db91d7044`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fda3f2ea519076b878352794df0292241344d3a1cc680fee5fc025be1f0f9684`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db4e6068df40c4d27b4d0edc78c2d5efe1e935da418152de3be40189da759388`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1add33c41aa8c32ebf98abbaf7af2ea901ceb010414588ca174eb82f483f428`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3051e9999e36c700cb238c28abe0a6e0bb440a532d2fc09a4b24171fd2d30718`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `524d338b83134e69b26514319e9aa5948c70606c69fe8573df21a40c81a2d3e2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1f981840172639b2a6da426107acec620abfac708327dd987d709e0ecba7664`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `26e69bd08698d88ae5405bd611eea1c65d035bb54a926ac97658dc2a418161c8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fbdecb24b51b2d53e7dfe8adc49ae37c01a03ae5f59d964437e66df250e3f18f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c64884f569173c167da82940441ac795902aa65563ee8934798596dff589d13f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0dbf25bb7660753ebbdac4b06301c6dbdf82ef0f68bb497820d6a5aec383ef9c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `be72f9c261fe91307285f0ce563c04ae63b5485342d2f17a84a78896aa081ce4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `846887c073c81d8a38befc7705bbe8c09eb7f1b466a086867a80f8ca8db04609`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cbef9884a718ffd701a58818c3c198860bb5aed53f8eaed70679de75879dcad4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c03ced470cabd31f1a990f536907584a8a9c6fa6299ab4424e80dafaf172c855`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `41d8d790d0562e9dbd1c946aacf089deea29c2b32021321e426b707e92e16749`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d788ab1e7679e6973f88212fc73cb0c33d7e85faf623b17036feb599aefbaded`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `106afca55b4be81634673dd5e71133da005198e27312ebf331ba1492eabb467d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ac36b472cf1388a187194d3d0bb5252e7b717b1f3aa35e936c01852ba06d05d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7a381cfb001e818e7751964159724a96bd6bdf0dc40f786250ecf127ea882dd9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8aa1255ae49b5823bbe36035a190c0ea7eb176b4c321fcc43eef98f78fe87874`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `824c18c259a7dcad509dc4d6e96e1d876e1cf0d107fcee63c3852532ed5126d0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cc6c0ed39d2c22132e28621c76aeb0a508aa6d48aa7274eca3a408e99a6e1d1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `475edd3ee373eeb98f980b6717701a9815e9e50a30c3bf11fce799528aef73f1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ccdbe36ab19bbec4497c4313748997173707743f35444daf5ebaf97d3b2cfdde`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d6cddf80d2f54c228e2dffd4fb15ea14b06f298dc1c6bba135893c5c9e38ee9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84ef0bbcadcd76732244abeb2767cd23d4a56235beb81ee00711d0943c0db762`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a59855cbfaed113786135f83304ea957654ebd1f9d35ad46512e90f9290b4a50`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6ae0acfe1b3d194869b8dd2ecd8a1339362b2c900deecb5e1a6c0a7174d0c69e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc5883fd3f343ec38a23d775173b70b65cc010a1ec314024d28c15c581906bdd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60ea7efdbcf2a509f471e571b1b43a73d317e6bf24301162ccd969bc340ff949`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68db798dcf7e0b5efb3728cfe7e7afba38cf913d1dfa338d45be805aeeed0338`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `image/color` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d78e2e50d6afe45f28d582bc7dd3400b28dfaf947b3963df58a41be5ea43942f`.

I checked the pinned Go 1.27.0 source in `src/image/color/color.go` against the model and its three theorems. The concrete NRGBA64 assertion returns the original value before the interface call. The other path calls RGBA once, then branches on full alpha and zero alpha. Intermediate RGB products wrap at 32 bits before division. Narrowing to uint16 retains the low 16 bits. The model abstracts the callback to the returned words or a panic, records calls, and distinguishes a callback panic from a nil interface panic by call count.

The same-package overlay exercises the private Go function and checks the concrete result, callback count, and propagated panic identity. I reran `go run difftest/image/color/nrgba-model/check.go` with Go 1.27.0 on darwin/arm64. The NRGBA64 half checks 65,638 boundary cases and 60,000 generated inputs across seeds 17, 2718, and 65537. The generator splits the samples evenly between valid premultiplied channels and arbitrary uint32 words.

The reviewer control runs `go run coverage/packages/image/color/controls/NRGBAModel/main.go`. For callback words (65538, 1, 0x8000ff00, 3), the exported adapter invokes the callback once and returns channels (21844, 21845, 85, 3). The mutant widens the product to uint64 before division and returns (43690, 21845, 43776, 3), demonstrating that omitting the uint32 overflow changes the result.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `7f1c3ec3af47da7e93a4e26dcff06d1c9703d83c4eab900b6b2114644b5904f2`.
