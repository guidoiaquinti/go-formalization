# Independent review of `math/bits.TrailingZeros32`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes the low-end zero run, including the full width at zero. The native control distinguishes the result from measuring the opposite end where applicable.

Evidence SHA-256: `a938659cd385666e505173070a51582f96098f91fec3fc62d62448974e1a12c0`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/TrailingZeros.lean) · [Comparison](../../../../difftest/math/bits/trailingzeros32/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `dcd06f32929fef83d07b84213688332c53454d3f30f49b38d97f382135d7c406`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `6d1233edb369eecd40c7a3865cba332592d45e340edc40d46dbde0bbd9a8f745`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `16612f6df398436a076dbccf866452e044138509d17c03dded6110ebde0f095a`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `960d314f9ac8a4256bb47067e35d0b2037bba2f9dd0b660dec900a90ff0bca80`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `f479a0a93ec122768b7d2536951d2297c2d682070f4bdc033076656032d95aab`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `decac50e34e14dcacecb40567bf49157b59f1d411edd6b6431b86696500d88e1`.

## Independent review, 2026-11-28

The zero guard returns 32. Both Go and Lean isolate the least significant set bit by unsigned negation and AND, multiply modulo 2^32 by 0x077cb531 and use the high five bits to index the matching table. The theorem states the zero result and specifies both the first set bit and that every lower position is clear. The driver scans independently with a position mask and returns the full width when the scan finds no set bit.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Go and Lean agreed with that oracle in both lowering modes on 130 boundary inputs and 60,000 seeded inputs, with 20,000 inputs each from seeds 17, 2718 and 65537 per mode. Go passed the control's zero test and all 32 single-bit words. The reversed scan failed every single-bit control case.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `48f01910a79565b4c640b04ddc73d6f5370f75a1046ab988715767eb6cf455ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d9c202fa0c980c75473eca3abe296bdc726cf0ab110d161c97cd69db1e718d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aee9ad32e09161e5528e8045e223504424247ce97f87ce954cbaee57d1feeb22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8e8856660c4c44b0ec4fcc6872645c67f6d53ea5955428fc718a25440444377`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b78215aa8e782be4f386c43cb9e1dcb65e1cf1f9df287406208690eb24dbfd70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `800d0cdac2445375cf639ac372349e128db5b13e00379cdab7d99befbde4891e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54f730f2f4e58bd93ad22ca74d41699192244d22cd8808272113cbb20378c019`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40359a20fff0624198e2b827ab4e15165b0b2a8f1228484e4217cd844b266c4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0685b04d67a497f18677c125291df58de83ba30b9690570961f584cf33926fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28fd9c836bc45ac27f3145818b81c1d5ddc438d287f3746001ce6a05b16d965d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c86dfb5537b2e535dc1e74642e33e477119af1acdf3fe45081ae328b56313b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5f23d1e02f2bdca0356447d5fa1c8be517eada46b748371d94126c41e284e78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `406750ff759f87d5206ec82e8430cf9ee54b5bfd94446dbc4652befdd6e5217c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5796798b4e3acc33c80338002c43cbfd741be7cb5d8db6745a6644446e50934`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b77e976d0ce141a24d7fb6d72cbe2838ebe28ebafb4b2d83fd98aa49903225e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `832cb2d049275265c28e4ba8a4a7fd82093005a379f295c1592784b1bc321ab7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25d1cb4e074a11672d83b06b7eb71feb39ce5e8fda10e5e30a7e70d8a246d78d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f40fada150437b35394af12ad73c472cd47d526776a491780501de2102d3907d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44a2fdc8a8583fab4c64f81245bd76144ef635db77f16a6b5340086305b47908`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d58c956c7ff3740111e80cd95bcd56016b38159a6e33cdcba3c91ebe46b26c18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd384f4d9220d0b94fc7de749f7efd4c266c56f11d5a52ea139a9303fcb6b4a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99c2c26dee824b8a5dd72b690fc40aa9384d305a95339b3236d79555f1295ed0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bccd6d70d1cfd0eba67ec5735fb3833b72e66242dd24819651c60fc277b5411`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5f1d26a58ca4123da16d9f6f93ef768adcd94a11ca34c9bef50eabe0ec4d2cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d06870eb6ec90fbae517d89abd40215d9bd029c758425294833288f3234c3740`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d241aaf524eaa1e90730ec57762b8b647ab72044be5280ba1e505e58a25e923d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9431412dcd6f0d3e755512b49241f9cb9a9e6a358dd1da6476626bb023a3702a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ca0101fa0a62c42af3f0748b372c96bdd9f4830e7937d2424a9d130c15508d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9aabb3a22445827c641289bef219d4b219b47de333763efd6d13c51e6db0460f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4db282c18283f26e89f3988ade08173868866139d0e71159fd25a19b54131883`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d52701bdc8324f85cc14ed59711972df9e4b5cb626cc0f66ecf2f4bcf1ecff60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2610bd64c90915c2ff39d9a13919e1c156794fac4d75ee4eadb689c9c4f115ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e8a4175bf8a8518841f9225db822725b8a5485c556f631347cd5909a6e89822`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1ff27ffdfaa5961843ed612e4c570311b9faf90d0996d3c4a3745282e1b3d41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be8af0c0c5be826157310ec2c1a5f5fc913761f3f9555792010c1392c1fe91c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fa418e7b8c81dac0b60949c5c1a01013433a75f21859ac6e2ca31191d17ba28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `750a3235d8c66a60d3577c87186c6664d45889a4834260e387658a0fe2eab66a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b45995ca3c915898e8fa680eca08796b2f7ed518e6b34d692f3812d55a47e870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `864f03b1d128114608d27fdf79dae7b3d5828d95b3fda8d361b7b025826c8a1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa2e1005ef8d25255cdee98b398f0ffdc587d92e1e6cb6e10372754b3b8e4520`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `157d7686cb90f9f2260a2449c79f2562d2e2ea86c603f5aeafe44a6b2d2003e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb071e14aabb6fd67ed064d10adbbdb30b7d4d4ac9103e0a36fd8cbd0b467cca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef8c766d6358965da87e4096f170abe6e622961904b6b5f771fbbebbf2698d91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67191a415feea895e7979c02486ba9f5b1b4f05a65619fbc427547b3565a86fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d9db618233ea7a5f6ac478786a3af0a6355f4c168136b9329be3d3773f6420f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97404ac5a8cce7961f60ee5a89188ca71bf9a525cdf6af1851bad354bc1a48eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d3d2924aa99e7a851cee768d0f82adb983c72fba47a41e374d2617a8e3beff0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c47c4b37f1dd2cf2a6c15a42a51bbf492ffb510a58351577a33498fbe98e1446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56d996604fc2ab6a8ad3c74afe73be77eb50002590ac81e8b86b189f30789751`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a7b89a3dd4da2e656e5e7ccc78385c7b25adf40db980fa96e81f9ddc050b0f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e129836d11839f6c349aec21cc4a2a92165b398c4c7ef304cce53b43437826b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1196263abe4fef5ba55a6d7f98cdd1da3b46a742f023705b7bf34a53e3491568`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41f8738bfcdd3641b6caef1060d567fc377c5de76cacf968483d9f8415e4b129`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a063bc14911740217bcdd50340e9cb13b7e96ee2cac9a613c017e77162d8a399`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ede4df1396536682bf4c83dbcbf9976fc7c8a4dc909f7391b92b9c6e8c8d8d7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04f6d19f7f729f9a053b8e724cfa701e2aec35d743105b9571310edfdb0be2d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfa13319f41d3ae54efe57fbc75db3fbd70bacd01fa7d808d19d706d7618875b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c84c3a2ea8fc9d3fab679dea0f5a6c2b383744e9be5491f7c54b36d740c685b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce1b75068000cad2a224eb99cbc5d683a5ca6637194c3354bac3d02ad569f72e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb2381515f8c2d3aee6dbec34905a8b66d4505935ae26290cc7edd4b9260218a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `384c3ecc768ac16d40bbe5ee9d1e58fe08ee1b4733591d7ce671727d5d2b656a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd59ceba807c1e48a2c1351f1479d3c91c41919655f164b9fe733ae5f50eb0e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c59a50978ba9070ada38a29aca6e57161207c0b43c0b933a16997d7b332fda40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c09c4a3a92cf07e2af47e42e7d8c52fedadcb78efd5783808f6096cb9d3085c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bf2f08b569619a213fc88405f60cdd8cc5dbd32541a453bfc24d88935b8afa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c8ee7dcef583d65352212a1001fe0c7a1e2d4160c77411d79e987fad4f5d986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62965700dcc0f1028e1b1099acd3566af9ca77db3632aa8c9e97ad1df762a162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ee3ca522b86ec9592bdf016947580c41871f32bd567c8133b43a442a224f082`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `111ef0331f72d206abd70701c2a251ed96158c2a3f514861b31af6ee4a64496b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d94117c1001436fbce9b48630cab63f933c31b1d4f638e4b62f93b8a5f4de74d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2740164fb037a675d85258fee36e0977eca60e611fb0af45920271ec50bf2ae6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5cf86c287df713987f4132a1732d01ce2ba791c971985131b3e1ffd444fb923`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39b69aa6d64c9711931120ed83d6edd13b8728753a6885fbd3a52bd559d2b702`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ddf94fa8e3845a4953b4b20aeaf2847dcde6271f97e9f4452d9322d95d12561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6deb4f117ca222e158b9b04537ac74d98a1bca21ae088d2479e995a71ffa38bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4b14d14b08674fc80a3da9256ec892d13d6f07d15861861ef9d6152aa7b6061`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f47cb61318a6eb03c9d7a8d1884644daf325aeb8dfa65333195e36075b158802`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b43e7784fa89bf07394316a671aa190695e4121cba4f6231de8c3d32aa17e67b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ff831f416a27a8e66993b604c4f32bfd285e20928c3cec2b0de8720f0b4fd379`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a4303c462d8e082252811a9f519fe9c91c8d569f3e9b514b3c553ae9165c1d9e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ffae334c8124f3706212c4e3eaaca4e10ac8cc6db8631f3f76d41fad7ef0ed5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `95862dde068ac72166fa0228f6d506edc0dbf9773619ec0c93f55ee17f19fca5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `61c0de2be09c3a18ccaa88ac85ba5a34bf3ce90ee95c97136b35af7ea2922b1d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7631be358d853a8b892d08c2aff19f964e94d8aca68da530115087a73648b44c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e24ec4a7db2238161adbbee70a9dbf51464503acd72c6187353598621e4a3d13`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e16cbb58621c5f7487d9656fe8a5a049ce6de6337691a41bd1ffb82dfaea5f2b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ab5db5a50e2f22832d1630b79b2e643005a38ea363f4802a31809a4c872e94a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4aac78c3d8d134b56d6ac967d6b13fcd7688960ea685ab01a97bedf05e15ab82`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c59605d1c6b4af49146f3a79b585929322532ff27d7c1c1f95e3943b339323d8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f7ccda7613d3eec254a5226ad6868c1e4ec54f31d374591349014d01427f347`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `842747d2338955a906f27d8a7ef1ba022d02820b725eea95748c30ccd9cc2ed3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8f991d5f160e268ef5e5e6c8f6a2daa56f15d6e3f1d9778bda556be8c97c8677`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `afc02c80035709d01bbfab54fa38c4d9404a426546410ffa5248361815e9d68c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f7d4517e508611e946078b746c9b58a13c8bf4e8b698dae92e23e9bb422fe10d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf4ddb91c2a9f51b9ab2818b262affd6c866b6528ee1eb87c392f3feda55afcb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b6437b8879bfed5633863a13d1c61df7a3f1193fdea5ea8c2a43fb0b81877f5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `35e157d2c530ce8574e755af919ff76a5e8e6796eff8c8fdc4b4b365de4021f8`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2d2320c18c43f51438aa29e2076c60a31791a290dcbcc6f294b7e9b4a8f532f0`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3edd4396ae455905615b79b433e3cd1bb86836fcb3f0444a4175c678a0a30461`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9a23edb43c4ab41e8a1b6a9d931a3c167f53a790e544c7dcd83690af2392ba3d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f9112bfcb5972b4be46674602b8af409ae0fe703b9cc4c1fa7c9f303e24101d4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c7e242ef972657d530bbbb11919ebdea27407109a2deb6dd676ecca1eda081f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ab810eea04d5bd8de58c5fcab7c94b298465f7c02b2029b9e398722f1002d6aa`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a7e7ff1c74148520c6bf4df6749239632727c1256b44cf1f79192514b16b3524`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e23391d883502424d3aba983ab2e89d78b869ee2aa87b17f7125592f23a3503e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `feb29c14c0ed91c48143e349e26a2b46ad051c80c03079f12986c8afe8c166cc`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c583509c1d3c00cf284d43b536bf0788328941f5594ed2ff05e06afc249afea3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d13080e6f207f1b64c3ccd6562f7332e5f197937553cd768df2fe118582bc36e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `fbbaee5156d9a6a0b22a086b3e4227314ffc888997082ffe237102016f15df73`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `679f8a9104ec6b576bb158843cf33801338c0003303302e4038197c5b19fbda0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c57b45ef3a06a7acf6da3f152d5acb9072dbdcb06822847b5879b890e4202ccc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ea38913eeeded1f53b15d79da3e19e06504c6631ba90bd609d3b6e36f66f405b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `32736746116bb1dd3d439f8c089cb4c8ce11fe566657d85f9ad9cf075cbe81bf`.

I checked Go 1.27.0's zero guard and de Bruijn lookup in `src/math/bits/bits.go`. The source uses the fixed uint32 product and the high five bits to select the table entry. The Lean model preserves wrapping negation and multiplication. Its kernel proof isolates the first set bit and checks the decoder for every possible one-bit input. For an arbitrary nonzero word the theorem identifies the least set bit and proves that all lower bits are clear. Zero returns 32.

I ran `go run difftest/math/bits/trailingzeros32/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off`. Both profiles matched the low-bit scan on 130 boundaries plus 20,000 generated words per seed 17, 2718, and 65537. The arm64 default profile permits compiler intrinsics, and the disabled profile exercises the source implementation.

I ran the shared `go run coverage/packages/math/bits/controls/TrailingZeros/main.go` in both profiles. This entry point passed zero and all 32 one-bit inputs. A mutant counting from the high end disagrees on all 32 one-bit inputs.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
