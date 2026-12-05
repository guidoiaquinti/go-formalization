# Independent review of `unicode/utf8.decodeRuneSlow`

**Verdict: FAITHFUL**

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 19 comparisons and 17 controls passed. RuneStart exhausted all byte inputs. The word check compares both Lean widths and executes the eight-byte Go path on this host.

Evidence SHA-256: `e9f6813258c4397c82b7d3dd1cea7e0d97395f4bc2ad05519c7962b02140cb0e`


## Current independent review

The pinned byte-slice and string helpers have equivalent table and payload branches. The theorem relates their results for all modeled bytes and separately recovers ASCII for direct slow calls. All nine private controls passed. Accepting the overlong NUL encoding and dropping the width of the genuine replacement rune each failed one fixture.

The comparison passed 65,802 boundary cases and 20,000 each from seeds 17, 2718, and 65537 on Go 1.27.0 darwin/arm64. The registered control passed in the same scoped run via `make diff TARGET=unicode/utf8 PACKAGE=unicode/utf8 SYMBOL=decodeRuneSlow`. [Model](../../../../lean/GoLean/Unicode/Utf8/DecodeRuneSlow.lean) · [Comparison](../../../../difftest/unicode/utf8/decode-rune-slow/check.go) · [Reviewer control](../../../../difftest/unicode/utf8/decode-rune-slow/review/main.go)

Previous evidence digest `13fefc2b9968875e91cbd94ce8fa33ae2074df0bc0304963597d9b0b60b1f8ba`.


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control rejected its altered behavior. The registered model and evidence continue to support the scoped claim.

[Model](../../../../lean/GoLean/Unicode/Utf8/DecodeRuneSlow.lean) · [Comparison](../../../../difftest/unicode/utf8/decode-rune-slow/check.go)

