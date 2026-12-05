# Independent review of `math/bits.Sub32`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The registered equation reconstructs the unsigned difference from the result word and borrow. The proof and comparison restrict the input flag to zero or one, as required by Go.

Evidence SHA-256: `79811f32b5d1643bc2dffb7760c1364fa267c5f2081f133a186cfa9226c8304e`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Arithmetic.lean) · [Comparison](../../../../difftest/math/bits/sub32/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `1363642835ddd38799c156e0310d63140359be2bb2f23d76e6093d93604ca008`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `451598aaf332abc29d8a53cbd1fd5ef6b2965d547e52ab44eb75ee1839764c82`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `bb7af11b101430fbad558c3cef89b21241735fc7d01270d608a25fc39a217236`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `fd5e2185e9a9db7b2bde44c849e1b6b0598bece532d026969db5f073bbf7084d`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `42582f14c910be0912a3237193af0b5e88ae53363a5ebff180e0de59e689a0ca`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `fbef92806cfbb8c2dda18d72348591d0ed1378c2c97e7503fc9008f0415c3fad`.

## Independent review, 2026-11-28

Go returns the wrapped 32-bit subtraction and calculates the borrow. The top bit borrows when x has top bit zero and y has one, or when those bits match and the wrapped difference has top bit one. Lean computes the equivalent widened debt without wrapping the subtrahend first. The Lean Boolean matches Go's required zero-or-one borrow. The reconstruction theorem specifies both results, which the independent big-integer oracle computes from sign and modular reduction.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both lowering modes agreed with the oracle on 288 boundary cases and 60,000 seeded cases, with 20,000 each from seeds 17, 2718 and 65537. Go passed all eight controls. Omitting the input borrow failed four, and wrapping the subtrahend before testing borrow failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `5692b47807b8b7613b665aa7a50ada21751f92b517027a7f439f80a56ea02c40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8314e9a5d8d5fa50accb17b33248c5413abe5a61816b1f771466a9dfbddb486f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8a95d14e6118f5533f738c470a81ae5b17fd4663aeacc5e6fd3a88cdbcf50c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d5de0aceafcaae25de88758a306ca0955946ce3fe08218f2f86870c288e9f89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11f178c74ddf4ddf4e4785d14f513b4de9936fd7671819bfff97a0fa669411a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7563b2b3e19542e5d4dccd539f70e3ae2fb78497da6a6c9e0e29a4b2ce93644`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d63148bfe7c3fd54d557af88cca3f1d6fda61e27f3b44308fc0565a2eb681f89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1dda75eca23e318fe2dec9afe3827467abc5af80a847ef78cbaee5c220cbfdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1c2a4f8bbd858cffd9d680e1af192bb37da252cff8196adc2a78d26e0610738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35c7032017ac416c21f37b0348df5bfed2bac71894ad706289cc1aebe533560b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96852b4534d08689ef30b70065825f319a5598d59ceea7e807ab464f8654da15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18f746ed3c2fa0fabb979b58e1401cc2714b613a3190db66a077a24e86949159`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c3bc1ee442314fdb12cbc82f2c836527a3f4385ae7cbb78942aa11e203ff70a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c2fb6cc383c2a8b7efb6e7cf8aee6746b6a05c46432284c938eed10e163926e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efdca94a5d638e2cc3fead06d7afa921f20a2b359655ada194f6cf5381603fcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `565bc68eade8d413fb26b2e861010f7c5dbb83ac8c85b91ee4d704a50230a1ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb72489c4c987e5105c4284fd9b6e0ab76082a0f494d7467947dd0207b5463e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1b766faee8b0fcd1e4b2debe29bb7177314b996c599ad2c41e18cc51d3bd891`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ab79fa72da041bd2212329131ebf8011382ee5099189d2c20ba66194a92f2ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc00df250930280387dc98aadcf01ce991e30a38e328e9c1025fc18aa0e9eb71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2864cf5a578799c79326f2341d723563d517e2ad460d4d6f5513a3c51c24e3b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2532af5f9463867986cc98a0648670386b555044390f91dec57149aea4e3177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78213a9489ff1482c82d60ad45f23ffcbe8903b6ced75f1bed4388498d743f40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6a4f5197ebe8de4a33d55f43bf05149b3bdaa4a778c63b271f6b564a2b71cea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c3c4829ff857b6251e7ede8a1c19224a41b0e66c3153119ca5896d5ed9c5a25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4ca02d22e0fb40cb996922cdf065b380ecc494034901f0d6d04dbfff9eca3ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f277b08a857132b2a302b8c03245aa7b7dcc92a7483cc26ac3989237509a1866`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c9f074b20ad8b590e6dbf8a70ae751673578aeb80dcc671fa2c30bbc6b94fab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c0ee7e2804a0ac8e4bfe3083d88289ebd376d75e4169058829c030bf3f1f154`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a101b2b03ecb6be4b6b539704b17ba8b4223b0a5ce9cdd104f86c943568a407e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82b61df58d547aba52dc84103f5a2b031c44de1b0a3f851324c95076e0b59e40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d896e3ca5f051f353b51686e9fa14167ed83819aec56e7a6b4f86dbf7679db2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28603b168efdd0ad2716524660cb21030e5188436744c362b38f6971b0a4a03a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46935ce01db894377e10aa29f90f07dc284381bbd5c6a9d40f1621eb302020d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6794483ec2975a145c49450a3347a99c0d65040a5ca7f6d66e2dc9b6c3ac7e18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13aec2eb8efbbacbaaad0cab778b1a14a1b42f33c68082c46c48f72499aedd3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0d816fc9256632def87740814a1b773d2d0741540327d25e41108e27107a695`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `416911e63a31c1ad4ff33797e542f2ce2547b57bdda3dd8dde3be550b8c3172d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a22911ac2a1889ae7de7ed059138c4bae17aaeddbea7581a862b4c421f81cd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02e6261ef8798fce7e44ad3a021f30ab31b6ef489332753297c9b80f26de562d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `beed764035eb374254f9bcf0a4a9a352399d8af205f2b514987faa4e5318209d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2102f64e4ab19a12627a2fd0e426d7444ff5e31953cc503ef65a36536db90bb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b71c3eae95695d5da1958f33271eda0161411ca09487c36fc0e2f76831083def`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d751eaf2820045ff9fc083e55071af7ca1a05a177133aa68a5bf3eeee0e521dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ce122ad7ed6cf6fd8455c6382aeaf711eaee903087dc66686fdd8f6ba538688`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a427d8bc01904049872a44ed8097ae36a1ea9cdabacb2585ee23becf67716e47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a84a7833114441b6ad7e5ae2ed552a4fd6f21719a8070f811f73a99743e07d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `443fc09ece99387c9ff36441d9300179a7cc61c6a2320d73d22895a809c096fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `432b28b1cf70688036fef1f72037583991e80da6cb66ab1d57c9966556bf531d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92af0698a223248e2bf9c43d3da7eff8029ed2dda8996e1c39115be386f4721b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `799fc1e6cc524be90e87a5ec6eb23fd6c0969e69392ed2fda4c8dcc643656be2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1949114cc708801728eca7da28cb59741e197244d98f1a4633235a5f097afa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f9151237e2b66487f1e46a49ecfe3e5d6bce260f459a2025d6231abe194f645`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a791e6532c3f3d15e9a0c0abf3be49f215fc01a9e77f4d854eb7eac8f94000c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `652eb83f41e41e8c52f3de99020b2eec559c65628074cf500a014732e0e35bb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61a48ecc66b38fdbc8fdba6b2d4926c2abff400c4538c6386925bc164d536722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0afe1f4a3ea2ad8af8c14ca0445f6e4182ea505f11b3d0c4ed4a393908deb28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62f2339d54c9c5556b94611cf96a9f1c7dad1722df8bb216f6d7c052a7f437bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `691587da9641839709b87160f6c032c999a14618e90977cbdeb40a91e4c4ed48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ede3859947dfb614f3293d392becedce5af1fd41180265fb780b718f888c3ec2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d4391dcc35f5b8b0b673ea34d1df3c541add2995c4234d91a5e11a229368c3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb3bcf5fd37b3dfc8615f8ea071652060c5cdebc9f3472cb356c7623187cdadd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `369a46cc266a6976164a650cab1b0cfc60e20a1ff4b47792ca30b2beb14c9dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d6e4945511ebb35801f27154c48999e03b79a0ec8c95278613d84be51f83f0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00308f2f12f58b5bd0a6711ea3cf52c130dde0b7741fd7e7b8e9ad4897741e9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4339edf3ac3b21149e1c0ffc5ca93acfbfdabea261584a51ffc7deb8165826fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e64dfe3d91e4e22880af0f4a19dbf4c3e8a7a05dd1a9d8fb56cf7d96babfb755`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39ff635c00344bcd10038e369a4591db9574663206b5b21fae299a3ee4fba384`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3848bacb936a7039d4d48915f54d5840c3b7591e384a8e71174345ec45b4ec2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4593fd929ca67248199f5370479c08f82aa5f72a7e554b01705cdfca4ee256c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39bf92b289c5cbb6cd38171257e8f093869cecf7c0a86aba320de75b1f3abdf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c793f2b2e5ff375ff843dc7b8ca60ada9c5a4ced0f1d4e432f45f516ed636a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b71e45b5c75c5289d93864ee67857a51798717bfed3a7f31463d94081be5ec2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d555d0bf1afb8a84cdfb49d1d895980c46d7ba14fe81af0ae7d00ce9acf0d269`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28db02437c74a60def2e4804ede4c9deecbd6091b7454994d362a1cde18d622d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb39cec0caaf4a437813c00359bd9bbc541a9ea39e6557b2f73e019d2ff11cc6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e5a5e8bba7c65e8808782e56854056e4c652f1b8f24117dc83f3bd3eaaf3f366`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `04b65781278f55139d34ca7673f8f86db7ae821f3fe5d20e35caa45118dcc80f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b0f917094b5cde3dd7f1352d17a6ae946868dd5d2394a2fcd9e84a976a3fbff`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `47c6821c224237314b9cc26965cc1714f9f8a36ab3a0d8f660c5cfb15f147df9`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cc6dc8f6f780744c20dfbe5d46d8ea20f5c45038ffd535dfc637da2520734489`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e5998dd80412b8c91280485d25d27fa2eb65ee17171675b403202f3b7a5c7e78`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `92702e9fe953b2ed5163829ae440f875a87ab5e4e72903fe39c731d4ecdb8359`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f382cbb7a4f97f6540ef7b8b874f213dcc4b4c65c9b2f3ef884212c956fe287e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b485920bf33c5bbcd649ae25f42b91415bb1f1041793a9f1e53e4c26ee4ec65f`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `07e0fd250ccc16603d2e32d2055e3794717a31996fbf8f0b100d0106768ab55d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `17b272035f7df3f3474aefefba83e34892933ec3831eb454daed3400da6ca6da`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d8eca0ace5334afa2c1522a146bf3eacfb5a944d113298474cb093205161671`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8bb636e4345284a1ebd6f4a95d6a14d84eaa4db3b371b091d1bfad37e8cfcf0b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d45269061ccc1277d55ccff2a8e7c1c340ccf83f30959d377e8c5258a0b1e9e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dfbbbdca56522307974b92d089be09061fd5ffb845fcd52fa47301924af1d46b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d96f17be04bfde28b24b1df2b3099582efcc173b8a5bc6c61a0c651a7151f357`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5f2bfedeb7f37cecb37a3e599f562f2ba1d5956c72e7bedd4cb4e8acf9d98c42`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aca68fa77bfc91863b2bcc376cec78d3a3ba3e0d73ffb4d1223f0c27b3521aac`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62648525c5080f396ce1b4e7e8544b61f6963334903885f00d28df666c6c8e8b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `163a0ed7fb41cbeb977871dd27f8d615cbe1422510c886693688b7a17906ca23`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc10ad1a0369f5e478cca7bb81b8d78a84f49c1c1f7ec1a11ae14757aceceb46`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2ebaaa20d7353ee6a6322f792d1515c579095a5333350be66c176c49db28b041`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a3e87ee76647257fa89db02120377a581ca17f927c9a649a41530bd1b56ea612`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `27011d378300c72ee4293b77f308339dcd8c463873d4610feca4346faa841978`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ca5a64232247dc4bc41446062a561b356def8df5dd8641fe7040ffb18089545`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d45a8cc78805be9a3c7e93d960ac0d3c41a9f312a525e7fd11c6ebc284f0692d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d0724e73b85c2845a349577d1b3877dc949c14f5ad1ae6ea1e95a28f35d8d95c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8c23c2534d38aa0595d7179b3882c95aefb533f5eb92d7da52a73072542b6126`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c88b2076202cc28b59cd7accf561129ae81c3ea5f0d1cae5b40f7c9673f2cd24`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ecc9ac8383059855120bdb24f75e3e9a30976d5543e4a41e6c7afeffb8453c37`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `657d9e43cf7949ac8ba32916d2cf5b2e710dbc313e5da9b234cc3a157fd83134`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f369851fee8ed99f5d9f232f7adc8e93d772c3cb924ffa4e8f3da1dc2a13bd59`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5076b84681b0d741293ae12e10e11ecb7404ff92ae5169a67cc3bb4e22d5c2be`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5d315d8ddce43ef89293b637e382624c3755af9afedbe34f65b82658ff02c909`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f09b1e34b21fb6d07ec5fb53362fa89ed7be71f0c3976135b5dfdbb2169c4cfb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `432e399795b290a44e3ee71eb23688442930558c4442949d1b00cfca1cb15b79`.

Go computes the low word in uint32 and derives borrow from the operand and result bits. Lean proves that the low word minus the radix multiplied by the output borrow equals the exact difference, including the input borrow. The low word lies below the radix and the output flag is Boolean, so the equation determines both outputs. The input borrow is restricted to 0 or 1 by Go's contract. Timing is outside the claim. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L411-L424) · [Lean model](../../../../lean/GoLean/Math/Bits/Arithmetic.lean)

Go 1.27.0 and Lean agreed in both the default and intrinsic-disabled profiles on darwin/arm64. Each profile covered 288 boundary tuples and 60,000 samples using seeds 17, 2718, and 65537. The independent Go arbitrary-precision oracle computed the exact arithmetic result and checked both returned values. [Differential comparison](../../../../difftest/math/bits/sub32/check.go)

Go passed eight independent fixtures per profile. Dropping borrow-in failed four fixtures per profile. Wrapping the subtrahend before testing borrow failed two. [Reviewer control](controls/AddSub/main.go)

```sh
make verify TARGET=math/bits
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/math/bits/controls/AddSub/main.go
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run -gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off coverage/packages/math/bits/controls/AddSub/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
