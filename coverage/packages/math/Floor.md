# Independent review of `math.Floor`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/FloorCeil.lean) · [Comparison](../../../difftest/math/floor-ceil/check.go)

Evidence SHA-256: `caa6fb9707d0a3955d2d0d89f5053166e3d36329c032cd4c7a960ad76729f85a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `195603971fa2a0c03ea33c54f19f5f1eebb009cd75b002686ec8858e5fc177fd`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `27ff28499cd2caa342661397e1682534fb5c68e81dde0ef18c3651895cd96415`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6b41adbe63268eeb99670088f6067f3441ef590ed24e8a6e756d969e3cf8fa17`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d710b3f88f346cd74af7b6e0db08a36bc71f49b06e4897106b43aafdd193c77b`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c7d21ab6e89f11074b132174f985ababc2be6ff9b17fb4a143b62971ac53e050`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `10c44ae47bb70e4cfa2b8e8bccd50f8463ed026c08df8d74521e4256ae52c77c`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `5e65cb2f938c095c83f79580f9a809041f9de8677f1407c69628f2508d36c5c9`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `96a5b54a1ed424b6b695421fa7364aac68a33c1f1b04fa03d01cf20b0d003c00`.

I independently replayed 94 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The comparison also passed with compiler intrinsics disabled. The registered control passed. The reviewed source files match the integrated files. Previous digest `1d9c4667072c455382f77f314d390d21ac29725451be38ea456d716c728a4862`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcc89e7f26e9b722e73899030e955f6e56d376425e9d4a4543f0d3a6a6aab37a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `128f45558f97342c7f92b1ecea18819bb6fe6e70128c237e647466a512bae9b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07eb83a6e15d293ecdcc05c554983c8e05b6b07d51df10d1fbe860cfaa22795c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00a581c2c65e48a91ea3c77c6bb216963667edab9ca2366e2265c8ac7d80b277`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86f75f2fe584c25e4cdcc2f2d97e35ee424b393166573f2df28eae37ab4f8e15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0173951b24e3d441a229d1574f47252787f1b108fb7eeba1ae55905e00bad8db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ece717c47e92ef513e935e367aec511f66d63b427ac9f065d0e451a8d6a15286`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81f839fb0ac1d48beb24511107592feac3b6fa8329a6eac5476d4a9446d962a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73fae65c6a7f1f209bc2b9051a7f3c27b44d241c52db792db44243ec06a9a7a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3018a9d91d8bff1bab428ccbdaa6c6c1ab5cc5ca74720a292efad9df4ed18227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab21d6f03097810c06616d86c94b45cab127cf24c48aa92a1ee04c247f073be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c334a4d4a997e98db57ec6403ea891ee4c50526bb1eb9710f402b0a06edfa61f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c15d6325bdc951731fe8a502828dcf21b2ea67f9f63a1a412b536ceac86d301`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae4f49aa9b3b0b473b65c634418aa7b48bc5b390722672d06a8c21c708d48fa2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fca8f5c40ea83eda5b3b9d02916585ba64d929742a51a5706d542c8b28d5da82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2b07709363d87f9d27cf675ff1fbff3b47b0d74b1d3abf28172d8cb108f4296`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bea87727893b44f00555ed9cdc25dc4c6ebd4cd2c544b868a92b090b0ec82b83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25e818a45d3f0c9d2d5291650fd0e022494870f4e36ecef96a2892ff09d5d386`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa6e6a490ecc1082d651156a626f6e73171ce564f1e9d425baa82c980c79408d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2af415f0e943da7f71dfc7ff3681785b372e1e94d5e6663856d37bd9e5f5edba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1332152e9f166cf8d32b0755b7e8ab356137c3aa9e976773eab63065e4f9c2f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `662d6a44424c58d7c8c4702f864f04c7b2bdd21dd4b9beeb51d4466f332845f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1f2879c0a131965b2345b8edd5a376259b587fc62a5265ee20777fc15a5e87d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b634bbd06ccd437807ad7ddaf0276ff5e293b375dc94f7602e455316240387d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8817817bd90a6c99cc0edcc8943de5bcbca4542800f88359dad8356a469aa272`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df10835fc00dc4e05d753f4e6c40e2d5179a507536faf7372d89d92f9b99a311`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e4ccee69a8e15572361273461f74d20e80eb3b63663759d60706fa0ff71700d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e707b4c24e94fc443df40b7c7d76eba236b1c23f72c3503e78d2cbe7c60d121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1fa559fe6212dfe65af0081ec1d05a20ec47d653c332f27cef9b795cb396ea9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad5adca508d20475653aa9ec11dba75add410edb6a8bfac1f8919cbb85105143`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef46a68080693a135ad6b22e834f041fdf7a281b48a8ada60a8e2811f7929a6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7094a14d6126769273537f71ad64031975905f0db512be2b3cb8b2324234285c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8aa2d766d2e50125efb30133deda5e9a5cfd6c72203833ed65be783dcc87542`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51c0518eaaea9ca017defe233c4022c1e80b23c14f1f955ebf8ffcf1bb4ad6c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ece2147b9d233a664107197f61a96d75796b081a27124ea92d2a7640283ae833`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06356f19ae0f38d7cb2e647efc9800ee91420687ac4bfd9ba763d6fce049396f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cefca1ce9b90f56f46f639598abbf956990f6e2352e4b0db2c7f9c18e1571c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3611082c307d750d9eebf92b718040ca5b63622c983770fb71af16133929eb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c659329d0d71b0c14b1d2119c6d90bbd193f30d5a72651978fe432524aa7bd6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1003878198f99a11335bd6f300209a1416ccb9ab12130bacc73b36f5851e99e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a96b3c37777fe7422e099545b505fd8b0c8e3c77cd9d89a280ad164c360988ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68b21399cb4179093947ba601fb52858c380465a887f7f31d94974864baf004e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `789f31cd64c71fc1fe6f2f178df4901d47202e44cae4341860a7a8f976f67e07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ead8bc7b8003bbf96d93e6c2107adff77fb72e15e41b3acd96ce8ae93d811775`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dd0dd2f1f79042fd15cc950b2c873ed3a82677e153ec894a3a669a29eb400e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3a07b6af2d4196a5a3fad5e520fcbeae3f1eac2dc1d8ba435a56b979285e269`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `312d04124e050cabaa8ea36920ef8c94d79a9bb8cbaa079e785be3de66c1fa1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7257c95e3f89e407c3674707de9ed235ffd0e130ef6570ba6f882b834a0f8734`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95df070e25e78ffd1120f60338e9514915e459d5e5e542c16137e139d85f6fb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d39a19e56f2dbc0eea97d1bbb2efcd73c454c1109d4cd31230e4465f462cdd77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `161585cc6861b981563b1b7f6daa368ab1a47a4bd050591255312acf6b50190f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92d335ba91d2fefec654fb086135f8191daf575efedb869edfc1b793945bd6e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f297cb84d2fa8497d713c80f19a2e2a2575ddc0b37f47ccd63a8b2c390d6af9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `513b82c9ae6a97758fc17f0b555da1db6896d1bd91d9f3bbb163a3bab02a3ec0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60bdf540ec316be6319d011ad053ea081371d2a8a7818395a394a0612b793c96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aa7235b676ccff79ae6b54a6e7047370f9ab33ec2e75b0dd647acff81cf7839`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bd9e573ab59eb071b44ec6d980257fd41c64d3c61bf418be7187aa0fcf00d8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d896297011cac6ce264a0bba9a04ede398f8d7aa423909f493e14c07384066e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b2958f522ec46dc06c115e5c52ae6277e9090594cc822b12e8731f0ea3468fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fedc3f87b558552283c7cb3f0576be87e9aa39f88857014270110e7656bd95c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fabac09a86d38d0ccda6509d562758e4ee863c01bb41ddb19849b6021a68987e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c9c621ba2bd8a88bec6fae7417c184bcd162747b675f7d262fe4c82b35dcf38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a8fd503dc88270cdfc34203eadb364d7c536f1466a169ceb67061239af11357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b5c1f77bf9ee1189eb458caaf3cbe2c3d0cb95bdfef34b17d7cb2ec55d8aaea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff759a8f4fb8e6ee6fd85f2ef31121ddf284da103cf294834fbc24c31c608b88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3556afab255f9a830f9ef7d259506a30035aacf9051f71c0f69a122d8a67b21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a29e0633ab142c94b3b09bc5af0a172c8f8610587c5c0b410e9f68b549226a0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c320abacd38de35a9a83f8e86f27c821fa15618b711e830af3a1fa4094c80615`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `715859902f6b5fdacec503f44cc04381067948b3670bad19c591199805ef94ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a0db56abb44d96cfc2f1d1820ba4346cc5112ee9ef1ba7a1517cea770577576`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36552b8a30bab91b67c73d27db5455d89e1627d31255475a1c01c12891264fb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `750401896a0a938bbc2a122c97324778d1c190785ae225a8c08b6583bf107fca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9aa693bb710714db9e3a5993b4d3398df3dfae329b787417b056d1de57743536`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ac7fe948507ec42966ebd8c0e47d23ba00256a4b39606803fdc4d5e2ff663cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26e0dcb96e2a73773a176381a42134ef67df18c62be26199faca055abbb17113`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50b5c53e70bdd079ef4974b407d661f96ecf495d075a014c1d3a5565c22920bd`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a6bbc858ccbd2431a9f6dcc82d9c5e96958374d33273548f9970b20974562026`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `03e6064ef9421d314cf8bc73bad25cbbf37d8cbad09e97bb2428238a5eb0dc7a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4cc9c8403bd491cc9f40ec79a568dbe03f9e075f34da7ce15bce7b65cf1ce5c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98f129eda7cfc419edd5d1f6f4744c613e4c1ea89d7bdf087d1382923d9c1135`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bde757f906b704baaef314cbba0297acf4fe4b532e7f9c0e33c5c7f867e504ac`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d9ca980057064f3d15f7f02bd789590646c97f48bf91c11d70848e215acb177`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4e08428441cad7de459ed4dfb5f02df357538a1c13db277bd587b91cd101a188`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2dcd641a9ebf0f1dd1b698ac9fca7268d6846f4e98a8a683a2935ebbd89224e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1da11e6401bc41d5ac0092345a91a1e8fd0519a9c5861449f5970591d9753365`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2d233c94053adf7972b2940c57b052d84b1cb3c7a5b5426964dd26f27bf23ad`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fbbbe8565e6e773b1d873b774b24fde217aa9c4f587ec68c721d7566690880df`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c7a12b5a8928aacd164002bde4c993544c3cb51da0a7e50d093b2af29a7d8380`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6d73766d6edde2420d501e8fbdd24bebccf01d356b4a2da13a8777fab4821b1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `557d84eb86ce6434638334a66b66578f94fcdb70ade3a51b3853a8a47ba37637`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49088c8ccaacda6f3fbec25a7e1f1bf7b1c4dc9b73f9b5fd678b199f080fe0fc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac7b2e25ef6f5adaac5efebbc3890d66092c0ae2132d0d60abff1fd04c3ab863`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1337c9b8d397d3fd0313ff3eeac2f708336aaf478654d5bc701a3b8f6962f887`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b509686cf0b73d1e98a434f5a0ff9417d70fb8fd78c4ddc5a17b8ea5062b2ebc`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a9ae72c213a1ff5b44d779dc9d2371e1f34ddd154e9b844bc006265c84d0c62e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c2b68b2bdc859c092ca9e0f3bb8571e6fca39854b7d080c5b8247980b0269fd8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `526e1ec78f3ee29ff620f87ce4be4e12c085ede5beaf057a0859e2bc160266bb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d6a3984b48eb64b8465ed63b647d1e2f0fd3f8a69390d66523e7c8de98db0a3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `34d138c437e929c27ef79b2e579590b657ef3c7c575bc46e324941d822fe5b9b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a4b7b8ccfc66aa7aea9767f33244f3da8688ceac679b4ba9fec502b7d87e12b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `514067f8548f1a723209390da1f3b4baeb2cd3e04a51aee6b4caf0b1a0b1dcc2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bd76d4a8713964cf360651f8c87c4a8fa8765355f3e0a334b4a7932479f913de`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `57de378438a089142c08ac96173d4a4458f1bac38a467cb93d8a50718d0cd3b2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a80163afd99fb4d4dc384d9289ce1c1213f1a71b740a4cb5d8fdca6a9216e16b`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4b1f3a886a56d25071e0d6f7074302d76390c7224f97937e00f2d13d99e9d57`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4ef16fc5f55caf5bc2678b50a3ce40ad39f9c38bc7a6c13972bb5bad4fa6038f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5254c4e12cdab8ae7164b865966f5e08ca73eac56127bfbca7c739d731280703`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4f1e36da02dab8676257d24ecc7e4f92c81771ed83a62601167ccf2acacb598e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7e9c004f896237fd545b1f554f9a7913d2dbb9438696a5e5f413638f37c30e52`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `046c2573a6f91ce8e37ca3d28ceffa28918c7480e15f4704c18a42d2e459abfc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7ee6b7d5f19ab0ded7efa5fbba7c682965a4795f86f33627dcf30bc75f8b5589`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2c52919e5306698b2ad1d41e7ed3ba43640c55a074030c2c50ffc9691009beed`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4e994c6fc01f357dc104fae8c8e14d44f4c9f569a7298f7b7bec34d3436e7a0b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b1e24a3b19290e3b023610188f4c067d0eae2069da63e87b78f19e54d4c6c415`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `77d6dda9ff172b52356a453504fb9bbc6ae836d6e392213712498b9b37767629`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ef87c88e80cec17a1f29a3975746189e41ae547c8b41640e6fd095660ff3ff2f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `45f5585c48db57add2ad42a2ffcf73fefcf77f4656eb5032a0af2a85fc7b702a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c5a366435951a71c052e14fed1ed11d8c28baf197e8722fcb19ee9c1a1d2f99a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5fc8b574a7217c94eca6046891b36df1d1516d9f3d4d4e2ef1d04663b0d9dacf`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `63f7142a494e0eed82fe45c4f7984dfdedfddf806c6114a8b50c6b11731214e1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8beee061650188bb4b42afb4c1e85f5d05927fc8d6aa5ca894ffb8cd2f65ed31`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `af51b3a1b11bc77a9dab8d883e74c06a3cfb5c7f23287655ca42f6abf1025fff`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cb53850b1bec2bcdb985417109e419af06af499bd6c60aea44d823a4c85b6567`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d6f5aa1689db199aa28c2f8305e564375baa5b300d944bf8dd424b20c8970f7c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `66d531eb2cc4ea20b4c23319c628d67a088d62145a1ac01daa2c5d75ecd0e5f0`.

