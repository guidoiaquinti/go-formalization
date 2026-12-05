# Independent review of `sort.StringSlice.Swap`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The indexed tuple assignment is checked for both write effects and invalid-index panic before mutation. The probe preserves the source element representation.

Evidence SHA-256: `537c6e3cfa92e70767ed35ed0e2eaa934edd39f0e6cb6e4b0f2aad18aab392de`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/StringSliceSwap.lean) · [Comparison](../../../difftest/sort/stringsliceswap/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `51fc47c09bc0ddc4ca3eb163e3ee1a2cda2ec100c937e685da0a5bc748d53412`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0d9e8b70724868a33cc1a6ed3bba56004617266e09ab78171a8aec8b50c88f76`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `463a3f89343c2853be8fcb03ba25a05a1797fc259b5722f4dc6752bc128d0f6e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6e70655053d5fdf1de87f282e27a59d6212454b0147ede856315b04e6ed1b79d`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5534ceebbe79980d99fa9db0a3733dbe08ffdf1b2972e894b17b341ed63dbc6c`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8c89af8fe56faea5c184bea375658907bedcc863689041a24f7415f3a059f756`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d405b26f77e282e860700c5642be51c71fba580c4b23a65f7e036d1968c7c100`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a6812f30fea02b6f57d269504c788a598c329cf37548241552099238f37c1200`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `12881c4e50261e089c1df9832d1b195dd456cf8d325563ad805bcae679031fe3`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `e1e9e219aa6d8c17819ecd53e6a14a67ca7323f3f2038e14a88da1c0bf4341d1`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `9cf071a013a650f8c95180c6c5e909dcc8ac6da39b420e12277b97a98cad7fd8`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `5f082b660f21bff2ce16ae168ac865c81112a1212167ef76254f4246fda9460d`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `8df68882702bc11f1c2b4f04ca73cace787ab9350db464c362626f7fd574e458`.

The tuple assignment reads both indexed elements before either write. The control rejected a partial write before validating both indices.

Pinned Go 1.27.0 and Lean agreed for 11 boundary cases and 60,000 samples across seeds 17, 2718 and 65537 on darwin/arm64. The registered control passed.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70bbb9cb49d46e0ac702f28493b21cfef307d30a8f75048673b2ded7c6a5fa68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e827f2d3fcde6832f40675fb43de272107f03f2c80c8a4215ad88d913e8cbade`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `525a43d1850f7611e21aea89e8d82bc075e0646410a2fecbfcd3b6a364ed0129`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1c0d1c405531978564a5fb68574e6e7386e233558d3f665d4c8e38a2ef28684`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c0a0a653911a64ea49b7f0e1530c9a4471467196aef6cea0bd91fab1cdb72c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b42c7aaf40473b995b0737c2e2a2930669f56e239aefceaf01ff575a919fb6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc902afd6e21e77e7cb266d76c76059fbf352b3308cc7f3fd694aa3a66be562f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87d2e99a213b682af17847ab79b867952f233e7bc4408174d2169637e0999d3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37ddcbc22e69ed99c4a75385932257efcb36eab503d6c85989dae53a459606bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7e01275b7723bf02330f8ec5746e774b6493e0cfbf5a806d75531f13b1ff126`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fb82a495f7aa243a932c516ce55c2177d48df27d4ac750c02718c8d9967cc62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ff771c4e8fc8896d9fafd852bc3724f4905feddccaadd2847e432312303ea15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bb96c91ca8f086e564954a0ec134bb961acc98e047c2e3bb00a0cc65dc2c48f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `232eff4fbcca6725693c02fd372a48e0f21adc2c7a84916f5a08e7f7c58bf316`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6176d40cfd45d961400a086bc89d6671c8406db2664571e6f814d4359302192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `952c2ef7638cdd18211a012faac77b5363302932dcf23e3965c1753fa929c6d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d26475fe9ed939cde2daeb73b037bb42951bae808b429bfcaa72e68429c1df8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3517820e05a0d20c593b558d073247a28daf1f16f6e786de9b2cc62ce6ad2f75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22dfb91b5b11c52b4f2ed01f263433f088873011ba6714f862227252e62ab9c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `704fe9bb58de7eec43f3055e05169956679956fa0b8399c9ed2fe77733f9f96e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b433a499171f5ffdf040cff2bc9266781e2c1c71b1ad5201e0be8d2c8da688d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c48cdb941f225f4e9f7da80758646292178c1a98b451a037860559ba713279b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1a59830f03adccbc9e503386ba6ebef7d7fcb815e7726cadbc960caaef59b49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5023f1d4350da1d027df513506191ec7cbc2ffdc7fd573c5e6a8ad858d27cea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22058a9784161ee8c3dc6ef83712e26bc40e0cba32ac7e6b4e7cef9f03046a25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `630e076ea528eaa1ecd38ba33dad1e3f5f138a9b23da11ad19f06e00c6396e5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d314a4f5d5f5fa2c2f5d7a35b52dfceb49d5b513536ddccf09105d5778a05852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca6f79c39b46f693de8544772c6d4a863559dbdcf3011429abad059ca1ccac44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba4ccfce03d147d41cba42059a292ea2a3d00acc2fb4d2b29d0e9e1651563618`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8262da820246c7bd119b9e500fb7c39f0074a7d10a21258007aaf5f8c250f893`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aa087e576cd4b0138a1b917015129ff1c747ee50f20979824637bdc70f35d7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e7bfdf2ac675cfa001d2ab0ae5d9e5d2311bdc793efa1b29c6a91fbde9e2eda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `847bb324decda780861b1e29aa04764cbc8722c013d3f5893d361e7589533dc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `472c4b394d8558c3b4d44c9d349f05d5ef6e23af2498a460b478857c9a25056d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a13387ae574fd9c23a6da06d291f1947561edd65332e2c22384d527d1f7b5da8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc3dd78a5f1e77cc1daa1bae5430bb9ed8e7f96c4cae80b703a119f2f359a911`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ac32e190ba988712ab6b390a79f2ee507ddd4ebe328431097df6b7cf77ef94d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7679ad8ff1261e2c1c73bc0d78db03101397d25389e5fc35dc574736c55f85fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13ada55723f3e531ae7de6ce9a5102d71ec21d09a9c86dab3cbc418ef0dc8a53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `025d3e32692415370c7ac944f28e84092f17ac4e22ff97ac16a55cda9dbb7246`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `460c9aa09bab5219c4351071f67cc18a9dca99afb5d44f35a550c8fb35e1774c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b4a4e9dd532cfb09674904743f0a9657db4aca89301441a5847c289eb7eedcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd0fef2af53b0bc3ea26d0e5b5b8d317e71f6c96b97a94ac1bcad5a1f86f3cc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb1316be008f24f5ab889c9091abcad9ae84a4d47166e98978f95c56eabc2877`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e1727dd5c3a16cdaebb64f3e6753abca49e3b9d60729763e20479910dffaf1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76f75685b9cf1b9f247e9baa6c4e38d4e5d6e99dd10002f2dc64c222fc014fcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29bb8ccec061b7f96ecad8fdab95f69af61a313f3beb8160b64fc9b970c20fd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c56846b299ee66c9c583eecd2a716be9cf7f07d2b52b68a09e18fb493cf2d11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbfa74dac423e15911c445b8f4e69cdf2678418c6f5af66131689d19acc4475d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `889bcb8f91974d4f820cf58053822f773973c0fa7c0abd2560059a795eec4135`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32e6798eb7346d1ff6726b8dbea7fca95c48a75e31745e5c044dec8d34f1d0eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a6362446b0e308648011122659ab85c9039ddd7e46a612c70833082136c49e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ba7b50a311360d866aeb5648d082a3b0827fd8794601ff890e9ef32ad69249e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed7cca2f68a8fa1cdb8f1796119f302e1e769c15697ff013c26103e554cd2c64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16f04da3cf3f0441ce4c2f76c9adc1ffb0fab892e2208a7087692e03c707fff9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41eaa73910ce896d8c7ff40e0833e46c773ff582ce838a4a22fe3096ad7b07f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62003835d50a6dbac3fe8c74e4a99d09ef9162fbf477bc5c0344fabda5027a6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22c933044a8056026156df100611632bfe9205f6141988a90d3258daf4d80a9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a38dc0a454c40656164d369faf37099bedd6a1e83edf1b89a4a2a53a3ddd5447`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e035f5187c1a4bd6536f33da83be04b25cfcb7d413f607bd91e7617042331a88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99fba04b5372c9f42d3f65d7986a80d8f41c8e2fa0958761ce9e4290e1df2ff8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97e489d0d46c589ee0f73a6b4caa8dd6c524218409dab3244aad4b7b8b993d6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab82d51957dd6d7072bc3818783352b0213f1836b56b51840f4048ab31de2704`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e367e48f97bb32463976c1574511bbd5c69174ef1cddd9778bece86a3e45811f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fbc7e8ffc7753cbeecc7138be5a70d173fab033d311aa10d708f514261d6f2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `730a37504cb057153a6f25121dee31812e5f92ca7126f2c21002e2cb3301f8cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `953c2d526263c312731c1cc2e50de878fbe6bdf617cae2e7e16cce5bce99c436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7c65938c4d99fa460f1607622a277606a247a5279b4b143750ac6a2394b2fd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51d88c98028ef4751c4391fd3fef47cff77fd151d02d532278813f32eff9721b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71598f4171c87878948f64d7a770fb840188e43e780fdd00b430ba069b262800`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8f4c5610386fb1c4a2ba16d869bfc5bc8991cc95279dbfa0769555409135f0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01919f077c8512c9db2ab44fc661c0d38299d9844688c7fd04b66137cfbaabcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f74629aa2618e0dc2efbef8d059c554c0619867c56cab2e0b869a3fe768672bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcc9969698484b7a684baa8dd5125b51aaa49ac03c2a376d833d901d00913c54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cdb5cbcc0ab068cfeec9288b6e396d3ae4b73e2ce03be45b488df1b90c696b3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `616ca55fdb2f2ab8f174692f606405ffd8b8668adb06b0f5545523ba8fe5a9e8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c2c0b553e1e4bbe87d25b7d525c0428e819c7831cdb23f5f30fb5de7bad82a76`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aeafa6788e1c33e4048418280c55a69372f8c2aecff07581e82c4f9b5c4dccf0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `56ead47a49416cca929de886636ea86ccf5a148ba3ae2d80aefab12ed5257853`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1b3862f4126202d44ba5eb027486f2755650dc500353c29006c37c24e960a0d2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `856928ae748d45cf9c2a85a9879932748c963570a4257c9213839d7c604b0173`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0820b02adac5354a57a9b9143169ec4a1f8536b300701257ed20a82d5e3ddab9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46c00ef96350f666c4a6f5e4c9f0e339549d2cd316387776055f108e41d83861`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9472e32a846546b6c38fff9eb99a151d3966ae8c97cf371c1d8bb09ccf86de23`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `403c57311fbd9edcd661b3f198e4844d051585e614b63c086e66578b7e329fa5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0beb033050a31f9a9794c675161dfe89aa5fbd24da8a451b1efbba12a4cd6f68`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `059d89ed32d8f41aec2b2db9d911bd9a52e1b5a4d83fb1ad2411c2ee7eeaaa3d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62922b01bc0084e4655288c098f7f171635071542ab7e1a7a3300f74a2287f6d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `da7bd7306267fabb2a216921f0fb71762eb4f87716d63345c04f66d491ca6ffb`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ada80716cd72135d2adddda63c78dfb8d90697ed2220b95f4a62b09962f10026`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d6796acaa0e1e66a1cd1525273791f714e9ee222c0d83fb6325b5729693a060`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3bc0e1c14250f545eae55edd6bd767766f456a22d7237c5d7c120ea441ef1e1d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d93cb313be4a3927a9dd7ca4ad21a06163f0ac8520794eba00ceea2d25df658c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cbedc4285d53bcd8fca557f90f8d1868d33fedf17f9ade6eb957f1659d03592b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `85eb49ac1bde487036ce1b33e0d2e8ade592b0c9b6db7dad25af866861449f00`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce6f7c1c51a49a6c55ff382703c1d2b06d40811b42f1a306b81cbd1318198164`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d71e13d5f205401fbaa44e42ec7f24e2b49c729148135e4cf217ff49007eccf`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `989d09c930ee3b2ac570590e5328a36ef021b53306225e65f972aee1553dc340`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d1796d116e0689c9fb6dd4b7f376be6092747bf1f86da59b27dfb9b0cc2d15f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a88715f3bd1cc401b65768ee7d4f2afa680bf8f38776e925df3a64221c4e5f26`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ac66476f7659d5382a30d7580bf9c54b075e4db8c173c3fbdc6834bfbae066e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4874e3724da9d202d84af8ad3834b312cfb1fc3e04464989979c72cf08b4921e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5bd3c4c62ef84ba6e55dd38e34f4cd5abead39186ff3edd16cf4729e8aa45d1c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1dbdb33e62fe5790e1914ba1f4c81940d70eff4a151c605d7c631a9f715b546a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48e4ce84e09e8a17a696b208bb1297f1e9a0ef000671f1d567f2abab7d2d095d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e6e0ad2435d944789c7cd010fce61cff0a94b713a5b3c40ff6c79729148b916`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5712d41892252e18a8261700956948470298476740e3ee5b5114712c5c16a90b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `734b5c2b1d561adb72383559bee295f9f328fd6270f5b8d9a950748d74d9ef85`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d957899bd98bc5841109f4b9c420d5fe357d99ab08ac712f7674389d6e9cf3a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `80931aae86e35ffd15db28acf73e7c79ed6884e40b45a82099b2f9cf1b9115ce`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a4e0c8d076fcb33b79c6ac8cac42ca3e40d9ecfe18a226bad2c1cff51346a71`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `366d19bef3e168cd3226299a06ef6784b1962c84e7bd67a5ba301bc0db4ccf59`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b1a7ff99331ab51eb7e2c0c88c8fb05506818007785171b0d0cdea81254c052`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `401e8f964d704055b96d395e529575c56303aa779aab3e766288778e4d2b04e3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f1703dd646efe6d1afd6fba7cbe2e6a30a4f272b496caaed546d0c0b4b9c5da`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `023670dae246223c43e6c4840b7e2ddd10dcd9ce028a3dd9a618d2c2621b503c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b5ac7e06a19ebdf5cb425a72869d48fa16d723171bbdd80c65833f9e4a177c7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c17c8d9e903387ae058c649e3d0687328333749022f684183df43d5cd2551830`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `91326258143a0ffeaf695a61c5f1be474b7118a425e4348b3fca5dafb12a41f8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ab3adbd181cd006d6901fddc74566e7fb03afb5bed7fb76e0de0e98bc4a6d3c0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9445c8a270afaf5cef7bd051c8960f2ded9fe7813bc5cef4dbbc0071360345ff`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1753932c42c69406244234e3d1f0a08f0a44d35e4b3271268ae8bdee28a84542`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e848e37ed9770ac2817c59dbc95bdbf899b60cc169549e2b8805b4feb1a09756`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e666092f2d47610eebbdbf5c98e847038a07023b8625e26e4332c439f269496`.

The pinned simultaneous assignment exchanges the indexed strings. The Lean theorems characterize the checked indices, length and every output element, including equal indices. The driver compares the original bytes of all visible strings after success or a recovered bounds panic. A panic on either index leaves the visible slice unchanged. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/sort.go#L155-L160) · [Lean model](../../../lean/GoLean/Sort/StringSliceSwap.lean) · [Differential comparison](../../../difftest/sort/stringsliceswap/check.go)

Go 1.27.0 and Lean agreed on 11 boundary cases and 60,000 samples on darwin/arm64, with 20,000 each from seeds 17, 2718 and 65537. Go passed four independent fixtures. Implementing only the first write failed two. Clearing the first destination before validating the second index changed the slice on an input that should leave both elements intact. [Reviewer control](controls/StringSlice/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/StringSlice/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 11 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/StringSliceSwap.lean) · [Comparison](../../../difftest/sort/stringsliceswap/check.go) · [Control](../../../coverage/packages/sort/controls/StringSlice/main.go)

Previous evidence SHA-256 `65869cf54581b86e6be962ff61f5d137e1b1f0b9526e038d9420eb165de9e222`.

Previous evidence digest `445cac1160771d10c351833090bbfdcbb49113e8ddd66cec2e1059a1031af4fe`.
