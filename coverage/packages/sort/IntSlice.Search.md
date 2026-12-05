# Independent review of `sort.IntSlice.Search`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The wrapper’s predicate is checked at the lower bound on the scoped ordered inputs, including the no-match sentinel. The proof uses the partition precondition.

Evidence SHA-256: `1956390622ccf17d07ef709a4ed74f8437a0b2c340132c03dacdc5b12f3eb63e`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/IntSliceSearch.lean) · [Comparison](../../../difftest/sort/intslice-search/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f97e40f579ea3bdc28385e05eaca1db4971cc6c90ece9aed94921737a8dc6f60`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `39fc4bfe406cb997f27d80fbe904a9d0d46ca751ab3ef37290594d352b209b03`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e76f821e23c49ad3df3ed315f23db0e1038e6292f70689642a38a9383714826c`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e64c1acbcb4bf66c50bd8747c84ced1c7fffaa0bd6248fb3581e1d1b9002448e`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6baea458fe791477f942426cb263daa2991f47fde87677eb7df0e265977c0b04`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a32d369e5b3c78690397c6098df3fd1f8d7133f62c21a03979c8884f2119337f`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9647542c0054124da1fbae4f4037194f77a348f569f54b12e0dfa35bfdae9853`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a68c623ba4789838b9bcd078c40d0a289b8437197339ccd8703df547452ae1e2`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `97a9c7e2ebca92f8e2088f5f7d13d51d648242efe005e398d2f501c027eab902`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `4b96c016906e0228916a54c99e903499f89624082afe6ab0db5763ddd0ae7de0`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `9846fbcdb3ed58387545fdb2afcc13110152c249c2d36aab9819e761b235ccb5`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `077295b5460508b7ed29f5cd61d97449eab1b83983540b7ae653d6854bcc24b8`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `c9cf659997e0e6e883aba50e27c766a09398edd0225bae338f517f6ea6ef8c9c`.

The method delegates to SearchInts and uses the inclusive signed comparison. A strict comparison failed three reviewer fixtures.

Pinned Go 1.27.0 and Lean agreed on 8 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e14924fc91b71063864b68406939ed017f07b7d80b9bb04343d153e07dcf5000`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4426f505d2143717e344e6a82efb3588c5fb72f168f7f8974bab626c6a861d7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9e12074e97e6511110c2ecd1a959b67ffb3d23b4403eaae16221d3f502cad59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `744551052053ed0310d854539e56e31cc2f2dd7ef17e2c6855343d7d86fddb36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a39efc72db9d3480f1d0525ca0b6fd843ed3ccd6599fb1bb267fce6610a6843`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c232a53a4c34d7ee95a8b80ae655d8e771b04e938224a08377e9ae7c4ecb5f24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8721fefaa47969030575b93998edae883d67110a7bea83e7feb61734507eec9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1987c5f42efb5f0507c062693f23d3acd4afc44b78e11f21fb304b2eeba31ca9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3a345a5a701beae665eb0859904ce76dac473daed52cd2b17b577f7a7a71e54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74bc6d8cddd2c049770c2bdf6b7574c307a5306d8da845e279ab336071a46719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df8b78425859091d8fe4398e937add7c673cb0fb328ab63086ded0a9607f2fd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebbb3be130b25cad98c3b17487275c8ac747084f71375bd8f49590be9e3b3ed8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0217608bd3208525f41fc667fe8e1a8a12c1967e4b54beceb35e559dc08a96a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac6c31886cb59c7f4765d9fc9a3ef8f2e340b1cffe1b910a15db26ef08ef0020`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fd3179cfcecd90deae5b0b9d981addeef43985929cdede7965010aef99ab207`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `479c37be9742bdd7ec86028d9f48fbf2a6c0222f21d02cbdcebe68935885e10d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff8af66c171f944ec3e22a2cdf0be9eefab2f0ee5513f2ad06a4a4596bcbc327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b6361807e9f50870c1779c3d46e4dfc3a1509faa286ca720fe2be2e5bc3bfa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b9e8b08564458ac4459eddd1c85e2fd53a32fec18ba44cd6fdc0f2965a7ba9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff9b63e7d50ad12eaaf9ac185d184f8219ff3016723c20076b777d5cd1d36d99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09864db1a532397d1ff99259c70bdbc70a0c9a024efbcbf5a3081607ff3f0e02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eca018295ff387f996d1fe7fbbd4c48efb3d500b7e07729e3e114100686c2a1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e168deb6a29c2d34851c3d8c4fd631222b6c7580aff3ad7faef47c2ca619004`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fb5c108618f910b5e4feef2ffd872490ffd2563a7f5362fa3f48af16acd1133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `563d477a22fe10d7abda35cdef5078afeef4663c3a344a5e9d5f6687ad78a331`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `511b3560b1d5170b7c3606ca98da8b117eb6a9dc7ecd496d2a9fb477fad73480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc8011c3606e90ea301e8b90c82a76255777623f6ff94d7f45a6f97b155b2f07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b24879435287b42d4b1afbb0ff29c9fbf50f6020717416dd6b44490f8640600`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc423e05965d4689b1b25f0c5f6533bb9d6ac0c4312f2210c0821d11f0ddfff7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63fb2d48e4f47e96b332a13c26e99297994524da43bdc413136c8581ac0edc32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ddc1034ecb19a5bb7fd87ae5ae0fce6d694f9df926da14f96f4971be8e93021`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab99363b9db912ccd3758b6c45f1aec0967f4ffb3c2a5d9c49b6e32316d261e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f99d25817afd4893c6b62fa9af634b5f581dcde796b6290a4160885df58269c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f41890fe1ed595b0a89d65218d07ceb2ab3adb041be4551064ccaff96266a398`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e345d9f8494e0e184f5ffba6b7aece5679babc1c2ea5be998ad7d5eb458c129e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb39ef5db1ce706f3af7f0f6efa1cbc4a99bd3be83ea529a204b9889343a3a5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `388b7e31900c0eb2198ad2cc9b4a7d3be9c161bd76d67b5ca621a5902518587a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34a78ab7871d4b1b05317e08d8e8157500284cff6f7ffd0d8e73f2a053d8c437`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0004e5e90c9921adfa696a2e72fe12a636cb7a434063a6c040eae8268797b2db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `404bf864fb94891758682342a6dc93600749249f22e8650995fa420b18bcdd3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `074912f734b61c8e2f193d3d60351aeb6218809c7f53c82a6e7c66701e85308a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf73c04fb2bbcfb452dc793e449c1926a1cd74962b90a5b48de88cbd56983a5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a34771a4c846d410a4169d40f75b6070c36745c6a9a679911e144a82b6f30eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e12d1d636131919ee0d88c9bbb668041d0c52b0f6733a88184786c6b05c8a08c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c3f45e31a6d55331e435559e12146d82f2cc9f8e1b5c107c99e79c9ac461ba3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b46b98b7abd4e9b3c6711644bb698c66caf26884fe8bd6af7b62ea6d1a51854`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `510237acea0b87953c6c26e0ace72ab6734e1e5647d86fb1b583a2410320d870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ab62dec64e2d9f02d48ff2ad607f2169462aa185024d09efa966691f009f5dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d07fb799ceedf53a82e7a3db9e107fb0ae029dca2339770c71adbc74f49142ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95ee44db69835b31385bdc0553245522fd51aa1cdbd0ec5bfb04816e7bbd7649`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc0ecdc5872b9be98aabf592928337e31aae4f4d78dd2332afd3fd150d349d94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbe6bb8fa3f32bfd2d1635ade09e29ba4f90fcba943d77329e0c8c8c41b1d960`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4528c81c131e0623324fd23c17f7087f5def6de636db718346b3b0c375cb161d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b68cc90d236a98b6d0c5107010b05b36cf33b3256adc060272fae904f808ccdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b77f72927125870ad882ae725e0b5f1797403f6b0adcad3e94e46542005e660`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e63278a5959a50714466317030674312cdefce14a6d6557a7e6de12e37b35415`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30b61613879fdab76733364199823cc236b3a054472d63d381712277213060f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57ba1f37d1b88e54d2ae524cff8285d16710ca28f9a3cefa747f30e7f344ecea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9c939cb225cb030493140c8ccd8e3d6a81f0dc469cf0126b894790a0092c394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6334d2e4867eb697ec76e09b48ce6aa36c9feea021e80d74aae40caf42618cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b8631063729fcd8fcdfd72724af4fd5bc4af09126cf61c94f720448c4e06870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93febe3ae226ef58fc8d0cc618c22971342d9c25c4c6d2e00410babdf721ffa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e371009cd2e19964777248742c261e06ace934e9a8ace44bb2569464595c0f87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4b15480dfd53a205c630c8a1da997a2699b5432c28cea3ad03c7375ea1cd912`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72e42d8725f4eab5ffd07258d8120802f147a239f695e13c9694e32db0b20a5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8e419656cd57039ae8c1c0550d7b2ff21d5a653a64e776fcb8f42669d7eb69c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a17a0c3fc079cacda1c6d2e5307ed9382112670515b512ce6c1f71addbfbe6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2aa4f984e3589510c23f90986ee3c2a7e37826edf6e5c4aeb2cc956e153ffda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8018de27fe3c0be8c4b40f762dd60424b06ceebff80dd9a0f464c970b03cb442`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6ccdb0f221c2dc16aa8ec1b127da56b113594bac70dec99fd74f78447eb3296`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a343922b7a3011d2c9e0870ec3c720948211298c7fdb953614205a5ed0a8db9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fc882f648bf7231853c4ab2e270f744417b6c7b8803526cf14d1713aa07c6cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b7e203bbb72c9df6e7175e3ff027c4efb4fdaa46e38ebc49bb9b07c10789af1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd71f7a723656392814da188c49fe9bbc1a7bc6c2b5df1387e390f9896555b95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2f89b4d23fcad40a8655aaab734844fdc499ce136b8108779240d4314bd55a9`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `14d8985ddf8d50b3972c2f84a7c51cc98bb45c61d09d9335e32a76f6dd80530e`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a54e731aba210155b5099f56bffea75bde5c9607d3bcc88d896155aa2fda36b4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `74896e68473da57a3f77ad9c571fb1c228f2eae09fdf8fcffb4d74bba0d75810`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dd97dc2a4d40fa1da22c9f247c2adc20a9b37354655b1459c85b1faebf3e5e1b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c0ebc51cfa38d651dfb1a5b4132536494985a8e42cb58f979309804aed41e0b6`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b87bf0ea2eda4822dbf754bee4eee31f32cff5016b693de23811724c890ab4de`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9e36f8236b4e87ce7edf4a811a869fc80870ca3899026b8bfeb0760399a70f20`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `45f55c8e9eba5f8e4702cd2efcb06670c8bc18ac92fcaeb425895e1141b42b95`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee7625d294dff11e55e3acabd10d337d702b0b9288125db86bc1fd74b96315f4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07f4eefbcddf363de764b4fbe82a06c065552c86a53c65fe281aab39ab6b4992`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6705683e9878376f3a3f23a258082e58bc151af15b81d17d89507a9463c0dd1d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6660ab51f19352e69e7342e08bbebf6485579f8995b00ca2ac2835a872e9320f`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8820e1bfc8c5f7c05fd4fad1ac8f5bde4c44bb0983361c8243463da4a306615d`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b431013de13a475f1d82b203c613b44c4c6398013cf300c31ed938cf6a7b1f9c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `676b77cb96551edb0d218b6ae32d527311adece05e709718456d717d17b5678b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3b14d216298c7f1ac74d00813f91f0323a799df1b93b67f4e0582197684ef0fa`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f692593fa7c014e557120ff1e5ca7852f417b71e1a0aee502f42f7cd03559ccb`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `747990dddcf7cf1af74143d3c444e399195a69427574be7df8d315be3828ea71`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d76911ff4497db59743f5e4a1f23abc48cf72bb331bda26970617e5b59ce99e0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `285235fd4e04014ccc343c7e0178cd102d03f67731242c7d4d467bd1650ca798`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e924af73590bf3b28dfe3bef82ffb998a065f85b5c8fb2b84440b7bc09a1bfb1`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7bdf1e8896c660891a260bb46fe932e4d9cbc9d085d9ecb7b701f3d64a2a984c`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `162c4013d5499f543d20ca7cf1558a99e9383793ac970633bc11093d5dcfb3e4`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0991c7f95520e9d4f0f56d080f88c8beaf40bbc71a67d2846c828b209eb2f2a0`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `09e5c6e2aa2810f3520ed29a9106e20fefd43edb9df2db167bcd9e7de88b4711`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b62372b4e1bff452dedd2f491fc1b8f278c0a21ef113dbafe01517a37bd918e5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `028632a088ffb5d0145a5b6c42552135e88e3dc898e6cc0a0ae24bf1ca8e0019`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `68486d8a55128034299251794da64e7dbd18b2fa2de03fced7db33521b7c7001`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aa68ed22db6a68ef6b547a239e0c4732855eaa2051ea0f50e5713deb2633e2f8`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `94c2221d5bb1e9412abd05c87e4a78e4127ead6f075eec5b78595e073903d6cd`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f2a558be357bac74cf00665c90f1d06948d00d10dfc3f0a679e360b360aac3c5`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af20dfa1d0bb345db5a0c668fd139451490cf1523008dd80c2f89e971bd4b96b`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `48437fdbd4609163183bb8e72b422a14cb0704603ff80d1229ff8bf9ad12b3d3`.

I independently checked pinned source correspondence and replayed the normalized `sort` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f668f03993001d43370afca7dfa03cbc4242d0436d35076103bdf2ec38bf9d41`.

The method delegates to the corresponding search wrapper. The Lean theorem proves that the method model returns the partition index, or the slice length if no element qualifies. The predicate is the inclusive signed integer comparison. A sorted ascending receiver partitions it. [Pinned method](https://github.com/golang/go/blob/go1.27.0/src/sort/search.go#L143-L144) · [Pinned wrapper](https://github.com/golang/go/blob/go1.27.0/src/sort/search.go#L119-L125) · [Lean model](../../../lean/GoLean/Sort/IntSliceSearch.lean)

On Go 1.27.0 darwin/arm64, the direct method call and Lean agreed with a linear scan on 8 boundaries and 60,000 samples with seeds 17, 2718, and 65537. Go passed all six independent fixtures. Strict comparison failed three fixtures. [Differential comparison](../../../difftest/sort/intslice-search/check.go) · [Reviewer control](controls/SliceSearch/main.go)

```sh
make verify TARGET=sort
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/sort/controls/SliceSearch/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 8 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/IntSliceSearch.lean) · [Comparison](../../../difftest/sort/intslice-search/check.go) · [Control](../../../coverage/packages/sort/controls/SliceSearch/main.go)

Previous evidence SHA-256 `ef14279bc5b7a000325c0a8fd47b43d3ebe241f1b4c4b8e8fa275781c24346c6`.

Previous evidence digest `5369210934676811251203182a3acff9e0ca6a4a779367dbc5f5980f44b886ba`.
