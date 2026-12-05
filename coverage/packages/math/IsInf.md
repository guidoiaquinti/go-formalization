# Independent review of `math.IsInf`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/IsInf.lean) · [Comparison](../../../difftest/math/isinf/check.go)

Evidence SHA-256: `fb82c5e0083be09c5a36e5327bcea621abbcd8396f7d79b42d918b8f5ee97abd`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cd7f6ba2f61c0cc856b0b01344d4edce7c9b0888643db17def15cbe0ee0b17fe`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5d48b408853a802fe5f201496a49c2f345b32914a1d1c4005a0279abe5dc5d16`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1f79e105e6f551909582f12ead8e5637d5f1a13007e9693e5055a35254ab1904`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e3dead7906f325a66c615a8e9f873e5526a3755ee04617a032447763aeefa2c9`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4ede9b4d0f34d1890dfb4197e27628517844299a06970dc43fb4dd9c548d9d51`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `007da2abbb34e8f00e4b95efbf1185dee95e1c8e7e09ae1e02010544dbe8fa42`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `e018c9e30b31999993d6b430d1cc6817c556eac8d529c1be5511773e5ca21be2`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `85602b001e1ab8d6c14e716d9f339768cf01bb20cb2def79097d95ee304bf7b5`.

I independently replayed 112 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The compiler-intrinsics-disabled comparison also passed. The registered reviewer control passed, and the source files match the integrated evidence. Previous digest `65e834e20c27c1f78a95886bf46a4e15181b3d6c3daa0cf0d7de0561f0658c60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f75fb137f49fcb9171e112b276f5b25b5e072a0ad71c50546b80683a86fe03c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ee336911a5e88b1debc429efa96736968a5261f0e25b82f87d41568341935e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91127b75a9999625be4b03c495b92d73059631e7a67fb86ca5aa29f1171d8218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f096faef7d80979e75452b2cee175f120cc34b57f85f87f09cacfc55ffddcddb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be3a21aebe44d236437e46dff83e204ccbb508e256d2d943e3d14e48c7fa6d66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e44756a0b29918852722f8fd34361f12471d2a31c067b6f55ec52ad143716069`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd282e5019e4dd217f8aef91bb864fcaeaa2f5c866795f2932839de023db36e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d230cccdfb24d66042fa7371083b29bdbf9bd228ac053853d2d4e710a9fb87c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c520f8c8ebbc233c328f9285a536b7a1d175371dcdd7e66ce7ee57661f6d0482`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6afc843107efac78da92a5cb4321c55522f6ece961328a62ae2923cf41534211`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99293bd55a045e99b13a38f0498bd51ef63cee0a3f66b002c2c39fa9ae914488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e341ffca13f21e33909e45497e59b9af1152d4a9263d174bc7f5bef04f0bccf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a682f3603880cc635408f4adf42346190d912cdca86b6741abdfadf41abd9df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `600c2ea0c1c0de0dfd16de2297f16c6c851add2b7a88541411d3025d866861de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23df22a5907f118a560333d95538daa732dad03aeda8ddb04258ac4db0f33153`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dd8e38d4c26458b1e336f2db6c1b54f56f654fffd4b8d5aa2a736e1e625c4f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03df0a72274a65e171144044ee659246b95e7c47f23717405ac2100ccd8e003f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ec62a282f8e50b99259626639e7a6aafdd44e1054eb8ddcd8b71a029ac8b38e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5ad485d3dac73511c89e486ee9b235301556cd2ea5d5c4c194b52280867a3a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5787d88490e1aeb4f04039d96975934f5b21d95b45b1dede5fd532d4cda1bdc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b53bf4503bb1f9c5259e6b0eabbf929146bf2a9e218d848aa16b11e9a244a15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51525e3d2c1955a85b79dc35bdbc626c6872d999bbc5462106dee2718fc8d0d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68da109281b72999a42396c1675c74e50c863c3eb0b75434ab171cc2090c92c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `512f8083362ad9dbfccce1c1e7cc4e805cfa423a11cb388eaa5c357c26fe5472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf9330f423c969dca2f46414a52a508eeef11aa3b94af4b20731078ae36960b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbdb73c288b693511bb9be36bc36d84cb6c64251491c258d5f65901fa9589196`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6072eb5bee3539d252c59767f84a45acca59b52b358eaa6407b5c009d215efff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98f5b7a2aaaf34970f1724a625f161397edb247da544283831a9a967da67f3b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `281ad59bd369d71e881a5e3116df9df0b90195e58cd469fbe8654a7fea4510e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `150e2d24a52c65ea8ab9c5a4d65932651970175ca664b72b145520f9d9c2fd80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d905512098793f2f4ef5484e8c859f16d3877bc7e80952d0a405c134d2b60def`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dc1deb228d373d7896128405ad432981db541f915f3913db8e7822256f6b478`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db2ee891f436fc25145202494b82780c59a8bd828e294124b89baf0ab3a8cf30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dafd02dc7c05576f983b465e682a2bdd35a139fcbb231edb4d0e1930f84f156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bd458909559ed6b2c7f3874a709b12209f4ddbd18a162452915ade411c147e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b17d2f4f851a8ab1f17039d08cb161901be69356363e729ee6b46c2c2b07336`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0b5641a00e70b3153b9ce44e7b3f1267f8877fddf0e4043d303297fda3619bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5496fb571fc145296460f08507f61fc1558eafce0d18e625279b8d35db65fc0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80189cf5182027134f384bba737ab7da0a792c7c4d9e7308141cdddd74feba14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc8661b75d7dfec8be33a7315820743bbf4990889a48bad5626207fd19ba7233`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f3136d45f410652c7dc29db4cf5ffa38cab58dba0ede87c207fa7c9993f3812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a22d85f858bb289e74e1ed5af0d652f7c35469888b26c0420319acf51dde7d56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab5cff3e3fda3d87fcfe75b910549c33c29c6d21f27597429005267e24138ce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f011ebd13753e6cb9217e084d6ebf37adfd5397d4cb25ba8b256c945ea4d1313`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b4192c3aace33ae5d27fa40801667786dccf38408fd10dd24fc4353ac146b3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94fe8f9a5baaf947ee65710d7da38e7459e8329b5ad3c1d0738dc246b0eb0a2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44854fde37cde2953c7b86823418c3e09a3f29573fdff02eeaad09d3c2afddb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e6799f22c6b86035b33fd9ac48eb6164c3e62f7aa1f69600eef2c70e0d2de42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5655f555de11e484583f0f2bb7ac14191f960d199d84fc293101db00e167bcae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `563be6eb7dc0bd2e0018d17e296775cf0fe98cf15775be842581fe0cf89d73f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57e6e06d91a4bfd9c43125f82bc18e1419ffcd3df3f6e135a15d34e219ad0fb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ed8a654a12c4aef3ada296aa04a72e56f415a6f4b15bcee90f4e302a6d696f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99139ae176516239e4497fc5282715e6a7be6ff2536c4fb7d4e269c9965f5cd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcc41c57ad6598e995b46201ed329721ae803437372496b17dd28856c415e050`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ae2d30957ad257b45c38a9822dc342838aecac56a664a98798ce4a15fbee393`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8122954923a47b51e4e8aa410c8352ad9ea3255ceb85822e531f0b535911fd67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5576a0eb800fafb89a3e41a29f4506f15f34f2fff6811af3dc6e24197a50980`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66b72da887c5c3e12f758cef5024b3a32a203d56c19363870913f632fa7e55b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b531de198aa2869ec787483b309e69647491ca1948ec11ee21ef208172e62543`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e7f78be3f0691d386c6d4b139280fa60dbdad8d97946b5503da04c18c528de1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e23cc9ca40f6c5df62699de84bc3dbfd0b61c9d5413c6a9e7c7777892346221f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14d34e9518f07bc1ddb5a0277fe72a2cb19849e2c2713c3efad01069eb589633`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3168677fbac616a8fa747a7c14bba5b4fdb2214e4c2a9779a84235748900ebc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b27020ffbcb817c43fd34fe16db5d50bd14fec7685033ec4ef71f7c9fdba6a9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f28d82a675a42b3e4691a523e8e17b326f31325e3ffb1064650419dcd64bbb05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21ed7afe184fdd3f9e7743d7aca6479bd9ea44dec0cafeaaa15b4028e708cf3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3018be10805d5d3542424e60debde3d791af1287d22b844bcbbee75d05c70cdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6dbe160c3528681943e5f250f66ac4da131a411478800d25b92356a77908a2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `503b109e4e91fcf4cca2eaafa7d773ac421c10fbb9b310a32d6fccf433924af5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd12145d5099c17c971b7fd126afbac6f6f6b24a6bd99bd5d7aa20c6ec3508e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0492c88ba194b54ad1e585ebe3bc68577828a713173be396e2fea3a9e510e87a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36f971b816cdd807ae0a28a591be9038597c56f524e6357c1f9b42abea1929a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33721785f4ec41f85ab0f76b1577741c76bf3afa6dfed2931eefa736291049f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3988e3625b31a0cf10f44b088ddab2fbba2779577f168b72f0a103f375c2d9a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9cdb25284d710caba18efcded0479a6a2a3f1272fc7e8b5f61d4458370324d1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `021a85471ead92600cdcb3d677273f0fbf80683b265a43793e4e3c477eed12f3`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `434f5e8d303c4e9269d2d9f2f9246b900d9b0977896e7cf1cc1fa26cf3829e38`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b3a8b1ed288837eb8d59549391939b48a9cedf5d7b7dcc45181ac76f61eed73`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4667a4743de9dc004f55acb581745ea84f056a68a32cdb056e9ba6ab7649e2a8`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dcfc60321452e4de57ea30b9237c3bd869fd1a11ae71561e94fbd2330791e146`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1423050c6013eb62c026e563db94b770134f46ad15feeb6ee35770f8761fad08`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6b58f506962172e126283521d80f0b3740d12e3afe6db1c808bad81280cbf890`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ac9bcfa7a499b6388e0e947aee947bb35864ea769b7812e3bbba1dc56e909d18`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `50d0079437110eaabbb6e2c988e1b65675acc9696fbd5acbed649c9129a1f1f9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2e7cfaff7576c848277d900e8a3ff6b279d92b8f351ff8506053fbcfea8f6133`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cd85ac74d63ffbfe92e3cde0714f9b7917d859f8532c1d05623f0e606cfb29df`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `331ca8fdbf887b92f77612636edf8a8270b2f9eb4a51cb5043b0d5b558fcd4ca`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e0c710fc8a11f47724e306bc610b193567e3f908d2de0decc35ce6b5bce7c18d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ecc6869b7774d6ab0c95bf5fbb218e6086bdb58ba39e35b53728f42c33313ed5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b27ff11f829ec582b1d4998309ee1eb4f9fcce9de3090990cf74471f69ae8746`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d6cc2d97aeb33d5530492ccaf35d1cb47f6601c83f1929135c4010cdb1da7c08`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cece799a11c6d79d8e3bd5d218b895aa80f946b766ee89019db3b91524dcaa31`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b21a564176cd504880fd890f0a47c2b36ceeee79874fe5b621175d3919d23943`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1cc5e74c3356223c1883ab2ecd2cd8f2d40a6f41db7c8d12c95323fa893a4426`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c6efae69c447945c8c4629d384f24be3a00bcca61318bd005c1cea8eb095e18d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7190c992edd20fbfdfc2c1d68879fda22bf6aed0dc051d2f16edd156376e16e6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a3077f900f38c2d3b4ec492166d0da0f6e8541ddc6ac78844d4fb238a15467b9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `87290ee6a334f80738760b2ea2bd7cc8b6ed357376f584e93ace63dc47f53240`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f200dc55e3a1dff3ddebf77517bc6e9e39e667cdadcb21afae0734d30db50d1f`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c257142172ce145e9668f404d07fb7549156e495062ac544cdd8417fa14c7ee2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0dae4668e8a223b85c2e65487a25357c8656127215ee7d8b88c40c984cd122d0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `090aae6819f006eb7dcb8f6b9d01960564b5f331151a9f5399b9137c94d0bff2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0157892d5afe335e331ad9081100c791059fa2e2ecd8d3edcb6e07d4953da4e`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ac2c6320a4cea454b7da3a76a25185b83d79a0a7567a5f0e6434bdd043efc2a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e887516ab6ddc10b70796b6986124b1c136d67e7a78942caa2c617ad8c19a70`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ff66812694b706bcfbeca3568576d6d00bc0df3ac0972a230058a64d384bcd2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0e49accb12e32a8071bd389c36255d0cdb689e60c791339b8536912838acb082`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fba3877792914455ff949cb076e28272fe7af167361ceb668b949403be508f3b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3b62c76bff23c44d029fd22078c2422189379e110c6af500461ed7dde94620fd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b16af39626abeaa04f87559a6812488acdf9e4e08bff686186c603b5dd0e0d60`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `83dd42ed6b37a35af83d9c7ea17660e223ac5f940d2d3f1af45ec2a6d5500639`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `12e45d52f0f87e38942e7bae94defe1b657d9a5c1b148c4dd49d4ac54dcd54e7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `904439aada1cb00e5ae307cd0778f8eb8b4d3e46cb499151d30542f70ab134ff`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `04a8990d6c21009fbe1b736bcc098ddb0b89070005bdc7cb556bc96c8c982c58`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e2ff08012307379f2c59f845d53138fc60345f2ee36484bbe78b8c5f50d1e084`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `416c25d5144865796e3cfed911dc23ef8ba585d934ddf29c6f9318f0af0cc6bd`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `35763ebbc5ceac05820c6eedf396f745a252f3d0f99ade398f20426a26d32295`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ae6c1d7f3765dd1859c1cb238f8a0411126deba6e8231509fb61bfedc9f95d9a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `86d5ca24d627701aa826c72e35b75d4914a66809c004b628d702d6841d0425fe`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `008d14b857b2cc274752caaa4e39b9f3976cd77813d0ce1f3631661542d2181b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `dc66a6cb4d6a0a1306f046efd0af03c1ed7876b796c75de26833214ae69ee695`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `762cbf80c4a09d3d0a5b323c7e67c42e91d8fb6838f55e8d5a1a13d683c095f9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `36241b9d8e5a8ae944179a5b9389dc75dd36fb40d0210a8fa0309898e1058722`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `30e09272ed35ba56b583bc34521e72673778647b49bc3e5554be5be9de0a5d82`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b8666f1ce5db275fff2d1412a465084448849b7dc00ce1befd33f17c0a3f2488`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d8329c215367256c5c27dca9878ccdb3f2ab3615986b79640f3bc0488b3a7b0b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `49a214ca9d49342660732627374699fed1b59ac406868f227ec8161622437194`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c4808d93a02063873a904bc4f4606c6f4af83e07e1fd79291f193a1f2f10d4cf`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0324b745b58364fd67f577337fe43bddd456ff0a64e313c4ed2b4f8b2b6a8fd`.

