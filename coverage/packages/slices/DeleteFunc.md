# Independent review of `slices.DeleteFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/DeleteFunc.lean) · [Comparison](../../../difftest/slices/delete-func/check.go)

Evidence SHA-256: `19b8adb5cda7f68e2f4543b0f05d9461e038dcc63ca7ddbaa3071b7c5aae7105`

## Independent review, 2026-11-28

The source finds the first deletion and then writes surviving later elements in place as it evaluates the predicate. The control rejects buffering all retained elements before committing writes and verifies the prior writes that survive a callback panic. Nine boundaries and 60,000 samples passed. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `1ce47cfda51acc39e30832cae1e8213a45f3c65037f227dd48e504c114c54c85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `710dfe51fa4d3b36c070b0ca0802a6bc12adf101dacf26fec03237659d57359d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c9f95f65243de0fce922d4dbdb55078dd43a1df05df38663aff701d02b2a3d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `185be21bcc64f51a8880ef3005a8dd456201e4c324434f84d0d70cde98f14132`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bde5b7da14ef370f46b571081d7a81377a01c34cf81af04abb0854b2fd78b6ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd76e6ed5c7a3b83431ab251118704cddbd0bfb004b02bde464b82843e5b241b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97bb3a9d3b9a0cf55c0dbd5d70ae43755ab8d1ef71951b388382f13ed93a6c05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50f0c48946a9d64e92676e2c6f0bc6484d760b9e201bacb5f4b9083fbb52e3a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `946c8509f6a4523627df120e1278c9cf5d28591e0bf3780c10666a8c8f2045b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4f13a56059327b00a43459372866f2833fd33178fffade74ff1c76bdc056ec2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2f13ac3c39dd92faabd8df0941c9188d35195a693fa64082b68479ea7fe1070`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c34b93ae93d2ab129962b2d9fbda500a2982c826fea2725d2f8cbc0b9954f271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c145a3f37a55893afab9838e78da8a0b70cb0623d393caa48702b2edfc265b54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f61444d6dea489f3a8de2c7749d37d486b733c7a1fd2ab572fc8f95e118d91f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40790a3852198f8a46d51282b1f9441feceebc3c7b0bd62b8c891179a2ae58ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6e16b9f04b704668fb966700def4bad0fd2540c570243e39539771ee1b9091e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93da0ad08e49cd71225f7e94689bf3db121887c5a2c87717a042b78a40714f0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e00754fc2c429fd07037eed2b787db036db7c6fbeb164ff87f675f145297c1d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cd625d210cb698aabcc1c09e61cfcdd6ed450de4b7b60d4a0f7a263ffb0c098`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcd2c049b629d9f966e549e1da8da3c8549e291b58e925223241271846e8a6e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e108b1d1731a4a7a84a424f60238367d6d98027759c655b4c158905e21aec842`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5188ee826f12a81ccc4b1dd96c6d68a3c2e3e784961afc63852534c65c99b1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62fcae8ef4f01e926e7f04960f0b86f5be1226f4ec0cc269acf6ad0798cc7e88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b194c495e80bbfd0042b346a3f8fe2721839d7502a5011915e2b445ff3a060d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f495970160b4dbc514c786db5e8d1aba63a39a9490f9efa111c717c1d45f988d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `785712770dcf773f123b79cffb96da62c82603a8bf8e4ae57c2571133b609934`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba988e306045d5fa50e71cf2d7bf67c494c09cc46bd4bd05f94f450c7d9fcd38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b59b36f674a5a9b171e6e885022e932a081cb240225e2172469369670f1e24bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd101878ccbff58e24af5805c6a94fcae6296d69012f6fd095118cbe83ccdbbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ca272abe99843e326f315c898a55573adc843c297ae9030625e11e5779dc82b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d07e0966cce6e17d76b14ecdbbf5179a788fff54c183e1645cf695d191dca98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffe105c97d9fd7616ad379d6f4e656e8e5544fff487494019a8419ba37b1b10e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e04c283c41c6a56ae427123a5ae25d1aa2990668f1833451dd33a268dd6edcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `091a9a3faca81ccfb6ef29f38de3cdc0f16e9e8f4571c814b4d76e1ca130815c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e37d2ba2a124a34be59b68495edf37aa8169e1663fa16efb392fbad0ef205501`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33304060ba38680716339120da2480a371fa6d65b47e9a123e42b27e0b107f06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3477c6d6ec9c938d7c777f8ee1b482d0a95cf83ce1d21c3aa478576c466ffa16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08a4d662f9a9565e3910039bf50254b1e841ca5821774d115dc8f73a27559cbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23dca350b70e04f86eeee6af6c0bdf194c5189eb9bfeaf52fbe6719ffde9e36b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18dc3404f881a3047f947ce9a7c763c33613de63ef368d3cef6cd4e58a57dc03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fd976b47fac1e9c6f9ee8657cf68b42b2541366c75a67ab1ce851c4291f8221`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0df0b5326b4a821f67739f9fd935d99ad46d68654662fffed95f370f99fe248`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1f857b70b9abcf7221b64c66fb1956386fc8dcf22fda054718f4a07e58163b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc654c82ac1f5bc0896ee79884029e293df5f591c653bb89cf74299374352423`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5931362c04c9dd2069f223e7be9d3ef8e8c2a4a45912f241396aeae2cd7e7437`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ba09c2689cb4dac55b2b72520be004d90534b2107431f4414a51d791e30e988`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ac9c4e45c775baf7122eed54bf0369c50a6b658db1010d41b08f577affc27df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b99f091a8c9879546b62792f4acd135995ccece0c5511d023894d1e4d52baa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f3a2ae2df08256022bae471e0969a1b3b23ffa50f33def69a6e1cda1314ad3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d54356bc97b3001b349da34683362f444e06b18015b8e4697d3726cbe9d6997`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6af2be01e3ae628e0cf2d99ab7aaa099e05ead746d31500fbe94d82cb62c452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fea492b753c64e2f38314deee2a5a130ea6332828b64a422062606853171696`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9d8baad8b8652da04dbabbffa24d8507795998378651d8681b2825666510436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49226053a698ecd788588264ad02832894c9a8e0a771f89d31be9121b1ef79a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b13a9fd6d1ba560afa5be4c5c5f97c03cc2c1887e5db0fddae502822c12e7e36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc67749df8d8db04df3b72d0d8367cf58f29e504e8de9007913232816a7a3d72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cab1895441db32df239c13ca63144d434e5712de6fe79590ffb179525f51ce9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8109581678875c8a4ed9fc58369d9b722fbcfcc5c99368d4db4c88419b7179b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35a5780a0e88eb7b33cf8dcb0190a87efc6c1db0f5cf0b5c1d035ab0a6b6bada`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1149a4c141b717a58776079f9bc9d09acd999fbe04fde2f52fcb8ba354718cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0027ace9a53aebf1e4bbcf006cbef653567b8838cac640c19d9666f038892c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b034325a9e7f8fa1d329b1aafe5e409e403e04ca99e62fe1df289d6f79f6f3a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f4ac208c5e91db0153570bad8e529a26cf48245d5a4d36b21baa44331878f9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a072ff84b32f3d6be05a30ceb7b89333c5724bfff240693c344754b5c54d28fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1d509630a29d8454fb530c0cef0bfd242c996d4ce8bdbc7fb62fb94915a9f39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d62fff8069addbd9ce97083a2613fadcfa9939b2d9033110ff5afd5f5e3f1560`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `735e034fdaf6953f476a934bd6fb8df2694eb6d73a68cdf46017f638bc53f9bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f1a01e8eefe30423e39e92a47f6d1c69a6ae34e7d89bf573e518e9975f33078`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d124f635c312ca3ae5b7a97713d416dc57c648a136a40898e027c467a8bf86ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d29fba33b1c7098a68fd1a2313a42093755ef5dd98d8ff578f4e16b81be1d44a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2533c1d815f6ed093a27cfbf4ebbca3a5734615b61d57af36e202f25d68a202`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6af0ccb875b955fa941bacf52d3f60b8fe2f24ff9eda9abbf179d9257efe479`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee9eb9bba52232f524872b9aa4341d22028c675ba5be04401ad86ff892ce3e46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fe1f78ffb188eeb17a93416367ea9b99d7affb076817f359446e201d98ae98c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a6f0efc987f931f1f3120a6003aa52ec9777579ba4cdd872989de311511a463`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8fd04b5346a03e69dac896cf2913c888f0400dca267fa73594d8dae624d4a91`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a6da73a5c2e06af582e7eb21761b140ac5cbb1ebedc1d931dbd9e78ee571b37`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89f376fed210e6f6314d662013ba3bb6bcfc82270166de3551c65090ce6c7354`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e116f02f8b8b8392d73d73be83014b31d9f95b4473ff735b06f4c568c0155e80`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f64daa63f3d5122507ef82bfa36edac2febdfe12b2d387c08592935bbd2ef6ec`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0d2615430b3d3de48dd4a58367e544849717097b654d0a7b58ca02a4b5995df8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `63b4ff6ee5e103c3f49159203d55bdd4df94dd5b9c3acf85b763e64fd0b72e58`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b4c629d19ed2110e15d9670252cab0152d6ae763c108caa7455c68346ce7931`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c0c3c40289e17e15a517747ade648da1436f556218b2915405f1ac92560059f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d8935827468342a5da4d7f5d735d39b6132587c14ced5ca8e48d4ab4201c18a4`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0d4edde9914f407cc70bde2db76d02b20f839624f33961c939cfe6fb52ea8463`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49059e3805a848cbbd1d966a8f5d11501e44158e11c19d8b95c4ba42810d1495`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6fd5fcfacdda0aa63eca72957c89a3a7d28faf787a114fdbdd991d749ad008f9`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fca1dc8b5f4713ebf6ed44adeb1d0d9db5cc64bcbd09d40084143c266795cca5`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70e6e93965fdf4ccd7ee4840d708948e45ffeb51cd48fde8e75bbe603a9d53f2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4dfb3ad942b5e5bc099cdd00202cacb59859cda6ed4b9cbabedddd9cfd3c23f8`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `615b9175801be10153a313fe6e8059377a8e52ece0e29402365c294b02f182f3`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8da443c0a03cf0e29940c78c7fdf789e0efbbbb71e964ea562f88e17146867a1`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `42124af0081a31018371b8d1d6cf1294fa782b1b5663b8ef77fb532e40682f7f`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5c58621bc25fa3e920f0270f312c23f6d514a595c867bb875267c07d12efc001`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5f721048367d28f0dbb78199497d4e30f1bf1e3ad795406352cdd1b3897f6ef0`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f95894fdbd0178b480c2c5c3d358820b06c55ed23fdd94440a8a3d7da1096af`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `287b35a8b54feee49fde2698e4a691a31e677fe1e686c63827a1f1ce1eb042ef`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8aa67e22a5ef90e2ca320a9363a7a75aaf26718f2e0552ee069aac7ff9ed55ae`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `388151f2d8e4c18d1c40eb0d92fed022a84f67058022f19b2d6826a368505d86`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b17d496045f0bc035d152cddc84ded01d424f11ae828450d37ba417cf744f22`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d999f1caba1662e1480e00ccb5b83321171be50cb251fb4ed8854aa6cecbdacb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1e05f5386f25b7056a39c4faaa3cdf89ba29e57a435e62df11a00bc1b2d6b764`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `34d34612732fc779edf3b847979cacd53fb867399b10947718feec64c4c7b8aa`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d7bfa0e3d98bc606235940bb2d014565f8a2e7236079e6441c3a5f0a87fd3cc2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8a103cbd83d55edc74f67ebf60f0259e621ba254ce9484355460af6a788896db`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f20ed4c71b0d0bb342a3bbb0a0b4d7759246dac0738ba28af2383c5c568395e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a396931bbf1611a277ce44c209c2ef97f5e70a32903870c774cd59afa2ad63b`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5a0e50daa7786c99ae8703da822c30358d086418bd4d530677357644538a6cbd`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87f43bace309a9b2e756c7b94772c91fdba1e799e93d94339ae5ebc5023a8c2e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2faf8a79b3b8a68ae6e0cefc48162587385346801f3b2d2e66d8b207e1e45028`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d8d27d9dfc3503043d1da5fcbb30241560ca98a28b508ad482a73ddc02afcd2`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2902176b01b5cca6e631e8e828908321501324e58629346ea2521cf3bf57899a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcb3545433a364fa2257c9492a151a3f494fc21268f6306f52850fc0c67c19eb`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `caefa2895c2f19bdbc84fc349b9fba9604454e78d714b82e732a2faf1b8a257a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ec7382f3a440645af1775d2742ed483e7cf1d61fd4498a65a28a6fee42972d67`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7212a3b440b80ebda4e3a496fc25849460cbe9ba0ef1adcb96b57d9d0e57e15e`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a09fe97c45d537a7487e059f6f3c5a738328a9abf08fb86fc127eb6eea59f75a`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f070240ccac4929102d3f80fc335fe08c2ca82de7c51736c6d4d06339d8ca2c`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53238d2152606741a36d27bcb19a37ec67bad8955a89b72cf1aa97ba76861354`.

I independently checked pinned source correspondence and replayed the normalized `slices` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ffef88f8b4c37523f418884a55569c4c605aaad177d9840d8501a91d8e701383`.

