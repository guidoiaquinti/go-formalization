# Independent review of `sort.IsSorted`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The source compares from right to left and exits at the first inversion or panic. The native trace checks the Len count, direction and panic identity.

Evidence SHA-256: `2764ae14bb48cd26f1304beed1c25f0f624181a88a3015ee4dd4862c91b662cb`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/IsSorted.lean) · [Comparison](../../../difftest/sort/issorted/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0501ad0fda1779113b38579b13347a183b9a32af6af217cf6f648bb592f972cc`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f634cfd5ce842ee23450bc5433211201001065aabc4939854037a916b39c8bf0`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6449d99ef8d11ce34e1eb9ef53f64a38de792a00f8b7cddb0042c35bf6b4539f`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `01d99beb2ac3866e2b07be1451925d6af23544022791fe01a0db55def621f0de`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0e0e954cb3f13ea36be0a851ac01dc2a1c091770962ebd69c6017db09ab94616`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4fbc825209693c1e29515645667e3427ffbb45e3616220bdf2f941065f280080`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d5792b50b15163bbf04ca3c8f23736b864b0252a0298d9b3fcc5c839f2ee0856`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8cf4b745ba995d85edf4b6c336284806629e0aea04047cbfb1534569dfeb980c`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `f1aa93212aa62804a725cc6a09a4caf2a922f17b59a47f4ac6efa5aff27639d7`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `77bc297c3d61ba67b207647efbe10cee30aaf517cf02f9b271bd765cf0bd00d2`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `e1441dbb19abf853c6338fd8da282916b2411ac760d8320e8f29c8ecee149238`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `651134fd634f2546fd86b4326c9fe660da6895da8ccca9bbb316e033195e6f14`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `8b1163a0ba0eec455e51e891de6ce21474b5c71bc8c01939cb02728274d39012`.

Pinned Go requests length once and compares pairs from the right. Lean captures the sequence and early inversion or panic. Scanning forward failed three reviewer fixtures; continuing past an inversion failed one.

Pinned Go 1.27.0 and Lean agreed on 6 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b4d81c651f6d19924dc4a5daa63eb389b8ef33f292cc835b001e03b2729d6d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0ba4b973c41a204e863c8b708d84703e3cfc9ecb24e59c7f5fd9b83a58a4c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2804588baf951488fed804fdbf4c3af083101050aa2527dc22d0cb4197aeeb26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc4581f73d266b98ca2add360bb8bfb9ea093c34f948c1b0242f7ffedc1fe07b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c3996094f7cce7bc3e8f3465ee89b9a4bcc418edc71dfeeea012eeae288b48c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `873a797562c675c20d9da541d536447c27227d927e5ae9f0763114f4b5aac06e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3a3fffb0c3d3d6922b296b1897a1e2c23629cefae4193d83e0e51e987ca6c49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eec1257897c9a78e046b2ff28e01329073549097d2b2e86c884164300afbf348`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7decccddb42c4fc56dd293ca8df37407f34b9ef6fcd061723af950b0313a6224`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a93f1dd17f49b2a1f1e9508213a345435637c76c898ebcd579b5bf5ae9829712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89980aa10363a7b93e431e862b15e1c2e5a1e73fefa92559a6fa25e4194f9e75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c9c44c6ee73f08fff2ae608d61314ee4a46978532e522a1ab40304f1c1b22a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d728cccdbfdf9cb389212a7ce0535dc6dc3e3e81e23737cf4f3290437b6cc17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `969ce2e61142764e71f49fc1548af81967017c3d47c98919ac3db1832d89475b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9e2be8dcbbe4add26844da57ea8d1edb04c084425cb4e807cc4a013b6221c64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f2e4207911ce126c985b5055a7bd16fc2eefd917478a2e38d92b83cc22b5245`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `258739076f8567b8ed2dda453bb5192471b5281531bcc0bfc6b01029e24c489c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff4f5d82e0176093bddb92409890d33fdcd40f2f6fc35cae62d788cb8ec4d78d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `284e78839541594b5a909520b3103c679b668baf8e093540846c5abbfcb8cf14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c8043b0b04ca7564fe2ef829a9cad5942b9f55a35b6e13dd57daff56474ba48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35a58229428a25ae4305f053b8d90e50e878a87109d0a2dcfd6d498940431d41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9781d3450fcb3dcb77a03aa863b0704b2b7509695563dd8dbebd92a279d3f98e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7bba9ac13e986f3037cabb74f6fa0d9a9265ff611a8f58bb0bec8452d3362cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3b045573898c9d09eb9949914a7aba8d6c7891e091a1b16baa08b062bd10324`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `314ef2bc83de3bcc8f9b310b0430d7bce42f9c616c9e853b60b9c444f1fdb3ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d9eeccc1de2441db7dc47e2a847bd8733ffefa1d63ea3d4165cbdcb3feef408`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8d18eb82b4c1f2a831a6d119933b84631f2e328ebf01c5c2643f3bd9fd791ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1480916f29d9866f30fa0ddfddbdbf81aeeb66944d8eec126d8237d311303aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8bffbca2ecde4e41c9d3e274db8d96ab9b287c1978add3a35ebc0790c55dffe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `908d0e7c79ccc8c0280211d201e95b7b35730380ac106ca622176aada6f77c3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a22dcc7205dc1ad1c519f5303e5abeba4b87b9e71f3e71abbb801b130e38685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22e074356fe430cca70257ae2596a7dc1cd1fe516266c30431de62535bc5511c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dc4d8cfd99bbbe47065ea89e6184cc0afdc1cf3c1637636dd1547f0c11ebb09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e28fc394d16095aa60b29d17335bcca93bf693c319bb76cf1d1c3b30c9e582a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `914bbf78ad7be1d99a842d25ac2704901f70d1eb335ecf7a296eefa6a80f9d9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a17042bc1810b80303fab5de5c5b9f6a76d40efc001437be6703e1a4510ec3ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `419934aa32b35c1c3b2159b1747b21f6faf1b257a40e072a852f57377166baf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bc39c6b212ea08c513ab78719bdfa1084a79033775db247cd8c07dcf302425a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b2c8b77de26fca7b4fd388220f2c175d44d829cda0de6fe7d6217317ce2c127`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71433afe0145963bb9a97fb66969fc1b5e02fd4de4d38bde64a196ffbe436f73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50d5218b0cf8d1787713a0acadbe51c247d8af92b470e6dd9cc5f537d27ee975`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `475b05f95b0f6c321c9be1418f4338cd758af61403257e8a1f1fc45cd00cdc1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `825986244704d54e5041dc864fb36f68111c4bc2c4573f39f4945641b49dccc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c461df75cb43c67f800e970917b6fea17e1824a308878c84d21021531150aaa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c256a8f075546f5dae243018d1737b923cbacae2cec59cade0d28ce143f828d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a697aee6b9182950f0589adfbdd7bec48991666f866f71e9570d3262e797dffd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1f145363a10a11b63a1ac547b75e160ba1c3611993ddc6454efbdd4eaa42643`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5740156eded8b2d201b5068b6afebcbc626c58c60a9f0533f3c12816c8fd6196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2a21919379bcd3545f182157fa2dc1ae41b8f49b3012035879fadd2898b0bca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0823f7e60801a5fa83c6a2fccfa5f219cc32edcc26937ad9044fa75554be4e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee9f8aa7596ee163a2d9bc627c94f43da94f798b9e0a75110efd0b2b7696e1e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6641daa9d2a5560c6e5499b2f6fd6a1b5eef8ed6d1b2af1cd0a859d75ad69286`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c33448d951e166be0a2382b1bd4d9f66af231a275ffe9ce1261bd4517c2f3f9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dbc90a9cbec99e28f1ad3d5cbbcd99c1bf7b3a5f6654e1ef1c5e38b76db3b83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c25fe325f1e19dd9fd61405cc4ba899df3bd1ea6e3eae8fad0828f1199b202c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a9771b6efb6e012441df510f3fb01046104bd8e22cc936919fbaca5f5f1e35e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `338662fb1d7f8d1d231745bd0903760049fe0b2fad345c90765d0cd94a8b6500`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ea81ea682108c148482d456ed73b830eaafdc214fe36282b7f7f8baf4f2804e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ba747ce49574e94131d46d8c067889dc969a16c45e6d2f7172daa2fe1232c66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61c0eab52664863ce5971bec5716350e8618c953ce7a534c42ad4ebf942cb05d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b20a3cbc7046a1e6f94fe3a8a05d059a6adc08613dcd5c46519f1b1b76cfd83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e13bfe9e8810e3976127731c83cd2cd984e231abdd26ead6a95bb491d4adc6e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2938b25e2175a9c516efe9112e5248b5ba4495f5cef997ba059929b4db3a550`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f526e55cdac1e4850c02aa621dd6976183d9ce015cd7c8b5387ce924c54faeb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1f725202609f659243a03fc70e23bb9f36ed0a3e016624d286671084cacc673`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a19aa4e7ac938e69c1cf797d291a2287ffaae5f580351cf5742de0dd8ce79677`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7525980887e0469c29eb8d4d8dc80179161b637d127eb66c1f73c3d2ebc38c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abd4daadaefbea9505be4107e00576868498e226cdb56bdb0ae0002a4aa00482`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a14314e67a674d18c692bb7dcea2d4682e02e2cea69e97d0f99ef3d6ee16587c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f789259e488bbb3deb5ea6e050e1e1e55a27a2820ecc596df4cf2c88d5866d3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35ebc5e64e9e1b45eb70fd21fe01b3c36b46f89a0a3c2d52248a9a59de7fae26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b9ff50635beda8cc371bcbedc0597184fd710160bcbff8ebb7ea28f2f002c6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0e96dc8234e449dd785f31efbf48e1f4eda5f0b58802d35d5cc2c9df6c1a844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb4bf18da7d90fb9529d4043d7dd1c146eba89eb4b2be9afe4e4745790009070`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33155f5666af33f0633da8531e179a653d741095b6de58516bf58ae848832a57`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a0a3fe32d2ccdfa8b06b663ba95761484b356de2ee83239d8f8ba918591dc04`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a1bae49db4fd46a228b553c5806fee2390963e2f67d3b7ce0bdd154d044d2fee`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93d5fefc30f336b6ed650c3e8e0ec41a28cd970c28982916909bc8fe3f68a04b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8fb06af37cb5bef3f5102ddd80c8beeb75f66324978d11c773b017140b3eb7c9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a89303c3dfd94e212ddb3c3f61c596604c015510a2bac7d94ce82b0b1d39a964`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a8150c1c982ec8b0ee1080fe7d2c08ef1a5c9fb1ab84656aa3152882ebd4100`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7f60b39678d2016cb533110d62592cd767250117878bbab514725cc4c1d170ea`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `755eea0adc5da2518373227a336cbfc3338ad386f8765e2130e0e2144290bb67`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27c51b1e484b10b533b888612014c1cbbbdb52a1a0ac7d41a62cac7a81a3a461`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ca1f532716a7cddb67aac0735a4b6f90d8f3509117d779d48a2f9794ecb19473`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b88c1617aa86708868b55854bc749abbd452aca50e72d2f7d4ea189f21f0be20`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46a2b0f06d89bfc0b9ee5e2ad9f99b367ee872f3393608407d29770c52b90515`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e49620510c6d5a5f0d230027aba421c4060a1333ca91634f605728eef095b5ce`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a95e0991c02d38b4b987611adfcb26ead7993059aedee80eed47abdd3d53c770`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `22f28941625004c951debb4ee12c0756730e67fe69c69dac252d3ef62dee7173`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0014600d5609bf36ff574212f4c26ff45d0c38fcbf43350a0cde003e48a44d12`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6a984d558a3780f065a7e56b64b0971cc02f5b9872017ce6c8b934a0d03f4bc0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2635077464c39cf7323cc2bf94d238ad527309f4437c0656e7b3b12a6d646b69`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e6fe42240117b806d3339ab8756fb8873bc8e419edf8e30b96058b2b4a2894c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `61800a45fc638091a68c2056c62cc691ce4d591cc62fb310197f70af781835f7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `39a74bec103b6f35854f12e0a92791e2b3dff692123548ddba0893886585f8df`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3dfc5e8d769e9979dfe5503827a42cdeaad50d569c261be6f0f9e123315c741a`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e1c21e70035315f22d78f79a3ca30932a72719fb6fce2cd09cbd8337ed39791`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1ae304abb69e24f7d7cf60d85ca99bf2b934d80f1c5ac71a4e4513cb48c69cfd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b8f925d27e018d091f93f8844ff94c911d86fa42a294549ab82d7c8cedefc26c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d391a4f0d5541332e337e852ee62851cdd79362b0cec4066b82f1cfd3f5d2ff`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `faae59ad5fb26511c6c04833d18aa174e9096ce74b58b2fa6239a47feb59987c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `12e18fc435bfeafe98eb9e8bb3c7cdd30e16abd73ab45a83e4ddb3816247bf9c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `20e7eb76ec926642565dcee8568ba4856f056477eb3defb1437f04a003141f9d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cbbfa64a12a9e1645f051a494a97fa346b272fbe368aabfa36426824e66dfc88`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `003426822a161fc01dad9ff0d6cb09add39c64c2998fea161c7185e01b5e8365`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2640ca19b7668b16ad62a1d0834ab24924a1e634aec4fbdf037415e0f9d39237`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d4db9ccaf47e40b8e6eecd2c5c2bf520fd1a684b46ca3dbf40e969144f04f84`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1ebd37c6f708df64f08a53a67a716e0a339b51f1a42dc0b1003015ea329122a2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69ff9ea046bb32fe034f036461c699eff700c8299502058a3395ce0c8498f060`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3defb27db6413c611a9b72df90a04cbf4f9b6ecf650a1ce78bcb4b19cfa2dfa3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `90831db66952b3b8265a78f88842df6e39b5f73fb59869d423fa403f877a86c1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f824644e607e0edb4cf6f636870113a18ef53498da3d7d34e99e4e7a183ba52f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4b1429a6de03367670c259019306aedc09271aaabb07781f87268b11dd5cb9b5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd2aff91267eb2e81661e8e1dcd99609d364a87bb3b6ca17d9fda63f1cd324b2`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `356e1154c2603d975840d78748da333da57de8d1d796d53acab379628e7522e7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b6b21378d0e33fc0dcdb1b52dac53e770a2d7223b5dc72c62d537007ee359ceb`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee98046cb6ef5077059b074533f082939bb2d361767f00250f537aaa5cd343f7`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2148b3ae085812d157ae65fc359fcc78ae25451389d1c13f0f0d18f766400697`.

Go calls Len once, then checks adjacent pairs from right to left. It returns false at the first true Less comparison and propagates a panic from a reached comparison. The Lean definition records each visited adjacent pair through its larger index and follows the same termination branches. The theorem characterizes a true result for a completed nonnegative Len and scripted comparison outcomes. The Go comparison checks the exact Less trace, single Len call and Less panic marker. Negative lengths and Len panics are outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/sort/sort.go#L106-L118) · [Lean model](../../../lean/GoLean/Sort/IsSorted.lean)

Go 1.27.0 and Lean agreed on six boundaries and 60,000 samples on darwin/arm64, using seeds 17, 2718 and 65537. Go passed all four independent fixtures. Traversing adjacent pairs from the front failed three fixtures. Continuing after an inversion failed one fixture by reaching a callback that would panic. [Differential comparison](../../../difftest/sort/issorted/check.go) · [Reviewer control](controls/Interface/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/Interface/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 6 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/IsSorted.lean) · [Comparison](../../../difftest/sort/issorted/check.go) · [Control](../../../coverage/packages/sort/controls/Interface/main.go)

The theorem characterizes a successful true result. The model and callback traces also check scan direction and early termination. Negative Len results and Len panics remain outside scope.

Previous evidence SHA-256 `c091bfc0398c746f8948fbb8eee25e6e9846275423434b9817521e338c894f1b`.

Previous evidence digest `e8694f332a35c7cddef61ae344d5ddf51c474725fa87a89e134644581eb7562c`.