Previous evidence digest `58c1d9592c022e9a20b71fb6247624b02c1447e4773cdf49105d97c220daf436`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `cf4fff5adf7addd0f344acd8a5b40c1263582f8d000f2936218839fa49915a8e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `3e96e013d4d99d413b1b80b1cfc52441ac10be28b4b73e9a9b6e563ef6a5699d`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 19 differential checks across 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `f0326f27edd33cf1aa07f724db02bfc2bf60d2b45cb4aac6a9005e4fd6074e56`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 19 differential drivers covering 20 declarations and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `4ea0684e82c3be7b7fe2b2a160e1e90a706ca3c3721905eedad9eb960b441d2f`.

## Independent review, 2026-11-28

Go's slice helper performs the corresponding empty check, ASCII/illegal mask selection and accepted payload reconstruction. Lean proves equality with the slow string model on equal bytes. The overlay tests nil and non-nil empty slices separately; the two direct helper mutations each failed one of nine controls.

The normalized replay on Go 1.27.0, darwin/arm64 passed 19 differentials covering 20 entries and 17 reviewer controls. The comparison exercised 65,802 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537.

The preceding evidence digest was `e1c33d9d25172eb09c596ca76f830e35f4527c0acef8cd91be2bb7d756dd9128`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8773e9b85fe40d301ac4d01c5e1d6205c048ec1e2cda9845669d44b700b46b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3365c7775b4ec0ba205ebe9dfd0054e4d4ef9e896fb16a7ce024e0c7ee4741e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f881041ceb947f1ffcafcf319d74ba0179973be9628da88357f315d2e2596566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bab466cbb9e4dd72f6895b6edc64bca5e6c403124e180dc8bfda9df15e63e54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55065a57e0150ae77a5405b2c011fc3331172c3ace9a7bc03733063757b32a8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eabc45b31bc62e6509769bc409e6f22b3d277e236c3aee68706219289d7adfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45da7ce8ee371b9a14fa576a6883202740bbe8cab18e4439f0fe088ace4dd0b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9d86090e78051ad3a6a15a35d4f9780517cd34559cfc907af601f8b3f88ac24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `122d5d21687c643b171dba0a8128fdd1af6a73f3590d41802afa14b32f816814`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `727790092e920e51eb339883bac50f83a49c2bcfcea517f03ebe1be32b85f1a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c904e624e7a8e451a55ecbc416c8b9746758452227b5b7b6f0d8e5f22c356ffa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca1928930608845070261912795adb851a00e4b0d3fdd7d07fae530533180a72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f59e42b5d59ddc3875cc8bf15e3133653894b01af48f53a06e0158d9f2c976f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52e8e3027e91408d1441d6fa9c8c74a59523d4721266e8334777994ca3109cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10b8e8f4892096d1f2ec60d8b4cc303976d17982d1b32986d5d9d240b1809342`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cfa607c0405e7f88b3e70b254c76c12aee0f28bd5f57518ce973e3e2659728d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d085f297e32f50829bfd68ef17900c08fd86e5ae7ee479153e0abe9f8675573`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1e9579d52598fa805eb1053807955f6e9794abc30ab459d0b01f6ce7c720e28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `956395df27081d4a7a28adca9e6b66c1accb84d5b0489f1106552577b5d3c20e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `879ffa87ff2271e735b4545ebc4be2702c9080b4d33c900f655f026ebb127771`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7bb091cf198e24ebe2dc55f5d5f87f9c82a3756c8b2962322159c11f298d254`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bfab27953423e4e9c59914be49cb0ea26dae148b7050f85559657c4dbbbae88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f3d96ee4468b0d370e38d5323f3cd52681fa5a29efb159399eaf36ab9cc628a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a94ba93b972f19c8e0cb43f4f2de18d18b283492a806afc450e209bb8b9c3c55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfcdabab33cdd4b680800179e9e60a5c8c40d330d34378bd6db5c19c84944fdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d220535e91982629a03275e113671d4f460c89d72b48809bf1ee673edd3213f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f24edb2eb1368fd43af3d2aeeef8f5dc87f0ec38aaaa46f028bbaf07c3c4fa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42f0118def6c10c2a9046482a2fb2bfc5121f90819c31f7c8299813359bc7452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d525e1567950d036c6c903b73704059b5bf756dd237cba16cc9f26799a1549a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95c68a44ec60ccf5a7debfe4d251a838d0738f7942805e7ea28290cb67bd676e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e51e544164fe220663ec17f9285337244059b21c1ec6eb8ece734c3a88d24880`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f448e16ef07aa6ab6650781c063177079e9edc356274f17c8f8841c1989a56c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33b919532ac5d436b2ac56d25ee730f234385b22f35cda2ee17ecc086205ef93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2ea41888f1da82277088b8a8b8bf25c6cf9683af471b125345b76c58f8036b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b69046da5dfce9db30b9807c00f8b5829f55713310e710a9d1b93f18b5c09128`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10ccbf7c6c1046c55fd1628c046fd3da49877a59297d049fd9a1ab2af7cef29f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fd2350ed0b188dc22499785c0cd5cef43a057261fd5ba2693a9d38a14688868`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4f70a30bbaa24e453740f81238102e0f7553b73f68393545e6836296f4cf019`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63327be90c1d90550d1bd74fc16493577dde5739ab20b8fa9f131a01b32eccc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e39e029adf8dd19b46ef7a73be5e56dce7ca2f1c1fb2297d5d764ab590ed6ccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59d1270312d3ee5f1e8ed460fdb2f3c7f63f0308c85657390270dd802e1f1f4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bb56e975c25f36304845854fb1c068ba76394952325bdb728914e60549024ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9c4cf36d74eb6804d2b73d4d96b11d876d526f1197d308e7860f45a597bf619`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c82288d2f2cdd598c04f7590e02729242f1d3d16ed4f786cee226e45bc008e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `715c8b626b7da88c0e1499bb9623dfea59c38e47077d219e50bfbc56c9882b04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e56166e88d8ecd74e8f33016ed7a3c6d55a6e7d12df0c89c647a57684ce6f9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ab332bf32e3cf2551b11459082a178ece1bbf09ed5a935a37e2a61d1e8fe4ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dac2acd52ae46f54ae28d1a907394c7171458e71e13f59ae59b4a2f8e3fe44b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b026b513c9c0dd835539b85ef5505f7064da6944634eac4456b06a697b3cd4c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b4bc872ae6646ba699ca52bd2caf75f4ff6a2449eb62de6a1e3f76458da54fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec20023c40c15ba3cf4a7fe6d8ada02d5bd45a20bc930501c0fec48a5f4bda80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54ef8cce511b3ed201e59726d6ca7bda840e9d6a52e926b6bf5ced18a53bfdce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fb19b73b723f3d5f3443f52343e064110ea9e6c8c1fc4da48722f98f2e99a0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea694f2a67253ecaeb7c2234590609d7dfa9e5292471ca01466e71b2ffda88f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `475b95a8f13ebe5614651f4dc7cbd67f764aef494299b589ab4ee7293710f5fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5e0ae6fbb2e3def96b6d528f4d2bc4f34510dda4da4d8561ac369fc0f6078f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a22178e10d463cd4844286c7d5a4b4ef058643bb1d48998e062001ff06ec4ad6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4383e2f36a91c6daff4bbac3b72fa0a67d7ddb450b76f86f8bb725d8c3f7508d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3662fd2ee02dfe2383d8f714fedefa3473a566d0abdc868aebd3cc61a13a6fd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bd96741abdd292d933a4773339aa58aadbb19317ae9c9a3fce6fc744ec6f28c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62e2ee9592992b48d1fc7d52b422f74082500a1c1d220a58b385483628d096ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf45054ca30deb57e6f7db770d1d43131d0cbab3ded66ded1a57823ea7adb2c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de94325df539f15455d86bcb59419e3abc90c53a2ea45766dc8fb0dd9f3b7be2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3f59b754f88a69b2a2b1d86d8159602a8c8591a3cf5b6427e870f45603bccce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6fad78457bbd50349eb7fb45ee037202f1624a19e1ef74050506b9b374cc7c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e941105117cd85a62a5026fdb5fc3f4ed9be89e430b474194babd0007d5551ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `107c2e7e0a50f030c39c1cb099fd1758010639fd1dd58c0a49d12b8fbc5850b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbd0579551e94d38dffeca96bde7c6912751514d79b40749a150ebf7e6602066`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c5c988b66a949374ea3301d486d55b50b4dfdbda8b7dc53e4fb826c55850ef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67556d732faaa04a906bc71cec7676dcc99d29e9a12115727886034276e744f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3a5c81bc4ce8930d52d410811384ce41ea8ab12a21e2bf6664d2b93a391eb7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c923b452f74838983fa6c4b2b36add425de31ac7caf080ed265f8627f4cf57ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3447aed194cabfedc06dde2ab81cf61e1ed75f08bb640fdab5e5b7c2ff10444`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9689570229a4dd368e7b614eff2523ca784ca93736a46b76a8f95da162bb2381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ec4dde504b865ab38d307dfc027c517ec6ca168108cd89bdc057c822111fe68`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3c3aa75f19239be3fb369975fccd1fe07b77ec34bc6c81032732b74178cdebd7`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c922dc44804000363379b94092e9375703729e715070fc5f4efe5b439e439ea`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cb83f51b797ed0dc223d7fd8053b976bdfdd256575bb12b20d4d54d9168da918`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0c555211ef4a11713d4930f1a47e41498bc9047dfb36a454bbad2e667469fab2`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47acb33b1697ef39d7551c907196f3aa29284d933d37815afb080c56744f626a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fb900ee105eefd2d88ac5ccd436eb12149c037433fd5a1a350ba44ebce7da37d`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d77136fa5c7f5f29b71374421ba59a4d379cbed202110e4d80bd1a66532aae79`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a54b1a566e955a5f4d80810b61bc87248f9cd6842d2ffec28482cc0522ff71f4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d83123dacad59c83ee14ca132d2165155fe666779ced1c2ec5c380ed56a82dba`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b04b1f04f61a1cf1977c921c2505710275005149ad19a7000b46ab44384909b4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2083e0de3b643830cf549f00a6eec1a520ea4d01ef3eb3125fc929ecef1d61f3`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `75a82e5aee9f6bdbb07d45770a39aee78afdcfb7c005b020a248f8d74b9ba4d5`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a36acdce3304995a6a168638d2c3ef7934cb881e9cf50e552123d7282fbf9ce4`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `23acd712d75081aa84abdec7f4f819d34b0c954b78169f20940ab98ee2f01f91`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1321076f263291367359b9c3781d1f181431ef9a9fe8d71aca7f4cac6f566a7a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2c59f4dba7c9ba928bba4326a9225e3b76c073fb2c171160d484dd1757b17174`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9f7866d589547c465fed6d783c3a9faeade2331eccc8d1fe5198bdf3957b539`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a45197eed380693560a21526673cd5c626b18236d61820102b810afe51b425a`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c7436a0480947800d150b3e029dff8c4d6afa8d0bd0628b5e3cfc203082a01c6`.

I independently checked pinned source correspondence and replayed the normalized `unicode/utf8` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0df77e35a5f24af8eb990652971903f912051d6353c358c33d738d410aad519a`.

The private slice decoder uses the same acceptance table and payload assembly as the slow string decoder. It returns RuneError with width zero for empty input and width one for malformed input. The Lean model proves equality with the slow string model on identical bytes and the result for direct ASCII calls. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/unicode/utf8/utf8.go#L171-L208)

On darwin/arm64, a same-package overlay called the private decoder directly and matched Lean and the scalar oracle on 65,802 boundaries and 60,000 samples with seeds 17, 2718, and 65537. Boundary coverage includes nil and empty slices and every one- and two-byte input. Run `go run difftest/unicode/utf8/decode-rune-slow/check.go` after building the registered Lean executable.

The independent control passed nine fixtures. Accepting an overlong NUL failed one. Returning width one for a valid encoded U+FFFD failed one. Run `go run difftest/unicode/utf8/decode-rune-slow/review/main.go`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
