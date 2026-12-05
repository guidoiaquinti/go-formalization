# Independent review of `image/color.RGBToCMYK`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The controls distinguish source integer truncation from rounding and direct byte scaling.

Evidence SHA-256: `dcdf2f8148a4ecbeabe09817df1080059b30be369bd1ec3d347ce4294a0efbb1`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `ca19feb9e140581b655166b7b43181723a71ff60d03364a2a86af3e6c1171f65`.


## Current independent review

The theorem splits zero maximum from the general case and proves the scaled channel deficits with truncating division. The domain covers every feasible channel and maximum pair in each position. The control checks RGB (7, 5, 1), where magenta is 72 and rounding the deficit instead gives 73.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 98,688 boundary rows and 20,000 each from seeds 17, 2718, and 65537. The registered comparison and reviewer control both passed. [Model](../../../../lean/GoLean/Image/Color/RGBToCMYK.lean) · [Comparison](../../../../difftest/image/color/rgb-to-cmyk/check.go) · [Reviewer control](controls/InkConversions/main.go)


## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected altering the black input case.

[Model](../../../../lean/GoLean/Image/Color/RGBToCMYK.lean) · [Comparison](../../../../difftest/image/color/rgb-to-cmyk/check.go)

Previous evidence digest `b6e777897c6bee7dbde6340c13150628f9def9af9e8f1a9a25e23e67a498e9ef`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d3c76a0d51d7414e0bf2b9579b847a9f79b0f173d87aa853f459948d3a3dc230`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d5d800f20e94fbede765d115f9504aad4080486f945bc8cd312aff9299f789de`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `909ab44e613518677612d67209887217e7b3f227aa2e1e9e14f277616b32319d`.

## Independent review, 2026-11-28

