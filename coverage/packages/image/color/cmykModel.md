# Independent review of `image/color.cmykModel`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The control distinguishes ignoring alpha, selecting the correct RGB bytes and invoking RGBA once.

Evidence SHA-256: `b626bb7061cdcaf259cb926b89abaf26afcc896c141436554e82c0fe505aec19`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `d95d36593734e673fa11fbe5d5fdafd23423cf9127bcda2edfbcb17445e097d3`.


## Current independent review

The theorem preserves CMYK values and otherwise calls RGBA once before applying RGBToCMYK to the second byte of each RGB word. Alpha does not enter the conversion. Using the low bytes disagreed on all three custom-color fixtures and applying alpha scaling disagreed on one. Go separately checks panic identity and nil Color.

Go 1.27.0 darwin/arm64 and compiled Lean agreed on 1,282 boundary cases and 20,000 each from seeds 17, 2718, and 65537. The registered control passed in the same scoped run via `make diff TARGET=image/color PACKAGE=image/color SYMBOL=cmykModel`. [Model](../../../../lean/GoLean/Image/Color/CMYKModel.lean) · [Comparison](../../../../difftest/image/color/cmyk-model/check.go) · [Reviewer control](controls/CMYKModel/main.go)

Previous evidence digest `e4f0dc9f5a848a6bbbd947af5aa4c64f4c58c7e962a3d7a1f0582c218f4f3832`.


## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. Checked second-byte extraction and that the conversion ignores alpha.

[Model](../../../../lean/GoLean/Image/Color/CMYKModel.lean) · [Comparison](../../../../difftest/image/color/cmyk-model/check.go)

