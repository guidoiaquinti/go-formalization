# Independent review of `image/color.yCbCrModel`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The control distinguishes narrowing the intended RGB bytes, discarding alpha and performing the one RGBA call.

Evidence SHA-256: `915dbf7be235d115f7c136313761d7fb25d30a6f1c452af063051410e9f3ca05`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `4600c7d63cb7b131e7d2a9236fd58892e720d7defd3ae86a0d37f31966d944ac`.


## Current independent review

The theorem preserves an existing YCbCr value with no RGBA call and otherwise converts each RGB word’s second byte exactly once. Alpha does not enter the conversion. The native control distinguishes second-byte extraction from taking low bytes or clamping the full words. Each altered conversion disagreed on all three custom-color fixtures. The Go comparison separately checks panic identity and nil Color.

Go 1.27.0 darwin/arm64 and compiled Lean agreed on 1,282 boundary cases and 20,000 each from seeds 17, 2718, and 65537. The registered control passed in the same scoped run via `make diff TARGET=image/color PACKAGE=image/color SYMBOL=yCbCrModel`. [Model](../../../../lean/GoLean/Image/Color/YCbCrModel.lean) · [Comparison](../../../../difftest/image/color/ycbcr-model/check.go) · [Reviewer control](controls/YCbCrModel/main.go)

Previous evidence digest `057fbcfa366b1dd1548b598af91104a43e318da7d529dbdee4a1f4de64760193`.


## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. Checked second-byte extraction and rejection of low-byte and clamping mutations.

[Model](../../../../lean/GoLean/Image/Color/YCbCrModel.lean) · [Comparison](../../../../difftest/image/color/ycbcr-model/check.go)