The generic source returns zeros, infinities and NaNs through an early branch. It uses the integer part from `Modf` and adjusts negative inputs only when their fractional part is nonzero. `Modf` gets the integer part from `Trunc` and subtracts that part from the input. That subtraction is exact on finite magnitudes. It is a subtraction from zero or between operands within a factor of two. In the Lean model clearing the fractional bits gives the integer part, and their residue identifies the adjustment. For negative magnitudes below one the adjustment yields negative one. For larger fractional magnitudes the encoded unit increment advances past the truncated integer and carries into the exponent if needed. [Pinned Floor source](https://github.com/golang/go/blob/go1.27.0/src/math/floor.go#L7-L34) · [Pinned Modf source](https://github.com/golang/go/blob/go1.27.0/src/math/modf.go#L7-L18) · [Lean model](../../../lean/GoLean/Math/FloorCeil.lean)

An exact rational quotient and remainder independently checks the result. Go 1.27.0 and Lean agreed on 94 boundaries and 60,000 samples per profile on darwin/arm64, with seeds 17, 2718 and 65537. The runs call public `math.Floor` normally and with compiler intrinsics disabled in the driver and math package. On this platform the wrapper can still select assembly. Each run also checks the private `floor` function via a test overlay compiled with its own normal settings. Native NaN results are compared by class. [Differential comparison](../../../difftest/math/floor-ceil/check.go) · [ARM64 assembly](https://github.com/golang/go/blob/go1.27.0/src/math/floor_arm64.s)

Go passed all 15 independent fixtures in both public profiles. Substituting truncation failed four fixtures, including a negative subnormal and the negative halfway value immediately below magnitude 2^52. Changing the sign of negative zero failed one fixture. [Reviewer control](controls/FloorCeil/main.go)

```sh
make verify TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/controls/FloorCeil/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math=-d=ssa/intrinsics/off coverage/packages/math/controls/FloorCeil/main.go
```
