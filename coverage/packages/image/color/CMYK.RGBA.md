# Independent review of `image/color.CMYK.RGBA`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, registered theorem statements and native observations. `make diff TARGET=image/color` passed all 29 comparisons and 17 reviewer controls on Go 1.27.0, darwin/arm64. The control distinguishes native precision from byte narrowing and checks the order of saturation and alpha multiplication where applicable.

Evidence SHA-256: `988c251fc1dfec322709345ca7e01478b496fbdd2060d4bf23ebbd5745f4eb51`

## Current revalidation

Go 1.27.0 darwin/arm64. All 29 pinned comparisons and 17 controls replayed successfully. Review confirmed the prior numeric, representation, and callback scopes.

Previous evidence digest `e6a80bd11114c537bd68a2557ae1c4ee9dafbd788d71269bbdad023fff3cb489`.


## Current independent review

The pinned source complements the replicated ink and black bytes before multiplying and dividing by 65535. The theorem proves the simplified channel expression and opaque alpha for every byte tuple. The comparison exhausts every ink and black pair in each channel. Ignoring black disagreed on three of four native fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed on 65,536 boundary rows and 20,000 each from seeds 17, 2718, and 65537. The registered comparison and reviewer control both passed. [Model](../../../../lean/GoLean/Image/Color/CMYK.lean) · [Comparison](../../../../difftest/image/color/cmyk-rgba/check.go) · [Reviewer control](controls/WideRGBA/main.go)


## Pinned replay

The exact selector and registered reviewer control passed on Go 1.27.0 darwin/arm64. The kernel rejected dropping the black component.

[Model](../../../../lean/GoLean/Image/Color/CMYK.lean) · [Comparison](../../../../difftest/image/color/cmyk-rgba/check.go)

