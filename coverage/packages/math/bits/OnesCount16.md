# Independent review of `math/bits.OnesCount16`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes population. The Go comparison uses per-bit accumulation as the reference for the source lookup-table or parallel mask path. An extra Go-only bit-position reference agreed for all 65,536 inputs.

Evidence SHA-256: `03b39441f0609af2920dd7b8a37480b3b774410ee59e0f15323ed9b809fe4740`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Population.lean) · [Comparison](../../../../difftest/math/bits/onescount16/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `f4e7441ab9321b6c3847d0dd33abed4366782f9d086148d7c41cfc2ce95efe48`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c332d11ff58e864a490f2b0d5f31f8a58d3b53591014b254f4a0006812733543`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d9e4141accfed5994eb226827e44f4e2a1effbd23b49dc18c2d1d8102cada2e9`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `2f83164543a8dee8188fb6ef9dfcd9f0b27d73a6c1faddf6cfe4ebd4fddfa253`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `d4d15e4c6828a7d59f4fac7020e2d2db17f2cbeaa3ddb02e83a13e1090d06790`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `38a9919b440af1cd603daf493bf593403ac7c9da644f57c01ef192b7845b208f`.

## Independent review, 2026-11-28

The Go expression adds the generated table values of the high and low bytes. Lean extracts those disjoint bytes and sums the modeled table values. At most sixteen bits are set, so the Go sum fits its table element type. The theorem specifies the count of set positions, which the driver computes by inspecting each input bit separately.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. In each of default lowering and source fallback, Go and Lean agreed with the oracle on all 65,536 words. The independent control found zero failures in six cases for Go. Discarding the high half failed four cases, and counting nonzero bytes failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `a4ba31c8e6b25b5dd3431457bdf9cde7777d6f1a479b5226e7ab2147f079a4b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9da14b35b4353d3a707c2be318539d6869c837864dabc477f81cd0b233f8b843`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6bb785d2d0fb95368710f78e1c401838ffb4c852a23f87a5df3f2839de236ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2e335db827a7b97f98d30ed008f4d0ce47f9d985d96fd952d29df6c11ed57d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd19d2ac470c61ae006aa83b0ad9b3250f700e9f1af1c36e40941a9a626e6797`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afd282ff7090c9af4422db3af0981c1b60667deea740a72ac7dd55d0527f11dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1133198946bc7028f9e5e0cc998a0adce30222cb97311578847d39191aff233`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `930e338f99b61e836ac7ebc0c51463c0fd0236a68ac0583bc0d264b9655e4a75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c5f527d7088ca268098c0b206cb4f8ead4e2111cfc56aa65cae8c0755261b6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d47eee2c449244d5ee29d08b5438bb0f6735e748777006026c474ebe476c62f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ed1b0b8bfa982bba966a15263ede3cd17d89df458b0b803f8843d6493c959c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ca3b062f4202ff519e13810539f93f94b8363bbdca8be70fdb5db5982dcf5c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35f0824e51b6d8c060b9633d3f0149129e3e0523c8242461bc3ef834e74fbab5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d3035757137c8631cf5ca7d66e01e2db8178d737eceb33b2c7a50d5c25ca654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `243387c0d7b9e1c3d13eb63459014dfef8dae6a5e8e1f4f30b2b99fe8aa8ff81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6132e7ee98da413a0ca634d81f44ace46efc5d41ecedcc9740b4607148a0f5e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92a1b8f0feb04eb1e7dbffda857ac2ccd1ca8ec05b12b4dacaf5b6e3c3cc6f1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97bebe43243f14e0d7211b5bb4726be9399dae6b457f1f94afc1aec82b63c1c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d938aeb5b7f61818db7daf9b1b1b2e3b184bfafc931677810da332992f51bb88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bd223f5b5a3cc73dec7f77203c93dc5adf3f5141087d32db1acbd5496620633`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57d489bc2bb5e809d54166de44333e15899dce383c0cdb2396b6c805d3a2d23e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `813c0563fb9231a067346a48926f6493dd906a26fdc7ed065dfa34127360739c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aaa3082ae34b8301ec91297593c4217746a580adfe24929a63d565ca021e171`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aca7bd78a90e04070e8c74b541966f9207089a7d97a4e60efea529f45fff7f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `984ccd3e021b2a66842cb501c0e29fa04b4dbc7c16953195924a4c38b6e20e7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b13e5718152e600ee8b4c5dfcb432d0389aba3c57fa5561f1ac6079323b5d1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `865465b00d86d347131347b742f5d6a38e4c4c1516443db129df3b9a33f7c074`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e973001d404e40590485de7a6905519129c2c0a339bd1f38b445452abf96d51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b19d5040753cbf0acb56b642f6e34ab01076baffce1b00243e4bbfe35ffd10e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eeee5eca48d2677911339299b74db9eeb1810fea76a1e914251531d05ce126d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90e399fdee392b2dc38474c801e0524ad8ffa433724d9823c4b8001e69f34380`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13d53fb9f529a4f644389661736dfb88cd52d0a7056108cbd99da814f5b1d7aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fcc0de1992b618ceedb5a8c0bfda191744be78885363039c0f54038fbefbef2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfacdf7996a8a9b4342777fd8ed719e83348c9c0bde09e8cfcbefe46a18dd6d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d9e07b9f061082db4461414a2b86a9b3b23061209cf49879cc21ecfe988511b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19d6a2be42b1533bb58433f55721890289c0aea904c210ee7c6bdd5792e09163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffce02cfae5ec0f63f689efeb40a79a6d459385738d03ca514d7efee1e96c8fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7365ea2bbaee57719bf99c4bb62ec4c4ea7a8ce142ee4c4a7b54dfe5bee1193`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99d0bb8eb1a0233cbaf4b2b3c6c2b257e86f63b2e2edc6eb10413dddcc9a2f36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b7163bf730ad99ca28bd22a87d6de696fa7d6dfe04f6076741414690f9bb5d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1305c5acddff145c8a325d9f261955d7bad402e9a4b7dadb84bd260009795ece`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `009f877f3f25fe9b2d614b9cb170e37afd2d912ae1c0a31fa7de3ca98fb15fb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4af10e5a28b7905f84e10d461765913660befbc0ccdac52b7e180c3ec7e6775c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10d7664aa3b97800aff0e0ffb22d631202e2e9e30de86386dcd593bcfcaf68d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0df09e96da625c6eefbba7b430bcd551642e34f69e15143547cb1505329b02f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94f9683dd0cbc3b99dacee275d22c5450979cef809da366dc2ea9c09b0f9b407`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fe2654fd2c99b4e0d00581a9f91ae640681b7632da51475782889a93adb2ef3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa9c5d681bc2c0e3127c1241ae2b2533ff3d5e7d536deaf00971d3e97af403f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e38b2baaa1f3dc8978344971a58d30ee12ecaacf0090587bf8fcf501365a6db2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f046cb69291e4e84bcce9ff739040cca77ca7dad921d68f1bfd92d27e96aa61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7a9bf0c3132fbc85e8dae8320b76696ba4be1edc9f1ab8244f2fd30a3ff4e66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dc858c1300ecfe1ec93eaca3528ebd949bd048673824c09fb750956737ec0fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c17a7f13816aa155a7c83a92c1d890c8228e9ffa8e74458d028e7c6247e319d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `744cc3d371dc6a3edd3bd127b40e83a4037154d6d90ed221ea482f1fd62cc33b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfde46f55250a88e259c21297cea90cee06b5208e4239703df6b1052527f9a86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65d330c4fa3babaabb6818b12f4b8373a39a610e65e231fe76bd2453f2b67041`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd528e5d6682f48c12a2423d892d514c5abb28877e55423bb7268cea56a9f601`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ca9270e7f6adad224aec0ac46431df93b56015eee7a9244365abe59c1d5efa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32e0efbc8a57d0cd1a74ed71fa46bb4d4f5ac2b6945dcf4c9f97ccf0cb8f7d2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5adf8c7994553adfbb3094df7511e224cfbfb4c9c39d4563ed8ffec7069371d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d45a36236e95a6d88463beb2175fc272007e7c6add0788c0cf81c3daec6bbbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ddf42063bfaa759a3f2b5482bab4255f77aa2908962a1254589743fcf6ba8ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dc74a8b1bc4cdcd56443fc9d611a90d94da149abbf01b280226185beff68c00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06ad0c8767089ae6f79f1121e25e07bdbb9c05225f5f64a1bb162c2244a28e90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9f95a8aac2643c98e03e0259528d52512337ec0c8593bc0fb5934b784ea6c9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b81648a9ed07288805378ba673560fa19a5118f362161aa4df8d71ffcde0cc24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a35465cfcc41b6da11e6de1dc166f8094ce268c87da0227e82b82e97d5259530`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fdc2d82ffcce18184cf169014b6566b41e7de4d1e932c3b1ff0a56d05562016`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df5163f5edc943410b1a7107c3567c841c4fb1d5a20cb8a3c71dc281513b74aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57220e89742ea20907cbf37b9ff8453a7f30d138bba3fb5819ae22a20c53c68d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af0260bc266ac87bff2b5c279b02910f87b5e9be409dfda8b18807cb629f0e2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c6be340ed0b3fd37694a3d6b5af2e213730d9edad29b6482b3c635555718c49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9757d1ca038c9bcd025cf3836aff1552169c0b8cf6acd797f275974725222de6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `470fe6a121376cfba3dd719460e6d7b0e2b8763eac519d2fda18f119ca443da0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49460d643684e9c51ed63e35bc41eb94f26b7ca7fc6d42a10ef506a246417221`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `775ddbfb6ec340ca06361149fabbce72f09eb98226ac8165bcab3eebb26ab01f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df4157777e03e2c13a79d8795f17cf7a48512ce02425f2bae8db0344280d3c3d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8abeabf8bcd0673a70c453e2565c257f5c70252d61ca2582c3149493f42961e2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `adb39fc3a1ad27026266c6d3515632afe5439215e80e5f8b67378747678a328b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4fa58d2a0c91037f29a4065cfbd22c1ab49536876a2f13f1496aa8a4675bb114`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1c78788ef146d9be9a4fca45c1debe3f18dd4e25b5738a7f1a2ff57d016bd779`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d713711402f993c4ae7b65549061b8e38a330251a30431429d82a716d2a96a57`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d14a9f3517fa5d2e46a937945b34af0f0aff50aaf3d9444a16af57bc5806516`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f62678f31cac8aebc12c0425f4e4b56c572441f1bd3633dfe9ab6da73c58a4ca`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `507c5c8180a85f94c49cb53bbc9cdb20fb747931e87f8ba979ef33f1c7d03d75`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f08a5fe9c189181971e940a4776f881625082d7db695ed053a68aec52b94b3f4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7e6ac14e964f3e320fedf1720705479bc752671f4b690526a79420fca8a567c5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3772a40f3e32d3aebc94861d9e937975fcc2b38876000e13ba875ac0c0607485`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a42dd45802d51b3f1863ae04525280c5786861b069fa6f7897cf2c7eacdc1455`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2723dabf27477f27bd871afd7e701e73c391dd30befddb04098086ddc33156b7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `24e58f23463421f245e5410ab767ceb605c0a87d581d9aa8ddc981182db867f6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `88e8ce6cde92cd820cbdf287035ee9678d5b3b7506ea26ab8ce6ace9e11f23d1`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4fe69d7f877c1352330d80e07360cd5aea28eb7efbeec50f587493bfb8cc1885`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f928508d860876991d176763b654f65c38e863093d3c40072b41634ad30954a8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `caa380a9f03fcde20c5075069f0a6439d7ea57783979e2ec74ecbd4e2fada2f6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0a61a70bf301868a3f1f536966878d8ff3cb1bf91aad2077a96b8e89d0f81757`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1aecf62131361f923c86bf51d6e79addd9cf774c33a583b55ba381815f6a56c2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c266f841f531d7bfab5b5d81766ea3f22b339bf8c737e83562bfadfe2d1696c4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `775c1860abf5db7fc925afb487172207d45a880a20ee0d37f693bb0aafd1a778`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27079741f2778ef81eaa2d80da5da4b36cbc8af69b641743d7e7df38253de661`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5987481faeddf840cb5dc6a172f50f240fc852df75f6307aed97dadcc147b051`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8fea3278027a14214077723b241c55a2831c0706e96211e37a2d59300c4acd30`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b86621a0ffdbdd8487a196ba33d63a76710bb2d8a4365453b8f252b5b8c9a2ac`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d122cccc4931aa806354dc35f3715baec4ae17ae914a6f836d00b2ab28ff572`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d8a471e983fff19a27d9fbbc21842971db85cc3b762fb7365ccacc96db1cff5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4585cf7732b5451173605b9452bea98b5a26ca9063ed3a1c1991baef928b6c2f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `db873cafb01ea5fa35087e6fb819dde098f8258bfd4af60c5fe69f34eb94b03c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c52b2e0976fd47256d791c24cc9f62e9be9dfe54381d6c59f4df4bbf9bcf3ebd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8798dc636dceadaaee01e09d48430a4e6fb3da802f4e73c54d976d23f24914e4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cd7c0575b1e9373cc689722138beb24fff9bf085ad3ace0c21808935a55f4755`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e72fd7b4b4eb76c7e90cb4f9a86ecb257076d4bd587b7846adcf16ecda393bdc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c6af2ddf41966b480319daed41532374a1773a41bb8cf0840e71cf8fa67a8162`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a5c6cd7d5fb71956d561c8016472bb6d0f71804f1818260dda4160ec733845c3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0554c78940012a2b356ae0b09a51b385696b98d27a8fbe4c505a4b6708226702`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3382a485f6fd606dd0933da4570010e8c8ea850867d75325bf73780c7bc4ebdf`.

The pinned function looks up each of two bytes in the generated population table and adds them. The Lean model uses the corresponding half-word partition. The kernel theorem counts the set bit positions. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L116-L165) · [Lean model](../../../../lean/GoLean/Math/Bits/Population.lean)

Go 1.27.0 and Lean agreed on all 65,536 inputs in both the normal and intrinsics-disabled profiles on darwin/arm64. The second profile disables intrinsics in the driver and math/bits. [Go comparison](../../../../difftest/math/bits/onescount16/check.go)

The shared independent control passed all six fixtures for this entry point in both profiles. Counting only the low half failed four fixtures, and counting nonzero bytes instead of set bits failed two. Run `go run coverage/packages/math/bits/controls/Population/main.go`. [Reviewer control](controls/Population/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