Previous evidence digest `a20ef0ae94c5658560cf1dc55e456780f08169fd06ed952fd54a7ecaa437de5c`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a3a30dc9be636167b36438f2cb3b8911e6d55c930f113e08b2d4cffa44eadd74`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `7c96acc9dc21034fa68e5d56d752836ebaa6aec53a5b18e935b417315c59c2e6`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `9ae04df20d4677104fe34ff199013b4a65bfd6e926f551c72f803446dfa20ce1`.

## Independent review, 2026-11-28

Go preserves an existing YCbCr value or calls RGBA once, extracts bits 8 through 15 and ignores alpha before RGBToYCbCr. Lean proves the same behavior and call and panic outcomes. The comparison uses 1,282 boundaries and 60,000 samples. Low-byte extraction and clamping full words each fail all three arithmetic controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `a059c61319760e3ff0324b41832637f6b8cac4dc720d5b37339787656068e6d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bbb3d2d2d2c53674b08c2ecf4bea9459ba8fd70514c2000fa3fe8ce3d6a95f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e0b0b56396e66282fabfe132e8436ff7f46092a24d5762f7ab419b2d998c34a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98343e78334591cb25f494ba08af98daf7e79cf4f2a1985383ed262fdef164be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64c2967f98bca12895b012ade50d23a0f226d6f8223811715af5615960334860`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1db1cf2dbf1516f63ea51dc40bc363afce80065e48ddaee85cba06a4fe02b4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b9614f6b106c7eec3a79928315258d778965816838550476b4a65c424197073`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b431e4c024c2990ebe71498b7f7392d4eada12fc456cb776fefb1077b4e4a078`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8e17575ca3272daeb407583884d668e4b2d6b3848ecdaac3f9e777a8c0745b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e76a23b212fa72cf8676e73a2b167ae2323264502c95519a6378a8d77bf10be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6cdf62347946d34a9661aea81c1447b4bbce6f689b11fa434677c6447cdb5d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `238af6fbe3aba5eef14615f5ebddf9f68da0c928c4e24ada516962fe9c0c0d33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eba457540f28d775ce6e31191da5c6b31379ba743b8b73aa03e3666ce4cc2de6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `340e07cc1559a1890d12b43a1b8b3e3a07beeea635535813f3674e3cffed61e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `422e7eb59e4ac5af65003c9f5cb6a9970effc67648cdd7c0706c42ba8f9ec279`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d46197fa88223dec9d4e2c1eb0641e85e391a99c64f53cbdcf314cd143df1f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b7980975b6a07f43ca8d9a8dbb381202e39df920c0f72ac6f13fab305c28925`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `462468ae3f66932dfc8362407faafd6d57db7764ad314ac02aa9a56f70c99fe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b25dd314795ca06db5d13a859cf441fd2fc78dfa90448c3bed7f6c141946b610`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ba407fca2c768b00fb0b5cebb64f986534e29527c6deaae9cac0bd49b38caae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5866e614558ef7d93ebf64981f17e4525494ed483cb430648f6a7fc3d3d6778`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35ba75a2d82d960141453fd5dfb42297252265887e348d4c22580b477a4a8140`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff8b8845e81f97598968d52a8a27e74e5e7ce6fb4cd464dd4926cc045692a547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1087bcd6a80655cc016320c510528545164c8577341382ebedf60b82061477ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c967ddfebcf0193fb118b57c4385b2d27599157194b83e344fd61aea4958cef7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a47b7272e56b7f491780db0e0147682c81f4ae9ba1f40b820b58fba1db772714`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6ae3d1354bd6125a72ed617065ba5a4fa278fafaa8a5a3d7afee6a559f25f22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6aa6a9661828c169e6193dd7fcf7ee24db8b39d6c7869641c6229a888dd26f8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `324ef5a50620e0cb5c8df8cfb73c65c8a9ae4fb8619c5597c789a330434f31ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dc3dcadd75acf6fb9a46526b90bba1397f937b210646d6f82c5ebabfe0e8859`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a3fbc684fdcad227a2f8c64d2bef2238c931bf35d28122d06dc8d09994c8bcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12a03e529dad9269e84e1df83500a1e52307b5ee6655796f3f8827756e694b76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b1b9b54fa534c2b54829a4d594698848c75177e0ee7150892b983d9a60244aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `342408499268460cb94d64090d687a4be80e73c8fbb77d60d6556a3bdf7c510f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d15b32e6e11e79a29ddb464b978c057f6969c6c35126460de04e60438b4614df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `465184538c90a70c613eb9e49a7f197b5a6f1bb518886f2bdb0ea65f72679063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59fe91bae91fed827de258b54f75ee90f6d68ff4753edc32739613393738fd2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b025b17ca1b378278f1aef2962733bcf1f4513fca90813dbe8424df8084832ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df641d2387e4d0c7aca26f2d9043906350e047f0f612fdd5d282545aa307d605`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05bfff2b42e9eb6cdfb1287349d7814b7d3d97eb748c323c24739202ef12f9ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f98abd0f2b765d4ebe863308b6a6cd4004aaefdf19bd5b9a13631db967217ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3b47f673a05b1ad530d844285e28b25ced62c214742b0e795f10b4563429092`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbfdacbf24d3ba237e93a988ad3885460b4eef5a4d8911b638806b1095b2a85d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c83c8209c61b1ac1facb576915c3a7100a0b4750485adb767705fed70d1a4785`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f56db0a70d85f42b4f617dbd4f2cdca14119bf48a11ae6fa6af75ee52057e3dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba5434958b7392d852d0f7e3dcaf321c6958ae62522e733a604620291df554e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f8e9078e995499038186c0bcfde62dd22b2ff10b12d6fb2b222440beb9b9e86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ad1a08ac51e6b19bb857dd0483c9e12bd9c4ff211a26aa39d2062e230986276`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b94a9b3d60f3c45b56f2dfe9e9b5ac90e2427c95268bec02a5d5424846a3128`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ff1221a7343465570a972255898056cf05766f04b988707f1c7333eb45acc08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d3319ecfe5f805e3d580f3c383129d632d64464d137ef1dc7f1f9b486366e06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3791f728d1f4786542008fbe19a06bf5987f73017c3cd2492a3869a87e166d08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13f56a25a2110abf5983d9ce71a305f098c6ff39d4ce690ef157f2e2cbb62e51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fca7ac0ada07fb4c04296c3a5e90e626dc6b48d38ca94d777777a8b81a9b30f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77d7914040c76e3a9282c6c23ac26e5d1ea4a0d8886c6d3b6a1af149570a9c4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ca3f07bdff69979803f20643a2a3f9ac0d1e3e545c31b94923a04515c27ff42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f42b0cffc8fd8c919d386535419cd9fb4a111804d18ec2e3091e76a3408c1bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44a69bf0ffe407adc267345ccf3f83e8eba173bbd2db7888bbdf3c7cb6b6f2df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d9916751d42725b4f0cb3c21771fa1b413151a41b463bd2fcf8c2f2b2065f7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74c6a068b78bb443df0e518c13337b6256caeb5c9dbe9a72cc3c6b8972b93210`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bddbe36f1990f43efc63e924e9c9e849b5553a2f37f86b28032d6669ed877354`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d190d6876ec24556674f6bbe80f6da51a0069a39be4db02882f0c9e85336fab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73eaccfd3784b2b7273f88d7002945f6c5d5d74b69fa6a48366db23078d6f657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac4c7ac147fa3fe8657c004ad24b6cd87d2aa8cba70fe8330aaa9994d351ce73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a85827b72a117f4f3967294ab3c7c23f0dd953b0eadd55b38a949126f70dfbef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8b7ea04eb479c4de30fca2e52c1cb795c6705759a995aaffdf244ff0129780d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e3f68086d1e7c996d361cd92654462a53984d252dcc6580388bade06c5c35a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d00dfa870c7f6c298ab2f2afbfa47c023b16325faddf566e1cd8211e8d4b5c54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4936ee023e5d725c37bb5e92fd18b859af44e090a6fd566a0c92e19c2e77513`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1983cc2dc6b8d64fec4b4d8e02961744059db01189c0f78fe88c60f94c83f8b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b28a9a871006d0b8de2ae03f6e573f26cc16cae92a2f6dc9254b77dfe39a6b2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10a7fb97302c2a3162beffa25646ef4481472aece2f369a9f3fa978d07173c3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9e6bc5c712aec3bd525c6b122d4e11db1424e080b7e7de9b8ff9d0951aa390e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c678f80f3e1654da644a69bd3bf1812fb307eb71d816f184e82c8b5e96e4296`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5170b2e1dd0cf7b8378c7614ddba8cade9f817b8ae683ce6f20d393da842ad81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae7aec5f3e68a2947eb3c4d4e1754cc562ae541add881995701b6c221a2a767b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3bfd8ef5c8bc7f427d80568e0cda05a61f1be239ac4aed8cb028d109b5e5a9e1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `544108ec50baa5f658b6083a179b01670ed35f49850376539e9b58970b2fcaae`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b0158950c3d53647a157bdd655329e3de42af2057afef0fb98cd682b0bfe120`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `125c3237ca65ecc3fa06f69911ab9aaeb2e042430e9059b925f13842d6bd85d3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17cced1cbd434a2ae7d2643d79d73dfe28e091b3503f3575ee1b319fea313d6d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a06b7ada5af337628271e01d14172fd582f74181492f131ded095455843ad12b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e2eaced06eddfe8c3ba52a2e6eac02575134919eb80562a09fbd9db8ba8f1897`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `856042ae3c0a9cee024837955c68df6b3b5edaf0b9f4bb93c61893bd27720d06`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9125a7a690f94b68375b0b59128df1c7c0c4e00cb503073f09afc2a8abc7659`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70ff9d98b860db9c6c4448a847982e3d13e1c14b14a475e9530251d263f5b5df`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f46f5a6e3d3741b4ccbd2d8553018eda59a2aed8ec67d0c515811a67ba078ca2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `014c897ca967d74e1a2c0d59227eab7427ea10ab020d72a977f36287e5dac7b1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a05bcfcc19c2bb386e3ad3b11724d6b933b042605c28cec87144fb5b0cd1245`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce8ba331ab17553eae594f0965716cc4119cc7a636229c57979820dc7e83a15f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `941352f1c6f6a951ca3aa40298c5225d8d5f949d214c1d29388011deafef654e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8123cf3a2558dd40b3f82e0db2c94697de5eec362bccf2ed2e98f7a3f07a49df`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69cb09ccf6c71c27793385ed376a9ca612f6eabb786499d28f3124740e7288d4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4fd3e54bc59071441e136171ce53751219b44bd4596f3e7a0fa486729fb54a84`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e1e254ae7f2ac43e93ce9db0225f8e484866a0663075820582019fae78436635`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1105bbddea15522015ba86189f0d1718066ae27bc0a3fa04617caa4d30477659`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c55677636516e6e6db9dd7dd579d067debed806c112dba438c5fd9bdbeea813c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f1cc943d0fdbdc9cda681a8d295d0c6831366981667a74aae950f8ef23358f8a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b97c96b181bccdf133693db09af828d4a5c06d0365945b8056164252cf1bb0e9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0356732a5bf9e3bdd87688adaf58f8f2887f43ce283d07f758a55365525b417e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `18d118f2decbf61fbbbc37880ceaa52e30bc17095ed6cb07a4a363e04560c77f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d424e4b9e90c33bef5d5b16cf32317a5e4fce84383dd8e880e8a2c90f11691d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6abcd9438586c5288da7d3fbf99d7f339d02a3d9d3ba226038f3ce5eb2d305f9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `86881d034f50d713fa97ec353ba6dc5bd856b01bb635fcc8cb997214ebe65664`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b37c05de03e2fd623d11cbc0d2138cb4addfd084d1ba2bc421e66b58f4e01c46`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a57478c729b34b16d2fb9cd1631425208ab871070f8fa24c271a12d074d522d2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fec92524cf7bf3112c7066a339f09c3dbf63ec49a4594c18390b9ca110b29466`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8efc8cc47e631453b8032ce48a6dad75333d3ed3b8e1904224e8bc2d346cab1`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ad1ffd8c42080051a95d2584acbf42c4fcae7d5a092b68f8d497491886f61fd6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bdd7e486f197c587d7e5f3ef4763ef90ffb6442856b0303b1394dbdb1c7b8891`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92b08be32fb2c82e65231641efb4bb62a12f27f1bb38eda670c0d7127f0299fb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0785995037c256cf5378d960e69f6904072928cfff735436ecf2d8967335a5c2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3e27993bb1a52e664898bcbd66371f0200337827f0f9d31434d8b4f75c916490`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15de0334232bc3da956163e18987ba9e347ea067525afe8caaadf637ca0700b4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb0c4d15af58eab8e383917c66e736ee5f13e187d0cf196bdf4170901fcad18e`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd96e1b25e24a3629743061b026c5d22172c89445abab6fddc716dd352d10224`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7cf8e6db9557f5443a3f94e3581012055f6ea353ce5a0cdec9d15aa483a5fb88`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e3b02702bc5e79f7153a606648f6bef30683cac86e03a76ffcdbd764518caf94`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ccd4a00b83a5ae9c961e3ec2965a5bdbcfcfdb692b99db933518060f27e66abd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `256c9e86d0001f0c6dcf1a93f0b6c373b32f027123a9f2c066141f2cbd4a22e4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d9a8b4dbd60770ee821fef06bc590354c458148d25d2966e7d8d64552c93094`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a254d19b22cf2cc7a648fa7a35bdffbb362ad2d99c15747ca7137bb34b43b157`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b970eb8309bb65489369d02b7cb57aed3268572fa7b8752df7e1bc8a2f6d2ab`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf073a669fc71a2f609ea814fee5d2458cc0c5491ffed3601b055485f98e15e2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f323386283fd3fdbf6e7b6d51854c81b0eb2f55094c70ffbe020ff2903c45589`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e15f993bef7d89664a5a61c22b729cc1f6ea38c0771ab5216194e92e3cf9291b`.

The pinned helper returns an existing YCbCr value directly. For another Color it calls RGBA once, discards alpha, shifts the RGB words right by eight, and passes the truncated bytes to RGBToYCbCr. The Lean cases preserve that branch order and prove that extraction equals division by 256 followed by truncation to a byte. The model records panic and call count. The Go fixture checks callback panic identity as well as the runtime panic on a nil Color. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/ycbcr.go#L228-L238) · [Lean model](../../../../lean/GoLean/Image/Color/YCbCrModel.lean)

Go and Lean agreed with the arithmetic oracle on 1,282 boundaries and 60,000 sampled cases on Go 1.27.0, darwin/arm64, using seeds 17, 2718 and 65537. The differential invokes the actual private helper using a same-package test overlay. [Go comparison](../../../../difftest/image/color/ycbcr-model/check.go)

The independent control invokes the exported adapter bound to the same helper. It checks YCbCr passthrough, one callback for each of three alpha values with the same RGB output, callback panic identity and a nil Color panic. Go passed all six cases. Reading the low byte or clamping the RGB words at 65,535 before conversion each failed all three RGB fixtures. Run `go run coverage/packages/image/color/controls/YCbCrModel/main.go`. [Reviewer control](controls/YCbCrModel/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