Go selects the maximum after widening, branches before dividing at zero, and then uses the exact deficit for each ink and the black complement. Lean proves the quotient fits each output byte. The comparison checks 98,688 boundary tuples and 60,000 samples. The shared ink control rejects changing truncation to rounding.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `dc8b692e3b054d2f1d0ed805fdd155345d72944b84277c41911d1704f3359005`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6332eee98a2b695e8cae4fb76d2275a60d678678a867ea0fe4e592b796514f2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79c8fb4bc44c244590a16f2827d99a04bdce28f6fadde19d093a268104d0a03b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `454c9a25839975d359a226f2b8a782be03a1f86eed198a106859ddae8364e7a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d025041ad0c8e660e3d84a06ed83d8e5305f3db314a9567151e59de75ce1a01c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20e27e75c56d789af607cb782849c2aed44789ff79e963bdd92842076a72a7f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cec2eff25647001365f2d1c8243c97bd96b73e6f486a07a8a7efe83ec24549c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fbd405176c8c274c1d4e66228b09867ff0ce88bda88cf4d6d3c7f94d4ecd2ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `278831344b187c5fc1379fccca6422762e11bf372ca9f9003047ae87636591d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af51ca49462f1e35dd36242bf1779360fa27df4a64c3d02116d3c5a1fa2cb970`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c52c7bab2d2dbd3fe93135138ab95df8cb611babd7b8ed94a04cbb34a4c6bf9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91529df506bff64e7623aaba46bdc89ea3e2f857e7f4f10ede701494f37ca9c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13a5f91c029a179187a329c77292688f051c36f83cc15dd5739da078b06cc81b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff57c148ba11ca4121a43a03e972050ff6d10f4f7fad477f83c3fc6c09bcf5ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f51c352b0511310e6a4dcafecff8defafb5f106a8853b4cc67cb37203e25545b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cfb4771ae9deecd5de6da7b74bf72d1b844f6885c3d84af85cd28b1291a8f15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef57ee20704982628cabf34054262ec4bc5752823994a14e6b8eab15c2ca7aaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `992712cf859bc6b1baeaab7a6cc837f261d5bc8327ca2b814937103c9818e64c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b78bc9d3d4c284e7ed94a52418e46a2d5bc82460ef8c725a95670b7344c9c71d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93dcea07970ce6505b1533c9b53f733620fadb99424ff53fec9ed589ee6e35f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `030bf9b1e9d609d1c7f12d227e7cbd2900c7128316a6dd665b2a14800c20a107`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1b766dd3603a11f93f312637e7631803b6a114da8df522ff9f033f687f423c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02bb750cf92c7e9575afe40e463590ef374b8474ed046eebddfb836a6166235e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99c69f23e3f72e2d6c66c5c1a484aa55bd250cc6ef1ff7cb3fe6f1040faa6613`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02ad0348fd5508943f21e228b009ae9f494586db09489c12998f721549e82e29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7724c4188ea3d6bbb61a6c39b388f5b5c2fd775930da78a155df7acb05dcce3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9af56df5490c89343ccbf4f01d5fab7a702477ecf89891608a21a7c9361fa62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b09079f86f9b84036bb6e78f9db77f869031127fd4a03a4890ce3cb9427a698`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa619c6800251a09248abd38aacc066beda7af00b89119ddfe61c61413f1dd6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b90e9e876d1c88738d6a2fc381d880f2fb8c17043f0b0fc146e14370889a519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccfb1cd0a3ccec5c296f2bb959706dc9962b56a0f813cfc7fa9957c0eb24be87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67ccc775fc8a37cfcec099ffa4469bbd44961593e80f3b4476b5c5fd46aa7c5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3797b05b401374478ed17bd27d01a5bd02bd05a3185fb3bf01201522c2f5321a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41ed5b6d676c2b08e01907fb982500d4615187081d117c2a0aa220df12b014bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3242863ddbaedf0903f095b8cee95f79c8011eaeba34c1fd59638a0edd8bfe3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37df900b3f11bab6577493f044fac3882ad14a9db60512724cf91a102f90b051`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6be5ec95082f164a624ebe81c2ca13127aba4c5c0a0f77789e3661dfabc9c8ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3effd3fee4e8daf4abcf16760d89fb3129a45bd28b9fa12a3d4f467bb46311ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7b764e8ae4418d4549408e3f7bb7cf8f5ab97d7d3fab1329010669620fab95c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `744f7edd88e361899991f3095ca37c29e1e7b0def164c943dbdb2771767fd67b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a90c255262a3e62383bffe8b098b8a7de78c507c75ac1598a8053937c19ea4ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44d0ef40277097eac256b51148913baee3cd85f87404c535bc467dbafc2c1e2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `278cf081ff7e462c1fddd3b6ac79465060e74edebfd119ef3737df926d2b975f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `472c280a25301fd2b9010a5c6268d3a20549da4de4fe593a13598b3f3f8fdb71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de1deb3c08af960505e5782a1194d3d4ff28dc39cba3672e93c2385e2c6c14d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a480be91f210567e2e4b07f81ee7905c9f1131f2eb71638e6e07cc45abdb8bbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ac44cbd034a856895cbd2e4e664fe6bf57d0fda83f7b6afda147dd4329f140d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a79938312b4d0b893c675b0d5a44f2fe93ff7db9bb89b7acff7c5fcbea6648c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d3f951f5e9e80f5b11504327ef825e27b3e6f8573abf92d35dd0e319d0ed28d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdf9354707e51c7adde80b994818131e377a47117badad4cbd8db3dd7c7f0780`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3f35aaad2d18e72e69d007ef0bbe4f8a538fe8b076cd32643f5ff1c079e2a35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2a293f31e3a9ee19be026cc6f658d7b995bf78e8c0253f1636e84da34aa127e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29fe438ce6e6f43835b6b0d2f37e63668aaa5866f2d98ad43c26f0ba27b46414`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e56b8147db5fb08092557435e7b24c8ebd6fd32f8028ca00121983a5827a131e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b54ef3ac33e3056673eb700a3a213504065a82830cb374484f6a83b5161ba9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ed53e69821225e194b2608f4911b5b2777af5c69d3cdb9c1f5184ac35393135`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b5e877f9a5bd2e65abb9dbe40c297809d3860490ad7ef54beff4686de8abaf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7935443260b93c6323ddf8150bb2f2a964f3f789c27cbd3ae0f1536e6e8ffc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22047fed5cf47f1c31e37b0fe3045b2833063d0a2f6ac7e3cf74f48f094a9d76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5098ee60e7cce8be57a5499c11c0072eb95cd3d731792df9613e8ac9aeaaf5b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e800fb1a664620d54073b3fc6eda0caa7efc1515daac51505c660381d389a85d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c95e35d08bd85d38c214bc16a2a2b43dc23cadc29289596dda6535034bd29f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ed048c3c452c5b6946bbab82f489341a0b746aa7726c276c55c0cf4671f990a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `296af58d91c71d421838ad1832f7e53e0fffe03e932a63a5d0cc94b217590c44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `771134b01bb682396484809032684ce45eb21855b766ea882b7b5a38eb215515`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `927b0bda479c439974fc6d4c32392723f2a9adab90e23d286c29a05526bee856`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad5a264f401af756fd657f5fa9e6e999ff8ac1d139679d83a361472d4e52c67f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc7c51df10e4f59f851747706e75603ce8ba9069358de40c62567a1b90d5b35d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f935ee82f15f65da630b5333e0eac8a63d9192a9f0a5ee5d0a20451fbc7c11eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d76f4c900b2c07c08044873aa36a5bd8ad625d888819ea01d7771a3621ef4c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c669d23db96aba849a5190bcba8c993976f1e61935e1e500d8f4cac18b9943e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e037c7a5284f2bd382d907a2e55c684c69f52df71ed5cf4422d85dfe54ab5db6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d591a9906314b51b2b278ddf15b789750f0a1a718b86b30ebf2de2db72b0e35c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `417644a3fb12bb9dc652e895ae3f5859cbeb6d9441ae1891925ab81c27e46677`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f85571ee92dcf6f9a3863d7d7756fd854d109872f58e0e1a83d1fdd18503287`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ba6737eae4f095d4dc55015197be71c9943bb5df140331ccebc7d83a44439a5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6c06ef29168bde506ef933dd80298c885febe32caeddef8f4f2f7f8920a590b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4bd32ea225ca695aca62a5b1cebf351da3dba6f7528d0c651ad9492510c3339f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4b7bb6813df8e9c20ab87aa02b56d7ee3a510feb8d4dbfc87bd4a11029477e2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `de2e62eaea18cd4bd2af1207b5e6a7c2e882c1e22fca16f8679320c74095e991`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1fa911f90942e82bc705fdbdfd012c77e3ffef30342a61a6d398ec48afb80923`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5160dca3557520e60b30a2426e992a954097cf15223b40b0970590eb17e73c96`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f31ccc88195ac84a6807524bdb2353323f948e2c2fcf2202ad20c7e1d30086d5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50452ddfe0a466a5ee214c94375645ec7d72b9f8e30816fe1ce79e11db8dcfcc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02f038d194d4eb6a5710b7c22fffb25706a2567adbb89266cf83321f45795641`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e4f86a15f313f1ffae908b046af1442e86a68242c6a7f7a986d7549175f554b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47082aab221edd64960613a177327cf9f33cc018b402d3e6ff35a7788ad8bb04`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `212cdcfa7e6a459c8e2f22470444475779bcbb6fec7c0376c33d006b7baede3d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f9ceb84166a08e387732cd1444cd8d35edd4c6d0460aa166a14e92358ad24d6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f07c6f3a8822609745c6ee6f2efaa00d3324528f682d527d9d5f6893cbee1ea7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6d65b40d1a0fdb9c9758981ffe4b5bbe6c2d4a6ebe44fc17909d50f6ad8aaf7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `277ce57352cbec77f237316a3701947395c888c1d5acf372dfbac1925ae62dff`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6f93921f1084ed9b3bee16b49a3b18dd85bb6b40b4e3e3f28c8eaa2c51ae05d2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a88caf8d90b783dcda0c03df722b5eb8ad0d6ae9fd0db9e6d2d20cf7797bd3be`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c50002451e65281f190dd271008d37ee161068ee32263e23f566efecf522716`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37d925d53de1719a5657371ee5996476c29defba369938e6bfab1f53b88dd5b6`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f25ee191b442e44b02fad05af47a3fa57b0e38cc4ec31b002d74d033e1f9f3d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b59c2868c0724a2379a7941d5af983deb38e5926cda97ba201eee9a0981aebc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `20fe163cd9657021359648ec887b48a4ec835982e7cdab3f8aa74f850f095716`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `238718e30e402249ec2ba78ac7d59491235697fc7073d4a200b4176579efe2a9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a6688a0ed36161f20d9da8510ac99ec1ea70eeec2e8cb3e65fd2b90e79c0e0e3`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `22c29269117a8c3a16d11dc5036a9cda0f06023e8fbbed199eb971838c478030`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f78dfeddecb68229ca4e38cb338c101b26deef8f46b1dfce64b41c12eb069f2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6b428cafc49de6ebb8dc27faa0168eded3c9e0032250730c75a7a059af685626`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `416a4739ee4b648b23d7994ba11e62f3459cf742b5797ced4293d116f571308f`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cfb5d3aad058b6895a721718173ec6143e12196defa3b62feefba0cd1bfe2365`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a9e9dd6934a769c7bb9e70e6dcab85907d3ef62f313181c0365679b4c9659b2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc2f7d45447449558a4fa4ec927f04b53564ac7045e43ae90300eaa2a7708bd0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3773a97d4846b8bffbf22ae2155cfb1013e44d9400a3b495913dcd0efa7237d0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d48f98a053496480fe3fd2b3bf70b58855726b204e7d2b238566a31ca2b1681`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `034ca0cfc67f63b21cc161c80751c9ed6e6e63fd3df13e2487f333b165162e23`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4770c71e07551993eac86ae503b985bd29fd97a43295282eadc823753f7fd6fc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c1bc083a6bae920cf3f23c80f03414226b0260f517b07f8731a741d0ea76581c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0d36f796781d8004e1731387070befdb29f4409773302a2da933bc498fe33b94`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `35a1f4739266dc07ae2a07dbf07a205fbdf1c3eea8e1e813c90d08a7ac40227d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f74b04eb5bf765ea8b24130ea5b34a3ada5328342a97b80d1a8ad1a8c3ed784d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa25411d9f83a684ab9db6d849928067c687af9556859777eb399c330724cb61`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `59ef78ef6600b5b4340cde5975eaef762b315ecb505af1e0cd87947800aecbe9`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb50d2da02c48e0644e238ef32398dbf3145ae8ed2be0292aa2d74210fccded8`.

The pinned function finds the largest RGB channel, returns full black ink for a zero maximum, and otherwise computes the three scaled deficits and the complement of the maximum. The Lean theorem proves this formula over every byte triple and accounts for the final narrowing. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/ycbcr.go#L314-L333) · [Lean model](../../../../lean/GoLean/Image/Color/RGBToCMYK.lean)

Go 1.27.0 and Lean agreed on 98,688 representative tuples spanning channel–maximum pairs and 60,000 sampled triples on darwin/arm64. Samples used seeds 17, 2718, and 65537. The comparison uses the complementary ceiling formula to check the three truncated deficits. [Go comparison](../../../../difftest/image/color/rgb-to-cmyk/check.go)

The independent control checks zero RGB and a rounding-sensitive triple. Go returned magenta 72 at RGB (7, 5, 1), and rounding the scaled deficit to nearest would return 73. Run `go run coverage/packages/image/color/controls/InkConversions/main.go`. [Reviewer control](controls/InkConversions/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `0a9400f1c3440d3ba741d89d35cc1b6c9526a200ba485c43ead589cb32321840`.