Previous evidence digest `626d55eff28d61e3212349c0f8fe731261e017c64818eed0a7cb3c72267187e9`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `94c38e2972aa3d322fcbd9d69836fb161cd1f0f4005575d3f39619300a1e4848`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1022cd6a65bb2d59aa8e1893ce98e960c5ebcf7535c8b18889fe03e07cad2dd3`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `6ec226a7c090896ba078f497bd7c898476ee74c8ca5c0c6557040e12e21c3d66`.

## Independent review, 2026-11-28

Go preserves an existing CMYK value or calls RGBA once and feeds bits 8 through 15 of RGB to RGBToCMYK without alpha scaling. Lean represents those observations and failure paths. The comparison uses 1,282 boundaries and 60,000 samples. Low-byte extraction fails all three arithmetic controls and alpha scaling fails one.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `085a4b56f26ea6074a6b07184696e813287cc85c11f06504a3452d4d631e1156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df861dc01476c29e369c424e0151f3bce6dea68bbdbac9674004f34d8ea0b036`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d74c628f1574d5c4dc340c8801812a058f1032965685fda5fd7e72c3ff4d0e87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4f13589816567c07cf7f2b38f1dc87f909eea64d368979a8fc510956d53bcdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a33eedac7b3a7c2d814ab878c34f9f9db686fcca078300a3a7289874878411b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `721231603e0d3ffce9a4f24ade5faba94a618649196a08d08ebc8d58b6eaeddf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e288c818856380528b3d7a2e496fe6745d7989831c2c0d171b4b718ae15a452b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3c527abad97712ee404ecc7a2354e230bb73b6f9355bf2bd59802db492e0278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7650a9c6c4c294e69a838488941c26ff10ef6811a2288605f1cf378275eaf895`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbeb220c7671997c3544bceb57634713d19e05f8ec57a816d6e4dddf79a4ce33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cedd460cb6530b310431a4027d1f6af9ab598f610b34960c6fa4061cce7b8cb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `236519983f2c8ed7f6b8c4902e22d97a29925ed1d5171ae360f2994404ec0692`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26486fec61f446a108006dda1f2cfb5ededed5092f194caf4ff9f9d68573f6fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `891f3322422d289221901669b6f07da306f6de8a5ce44a65f310df73bc594634`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42d786efcba00151a3bad6475af00566164eaa8e670bda1fba1cf700b97b0a47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99cbc7333ca094b4c309bb555d3a804fa70f4d443fe45da47e4b444e6ff5d883`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c27e4761ad0e8db3b70dec2cf4c6305bd0edc230dc128ca1c55439d127f5eb1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64eceb29958af369c8282795d23ba9fafa5fa76f816c7fcc8cf5ac707820fa31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `452361764b03ebf2fac6a54d2f377f2f79827150f016d3abd4e469c04fef7844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4767864206012d40b43bbf68d8068d3cd9a68323131dd715d9acde286c57c590`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a514e1cf01d534220eae516476159263da64cd71243b1368e698cfdc59e3f36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93c33c81844c05194299a4eab75821f76f134c43a3352ffc8608dc30dd01f5f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20c6ff09233ac8f27239a82b79aeb141df5c06a5cdb88189ac8b161607e641b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25818a4ebc52dfa556fe9fcfc300873fda5329294043a6f419d9eaff17275b6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfadb489a78dd548423f9a2b572549c94be8d3ad5d1460d1852b854100ceae46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `461070862d5e39b36f30464403ee714530ff4fe9e9b6d80e0369bda9ffac7fed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f42c03d8a1ec5dfc7f113e065b0fe2e77835f7237ad6eb92d461675d1c3c4f5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8ef7c5a1844eea3e9930d4486a3dcb0f288b00693596ad8d841cb97e007c323`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9a8c4996527d67901a9ecd87df58a22154b69dfc1f3b994a9ab0b03752d3be0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7bd01430f4fe2d2738f67a127b3720714b8d657ec4ef0a488c5575a5a30594b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `421ba4e8b1af48dd0ccb4195eb59cea1257bb708af1441303daf8f5c9820a34b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b83c1b6d4ee931024eccd0ec46b06907c6230b67311a90e062cea4a3ad63e89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b1fa96d39729efc0ff5d1aab2c0914e5b426a6244c25e684757a153fe9acdd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac0b01c324e3c71c0794bd5216722edad6f9d74a3e2d0c7c231f0034bdc50033`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `875ee678015c1de33aac4c33303b7fd366724db247fc5769a7057993c25b3dfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7be0cfc7e632d080413cf54ec30cb3649c4b0f8b3b9f0ee4096df30301b10656`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8629f20546605f73c105058278d3f492d9fda14892a453117421b1ae411ec27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9c545e9e40463434f4657cbc699468efd6968fd41db513fe2be2f2d17781cbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77cb9c23a9f2bf5c57b2e2810509d893b9c515b38de32412638ff5b0f25a444c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8b54471953321e75731286c755d8f0a2b287a0c0ae8141e55c78ecc98c96512`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbb23c15683bf5b75363de8b1715b7c1d9eff7dad3c37d249c6b093496e237bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24414ddc628f4d368cb41756054b7eab61542c8f991579aef65af1a82a595de4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `216a9b481bdad48935cb5b15ae981b8f35f697f68965a369c82bb81ff382bd02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `198998313cec4737479cf0b259c890981329fa50ff7b715dfc8baa9b0e35d3a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f63b7abeed378ddb01ce1d308dde0ef2b1de9b2c3d1271e95f65dce635cc067`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ef03adabb925baea79ef23f2dba951e398955fcc0d369dfe77fbe7663421d74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38242701cd562bd422f5f17dabfa195b49dbea3d29e5fb47db91db9f32be8796`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2ee78b4a6a2d437b7c6c58831b38d248aac87db03423c83652ec9f5ce10290e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4504b4ea097f9a3d991e1af0c2eae06e7fa61dbb2b525d4395513c1cca55c94a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba0f9f32826480a32a6aec1686185fd5a351b577fd0526a95a413f3165237d0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b258a14273ec46d0eb35abc1fb874ac9417cb47649818dcff48ea1b8f6c0de54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `619f087d5609a1d5bc303c2b5781aa09bbeb99c21eb6cce6a6e6235f7837a6b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8ad13bd129ee916625355098dfe9f80189ef6c052ff54662b9b45e626a21d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36fe0f9bd4477994c736ed7dcfb5cebf091c158939232c7ac5fe0cb079ddfc34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9470fbfe35544b5c15f0f5affa884d4024c7da9e7f5cc8c1e0e6050d4c2241fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `539549be9a9a346cfdd23a46deb5380ca4fc5e30db1fe89442ccae7678f63869`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ef109464c58e298f4697e5b1e48bb958e785e0cc7ca43b7732e15624f9f05e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dac59981a737cd9a0ef42920c52fb598b6d46934a30e16313c53726c0ca2728`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `512c056e7f21ecb61bce1cadd5c4b77f32d2ef4a3df835a5bdde01ca0ccbf200`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e71a3f5c138652bdf91473ebb50f76526b43b3d5acde38dfc2d9142eadedc997`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5b4b259bf8dc9e9852440f038f9e0145f6a8ce9f6a19a0a518b1025d233f6e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9d9d6fd5169146e90d4e73c74e590b975357a45dc3e16e9b2d3d669d8bd6efd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31a2a91d1c27219a07734809fe2051d0809304189fdbe2032590c9598d17fa8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a306adfe9e6fe450c979dd4b2fdb678b62861afc589aeea9f90442513237d2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6d523055f293e05fa4da036942760abf39853a5f53fe2062e9f69e70006a26e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aa3a296a0e67490e7f7fcc700146deb2af45e8ea0b556ed4d0bc0b136e3a32d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9c30819cb27312ece083ca427a0f77241efdd0dfc0bd4f409b0e3f5064bb7b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbf1942c4d0ca030c4231e1fa7e2b4634a388382e1bfe7603dda449f6cfa0ac2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9ecf221d646e3619656520637cb54d831cfaed1ab46293f73acd5153aff7af9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `366e61e2b37a02c2216a0b0d61f5684d4c1cfa1465b778f34ce25d4ada9343f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96820cbe6e408e52a4bc30c51d0991e8d3aaba8a558842e63f0257efb03fdc01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `410ec9a827a74ec3fce6afef600b1634fdac3859df5248d31376cf2b22699bfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fad9e06f84cbb51698cd36671e28ce35cfc971a83f1872e6693d8fb5eff480d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3340495edd117db216b6e83ff3b9a2bb5a8b1c9dc5c8efecbb6ab6cb50a12c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d86da3ff605e8640c19f70aa8992a77f31071874650a4cc5b42df11e7a4f1c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `261b9f708681b24c81422dd94a8577166f4ca1b491dba68cc92235a73d97e3e7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0bcef601eaf0ba4b5ca6bd0a549305a97b06f1b9f36e6774c29f9e56803fa40d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ebad7825cda55f0e1a709852dc476eb2ef61e8250bc88356a49f0082ec9e43c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e778a04ae4229f6fd269cba1c35b240f52c056e231ff7abc8d54a181139d5e8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3947dc0bee7e88167c4fc8075386f368bd78ced5aec081c80c932589d8382121`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `64944de5081c4d55004fa2674b69b4b7c53934537093bce3ad4ee60e35e4d7ec`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec35c4f1fa8e548e259043efeb913c2ed7e50d3fc685aa0fc0b817965f34c20b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42797b93b931d90e54b0b462dbdab9a1a23cca9078bf0c3b39cde672436069c8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `822c73e193f7faa451f942641d20b79cf6ad34d16b4c2f3341ca0ae5e29f0cd2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c180086807453e943d302ed65ce5044a45e0c4a0837ca9cd0f3f426129b8873`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37dbac445f391c9c7c5710b68ca5924fc92610f74906760e9e5dfa2d35a45940`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `989bd5026228b1c3c8e2e1c261389df7fddfb5cf3b418661619a162dcdfca389`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e47ee9dd0f1b3aaafc8fe5189199f88bdc619c435391c6464c99fa5c5deaee2b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c804d50807df9f66eed00adb434891d54cbdb0d4dce5a8aabe59d4d3f897d68`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a165518fcc1886dcc5a1b8d5b62509ef23019dc370abcebb05a5a823778e64b9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `977798380dce3384f408f655c4143427ba3609afa26671b371a33ab867eeb752`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b9c7b576e0a49b951022eee12d6003175a003c5e8ddce0841084564cce9cb95b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `daaa4bc9386d54c7e76fbaadc90e0f029ada0a66c75291f2b034fd75cbf8313e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c2c5ad64faceea361060671cdb84f4c7b4523735f401db343d8421ae4328699`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `468a5c01bd3a7e03321540727e6e0661380ca22b702940d0a53177e79702d942`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9bb54decb378f59d57a45f0a0c088891717f3329df135c1c66d018d779e63eb8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5657c77e4280da5af747ae886ffa4619a8182e1c31439193abd6792791d4751f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ab8d5fa5830c6e0480a93eacccc3711e38ed3e18c8066a1de3a1946149cd2c3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0da2133e3d596b0e8336727e4e67847a36a558d13c730b8cbc824ee8bf7c84a3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `81fb5546ee7ede5b65bdbbf0bf1804664662c15c3456b8cefd08e47df27e7b6f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb07a614e2139fedcd49f3186e831a1cd24230ca6f7d585f17d51f8d107a6775`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `adaff468a59dce90f05524260e84879a1c2fa94da98d30f6d9efb19844bc3ae1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `958df12c612eb5bfaa30f19d65de65e6d6548ac97bc5c6685ce92f82ba7ebebd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `54d24018d82377fb2e4f91cb0a121588e160ee0f610588e29cc73374c5bec22a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c95d220c876bf1fe05038dd2bf3880f8e112b00960e1caf56c19845f32861c1e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af5eedcc59f4647091f238cbcb528cb76b4bd95f9a5888b065ff8593c4348df6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ddb5aaec76ee0dc93066d3f478171b020f26aa94157ab222d067e47137f1b422`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa385e15f650d0597dc55da970bce721ec7955d3e05df360666ed386a5fc81d0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a83bb0af149c9bca29e91bb9734ccc3ac65bd2c1d4ee6137769502f8733e353`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1493f33fb20876b9f069b41867179173a7ee84bb26733986acf59ccb3a9e68cd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6f4a6af70cd621d52d8e8de81ec5ce1fe8db0c70bb078cfb1718b39513286b3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e95ee71e93db3cd6dc6d8f242ca351a583681aa216da5d7e835eaa1393a5939a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f4ccddf2cd6c69b5b640483e38cc12369376e159c20378f7ab0fdfd1b85f47c0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `608ed276642ea88d56b908d39b49bb443872c36cc83cb07d17843593fef464aa`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `14c28d260b5a0afe279ad352734be1c93785c6579adcce02d07b69b8c6134d34`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5edcac43d3c1b66f562032d184bdf31da75f5929a3e19cf9f556ca8eedd6777`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2512e8433d873e3c1ba531c6ba128c39d013027900999b971824f76f91c458f6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `750ea12824cce15defac3e7e7e5244fa1ac65f8604847e768c87cd8c5f1f97b1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a6f68c9c98bbe92ed7eaeb1865a870b0914a4910cd4bab9f1e5b73bd56d2c890`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ad6dd1cc160bba51e9e6ed5076014a5cbac6cc6b08bc2930ec6d5d92777bb49`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bae70caa769ec67a6f1f466b6e595d3374f154df7c008bdf40c2ddba2ca5f3ec`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ad048f6df0a23603eb2b68ba027e96169854451a851c70950e591cc02b6f9e6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3cc7f0b0a19d0cedfc04405c3dd1f171b50ab847d8e0d6efba314cabfed46f45`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `236d260b5e3218d04a51922a03539bd360753adae075512667e513ca023275f4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37c3947995e40a88014ccd119a47bf345cb14244940e4e731a1c1ae687699b3e`.

The pinned helper returns an existing CMYK unchanged. Otherwise it calls RGBA once, discards alpha, and passes the second-lowest byte of each RGB word to RGBToCMYK. The Lean model follows these branches and proves the extraction as division by 256 followed by conversion to eight bits. Its panic cases cover a nil Color and a callback that panics. The Go overlay checks the actual callback panic payload and the nil interface panic class. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/ycbcr.go#L363-L373) · [Lean model](../../../../lean/GoLean/Image/Color/CMYKModel.lean)

The differential invokes the private helper directly and uses an arithmetic complementary-ink oracle. Go 1.27.0 and Lean agreed on 1,282 boundaries and 60,000 samples using seeds 17, 2718, and 65537 on darwin/arm64. [Go comparison](../../../../difftest/image/color/cmyk-model/check.go)

The reviewer control calls the exported adapter bound to the same helper. It verifies direct CMYK passthrough, the black conversion special case, and saturated green at two alpha values. Go passed all four fixtures. A low-byte extraction mutant failed all three callback fixtures. Scaling by alpha changed the zero-alpha green to black and failed that fixture. Run `go run coverage/packages/image/color/controls/CMYKModel/main.go`. [Reviewer control](controls/CMYKModel/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