Previous evidence digest `ab8c55421e9c4007f4c65940b5a8e37a8f3130e91d38d43de52ea384a38a42ae`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `473c71485b44bf6b1389c2436609958cc706758f900416720c694d7655d54cb4`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `f5cedddbe5f7c46d13396c6398a3d8d9c406dc263feba5f03daf9723d1129307`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 29 differential checks across 31 declarations and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a094b73483fbef87f5a3b2822043f807dc14f96ef06fa2fbd7b8ccc45270ed00`.

## Independent review, 2026-11-28

Go computes the complement of replicated black and each ink, multiplies at uint32 and divides by 65535. Lean proves that both operations fit and cancels one replication factor. The comparison checks all 65,536 ink-black pairs at each channel plus 60,000 samples. The shared wide-RGBA control's CMYK mutant failed three of four fixtures.

The normalized replay on Go 1.27.0, darwin/arm64 passed 29 registered differential checks and 17 reviewer controls covering the package's 31 declarations. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `136ec630c89f15decfa5175aaff40ceeaa9eadd9dd9912c319cd72e3476c5d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7249ab3df9926124af946d3fe80fa98bbb13c7d3743e818559e106dbaa62868`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `762429b9764a465e6957f3ff3d45c535a7de0f73196127f73bac8874909d7ad3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19fb0d49046ed15838007ccd05652924ae48055c86f518e5b78c11531c455b3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4714d932c46dfcc17491ce9a95d4fba5158c0198f7ca3f9d586f069f16058068`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca25e6ae25062a487fb7a385ca36b115e8ee624d02f3506070bbbb69f8287257`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f68e716302e6ca746d38962ffe512c71ef189b6ddecabfe5c2c87ca5b1cc816c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eddbb1d7abc4bc87b877efa3c6c1de882f082c839dca452d48845f2ca8d9c96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8c1fb177ba0fd6d1fc5a50cb581c46ac15cec01633c7057704adeff411cb887`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cae2eccfbb10f4ecd6a8ad135e13c68aa06f892c0d80d455efd67ce3ecf642f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69d9d82515a79dc9ad7840f0f4db5eb2f852ea0ad20d15fc9abd7039085ef734`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8b6fa6e523e68e3086f8dc4973cdf55edb240762c96f8194c5ba5cec32aeb9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fef60099621e76f281cf44429e61dea6b81f782c2c1abcaebab805af55b9431`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56bdee20c3be9b5ad1d3580a87587bf6a2cc4b522c6060d94489e83fe0ff8ae3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f793a8186d757d35c87ab9ead99ebdf033e31a7e8f4032f2e787e8ada0f8969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e35b1d9548d69ba7ca6860e1595c7b26d93ce405c70dea4672362fea5e3fb45b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb2570e6b7cf57d651f28fe82eabd45cc361166aaf90d97580569f73ae3912c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42d28eb3b3a53e88f59d7a9bbf81eee9992a45b84e67114043c155357b54888d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb4a05aa8e671eefbcbc9608e97bccdaacd05498eb8e510c726a0dbe2183942f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18665e41e5dd965e55355d90b533f0c61b486a57d906b3f2f858bfc898b5c9c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f563b27590f5acbf180b79f7353a98f7c4599115786e6d8e0c33d9f7827e547b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd6dd24319c556f931f1cba5bcecec43e5b051b6f2e0724a4d061b83639fb21b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9897e1d41c84f43a5909b095c26cfe423ace6298cc54dd78bb7086d6088497a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0061907e5c179b1bb43bd1673aeebac31cc679a71ca0947dfadeae7038f0f399`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a5fc612a675b067a15f92077f5e9996842db1a09e6de9db0e9645e8d6cd1d72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f195a07e8908e4021735909770ef0e66f7b10e8e1dee9a57bb30ef7b8e296be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ff953e4aca0f73924c20bb2f81dfcfcf8efdbd005a15e6537a377ce9bc922bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `316ef2d14d8db5a44ab0ea936325b61fa42aedd32025e02d3d0d3e0ef6106e32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbd6a57b1dba6eebd08bf4a85ab7f641b7847c397401c54419be45828743cd18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac26b99b21dcc7034f99c9db2a76fe61ec2773bc1fe0fc4cd444ed87b35f02a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af4c861dbe22047a89b198795cd648011605c7ec05e3a2ebe5dd50900685b2bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `613318767108c9699c5104dcb58a602e3adb78bd2896ec93c662ebc910f8875b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ab0a775e15b105aca0882a04c9026282f732dfb0a07ff3b6e88d9cb1f8202e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6544e338d50bb582690a4a14cec03deff64a1e69cc9b57a5ce5cb302fea2b393`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc54d0a6e31eee3bb6ca75fc88667c8f7ab58ef964c6be1bfe540c040f146ac1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9268bca2bae778fc76a647ed8f549d41c242c4507ff54e3e967422668e71f57d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b46e4193736f2ab85ef42d63d2dc71c08734ad394aee494b9f03828b7fb2c64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `926faf2fcc31d5d7eeefdd067c89fdfd2b84c7914893b12529d3a279924de5d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d932e10dfc5267c59daa416b3f5d2384b861d124f982a0ba5387d1969e52a130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb99eff068de1ce2158b872b39888ced10b037fb3f58bd0a230e67e1f21e8cf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d214ee717fee82be3cf40f6af37ff0fc1acd6868727be67401f01b3a13352646`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65106ea7b189ce8038e7b3700788115fd25aedab0cef46b0c42ceebc5272bd75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c25592c312419bae8cabecab9c8362a9c6795afe2e97cc7ab5a8a184df0028f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab62f6a3e5bee1c2be4de6a3f24a6fe3b913b7f210b38dc398282b5689fc371e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1efa9fd801737f9b4a9d23cda4e11ca36f32cd49fcb552c60537f48584bd493a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50561ccbffe059df0be6025c26ea845e2459a64855e54fec947dc9b05a68f804`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c027517fcdb18fdd9269bf565ed0483d37061e7a3acc6c2f8d39125862c8876e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a959db7cbd36f209c31c4539c2934cdca32d9b905f239639a9bc55ca586a8e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68d455e8fd0ddead7f99ef05687877bb99d6a513174052911632ac49cf7b73b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fafb0b33cf5ce22cdf5d6328af6f976c0f8a2c9e500ef904a0dccf22578aeaba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce8272c6dd007abd5d7ffd0cfa0d8518ba9bbebc9cd81c2488c2d4299ba87434`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15e3fbdd4befe7ecde18bdc724d55f2e3c50c7bc15aed67c519021b432e82209`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fcfb52b9a43203504cb1b605277f243304f1dd1c97c6fbfad9a48eace84ecf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e77f45a48c4f870978b8d656065f20f2a8f079a514d8a7d3fc7e0ceba28a00d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49bf02297d1d31a04df83b5f8656b950552a794bee82bab96d5de4ecc7a3bd28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d1b4018fe7474d59bd577b07530ef060e39a636e4dde12cafa3a54c6dfb17d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ff9644e0024026f5be2a6ce541cacc48ef02ba1f3dbcd98d4a64f5c5e399182`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d1d20ee765b5dbd825914e9e079538a1c4fb1010337a7f9917b1e3a87e0bdc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a19355ca10f2af3e94af398084caa66034d5c5abf0ede472be21c9016aedf2b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67bc264e57c0e011035fb36a1b98d00cfc5267fb49637898896606d4f0f7c360`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b1a2eb22276285ee69df750b00bee3c30deaa1b63c36501bb9dc9b1da816d84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7f88b835ddbb2fe96d93e075d3a66557fd56d7bf41bc9a1d2c352069767afb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b65111f24da50cb97dafb8326902b5aca45dc2de730ae99d6275db01450dd9bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5ea452798c944c120a7e49d821bd1940e121c9c480c2a42735df78a80a3f57d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42b9bb15836dc24fff05112ea284e3345618bfbc47197ed66ba125d08a71720b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `719526daaa54e571645981f114c9de4018f4171bd5d2c969654ebb72d0e5aad6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b0b21e3115106d14146cd360dc33ac1fbb1b33e981daf84b5ccd221c8e274c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa7db54c31d291cacf350ab78d27a29742693681631525f70fca6acca74c799b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7db7e27f566b187e0799fe1a611b3c66e99853ed96f4d2def835a842ce9caa93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3834065e64c8b79a5ed0056febeba3e792966414efa640436fe9458ad47cfe76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9b69b701601395bca9111369d77d2bae7a4900300adaaf1d90551f401b88019`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0b9a9374f0a00da27c9d2cecf117feddd0e3ec0dcb1ca3017e0c17196ad516b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a63e9feaccefab720f858ba6f2dbc72e89bd681f476ff24143fe9419f370eee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcd641e169c295886f7d80fc80d46c160dd68bbe17377c5cc66c710b979a643d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac06bb7d1191c64fef943c1ce273e23710e7e3d23215afd6fa1876a0a598ac9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a463f18f6aa7d613282d458cb953d28cd45a94051b05f07a77802ded60d82156`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62227b27d4e90bdb8cd02f4245f7182598ca37c6b847f00d527e30d345a41f07`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd734e5acaae2c4e088138069697f7d7d85d581035e70787cb07bf60e731b7a0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f88009d173aa6f2c78268d98be20b4183a9975402ee36964af45d1738d8a3ff2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af929ab813c43cf52989dcde8132f8ba9a2d87d32c551d5d5d6d1c1fd6e012aa`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a6c3bf94782b93a893777c1038109d5b6d591e9d339dba8bd9118daa81b1bc79`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fe1444d7d699ad07df7313821b20c84914ebbf0b3044bb826db6ea0d791e4b98`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8253a867ca82d19bcd235b53bf5680f3bf7d522431f59593d94dc40ac03d02ef`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a57734eff69d198655a22d2fbf8c646f3528769dfb4cc5e738847d0422a9cb58`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8f3d90d24d679bb17d8e5416ce392479f3c19d4c250dcd3c03407b5b6b8d56c`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6c806c25f30bcaa913c6bf5a4ea1661746dcc57795073a9f7792073b8f34b0db`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1c58e2d8579afe8275c478765c4f15c33e662e262a71db8420813e962c6b87d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `783c42c47c7c92a22e31ada01720722da1f5e7e01f39152e936a0acfacc9cb3b`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fef4ee1c7c03233b571754bd1cef27060568cca8f37442b4b6636438b66f5ed0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1ece613420c4ff5230c1ddf4e1f48e76931c3883555828b15d7541850c7f5a03`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a3088c1a8f519362c8600ecfdf103c040f65319ceaef7895d1fc16b70f88456d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `482f030957f6c6345eacf86d3a2545eea8453fb1bc82c75ee0109c25c2cec191`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `97feca80346e537171eb024bef2982a1db5f8b599ecc6a915ab959bec67cbb52`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `79c05026402717b46e2d9c52384c4470112ee2761fb64774a1cc5e4b1fc608ec`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89ba6e1245a309f2e2214d8da84e906aa69a60b0ca3b02e8e63d1b65ab7f81f0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07cbf413e002f933626ace6e7dc53036f7cdc58b5e692b01ceaa1f79deb48b20`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03b85100d724a3f6e6692d1a0509dbad9c1593f12bdef5fae1de633c05d6b2eb`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0295759eed31f1bbe3de1de2bc37df7f5c1679bcb05063354463253593729fe`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ddc9d89624f258f4b844efb43d303eaf7bc593f9776926edb1ccd70dfcc0eed`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `513f23d97ffbbac8c58ab531d770ada4557cb07f81cf5216042a74512809a592`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `06d51f20f301e21319bb0c61b48151c4a2adf93b77ed8faebcbd92ab30d7a6de`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `187fe862172f2122b7d922cc37e70c2d16284818cc155f9b7f41683adea26ffd`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `22a0e70091c8d90b977a280379e704384cb12ea063081daba93f9a602d660e00`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b050c625b3bf2a8e4e46749c67f092788f977f09a9e20c4d6f00332f1ded3bcc`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2290d4e21982017d63a25a4384899410843ce61e5b6bb552a9764078c1ca0cc0`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `453b7f0de5df768e8933425f7015ef9347e6054de56d58b00e42a4192abd698a`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3ddaf10aaa85ab4612a02a5b736e89a108b6009e34bdc61c4fd79a6dc1e133e5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17219896af203b35a551d31be953e9f547f710b18b1baee5eca8619863d576f4`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `959653aa7b6a0e3d15240c4232bd946ef8bf72fdfdce2948f3247ab72d9fcd31`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b67a17b55fe450578b822901c7a5f1f663a879111c21bf240ea926530356b934`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07587e278fe92c877d6eb22ba13445e3e124988cc6172b851b8c959e0a2555c7`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b00addbe223e6d975229e263324d589ec3405de6aaf2b1578d4f712f7a8e0e43`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1002aa4f14526f4ef357d491e60c9acd69d93dafdae835893a64ef804b2533f8`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce2491ddf30f085cb8e65f317b4db24e98b01f3b78cd75eeb4b182ae8fe9e6c2`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f005ec6ebfc7bd9f8dab402569b80c6d64aa33d539aeff15a0c64c90bd09a48`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e3fdb76f5627580195ba40d82a6fd91c064f0a7836279b54f7559b336ee7e14`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `832a5600d5677433db3b3251cd8daa8a36d0b0f43b544b126060e9f8204a7db5`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ad5a2aad696b03579226537f62d87e4c90ec1c065e196cb900994d75cdc2118`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ad2330662e1da7fca300c42991bef1bcc1856f30afa516ecd4f3047cc52618d`.

I independently checked pinned source correspondence and replayed the normalized `image/color` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fcb5bebbf9440225542cd94206746b08daa7f5e9cb85239c27599974abc4d3f5`.

Go subtracts each replicated ink byte from 65535, computes the complementary black word once, and divides each uint32 product by 65535. The theorem proves unsigned subtraction and multiplication stay in range, reduces the quotient to the complementary-byte formula, and fixes alpha at 65535 for every four-byte tuple. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/image/color/ycbcr.go#L344-L361)

The comparison passed 65,536 tuples exhausting all 256×256 ink–black pairs once in each channel position. It also passed 60,000 unrestricted four-byte samples using seeds 17, 2718, and 65537. Go and Lean agreed on Go 1.27.0, darwin/arm64. Run `go run difftest/image/color/cmyk-rgba/check.go` after building the registered Lean driver.

The control passed four explicit fixtures. Ignoring black failed three, including K = 255, where the RGB output is all zero. Run `go run coverage/packages/image/color/controls/WideRGBA/main.go`. [Reviewer control](controls/WideRGBA/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `afa77a98b254b741454563f2de238b2fe4e18a07c29cee3999f10fee3cba31fc`.