I independently checked pinned source correspondence and replayed normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `788a9b5c3341261746e0eddb612fb15ae62bad0c93e36c6007605d2fe2bb0885`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `0a37bf479f0887827279cb18c0ee72217f99c48245df4bf33ede67095aca4da9`.

I independently checked the pinned correspondence and reproduced the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `4a6c9c149c4581eaf8ff16f279b73535821f30fba7da02ff931ae95354899c1c`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `5d5f44b54848c9f6916c87b6c5601fd9e560c93b1e8e4cc224c32769245088c7`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `a7a3d265191ce2e093427c8fe3729327cfb5f541f4523ab12cfd9881ac5a1a6f`.

I independently rechecked the pinned correspondence and replayed the normalized `math` comparisons and reviewer controls on Go 1.27.0, darwin/arm64. The preceding digest was `40183b74bee10467dc81bb989c50b248abd1ef7e45086ef324b1728ba8fff7a8`.

I independently checked the pinned correspondence and replayed the normalized `math` comparisons and controls on Go 1.27.0, darwin/arm64. The preceding digest was `93dbbc3939d6bb977ffba86e64f03bee3c6cf23ce4487633f12c49bbe397f6a5`.

On 2026-11-26, a separate Codex reviewer checked the pinned source. Go uses absolute value for sign zero, negates for negative sign, and compares the adjusted value with MaxFloat64. The Lean encoding model expresses these sign operations and the ordered non-NaN threshold. Its theorem fixes the result for both infinity encodings and all integer sign classes. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/bits.go#L42-L57)

Direct Go and Lean agreed on 60,112 pairs per mode with and without intrinsics on Go 1.27.0, darwin/arm64. The differential used 112 boundaries and seeds 17, 2718 and 65537. The independent control crossed eight encodings with sign classes −1, 0 and 1. Go passed all 24 cases. Ignoring sign failed twice, including for positive infinity with negative sign. Checking only the exponent failed four times on NaNs whose signs matched. [Reviewer program](controls/IsInf/main.go)

```sh
make proof
make diff TARGET=math
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/math/controls/IsInf/main.go
```