I checked Go 1.27.0's `DeleteFunc` and `IndexFunc` in `src/slices/slices.go`. The initial search visits elements in order without writing until one qualifies for removal. The second loop visits each original element after that position and moves retained elements to the next available slot. The destination always precedes the currently visited source, so subsequent calls still receive the original values. On success the clear zeros the tail. A predicate panic skips the clear and leaves completed writes in place. The Lean theorems prove the value sequence and trace for a pure predicate, and the completed-prefix and original-suffix relation for a predicate that panics. The model uses fixed original values and excludes nil callbacks and callbacks mutating the backing array.

I ran `go run difftest/slices/delete-func/check.go` on Go 1.27.0, darwin/arm64. Go and Lean agreed on nine boundaries and 20,000 cases per seed 17, 2718, and 65537. The driver uses named int slices and a predicate that removes even values and can panic on 13. It observes the callback trace, backing cells, guard regions, result nilness and capacity, and panic payload.

I ran `go run coverage/packages/slices/controls/DeleteFunc/main.go`. For a view over [1, 2, 3, 13, 6], the panicking call visits [1, 2, 3, 13] and leaves [1, 3, 3, 13, 6] in the view. It propagates the original panic marker. A buffered-write mutant visits the same elements but leaves the view unchanged. The successful call returns [1, 3, 13] and zeros the remaining two cells.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
